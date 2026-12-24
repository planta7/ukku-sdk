#pragma once

#include <climits>
#include <mutex>
#include <regex>
#include <curl/curl.h>

#include <ukku/runtime/detail/wire.hpp>

#ifdef _WIN32
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <winsock2.h>
#include <ws2tcpip.h>
#else
#include <arpa/inet.h>
#endif

namespace ukku::runtime::detail {

using OutHeaders = std::map<std::string, std::string, std::less<>>;
using InHeaders = std::map<std::string, std::vector<std::string>, std::less<>>;

inline std::string ip_address(std::string_view input) {
    if (input.empty()) return {};
    if (input.find_first_of("%\r\n") != input.npos || input.find('\0') != input.npos)
        throw std::invalid_argument("invalid ukku runtime IP address");
    const std::string source(input);
    char normalized[INET6_ADDRSTRLEN]{};
    in_addr ipv4{};
    in6_addr ipv6{};
    if (inet_pton(AF_INET, source.c_str(), &ipv4) == 1) {
        if (inet_ntop(AF_INET, &ipv4, normalized, sizeof(normalized))) return normalized;
    } else if (inet_pton(AF_INET6, source.c_str(), &ipv6) == 1) {
        if (IN6_IS_ADDR_V4MAPPED(&ipv6)) {
            const auto mapped = reinterpret_cast<const unsigned char*>(&ipv6) + 12;
            if (inet_ntop(AF_INET, mapped, normalized, sizeof(normalized))) return normalized;
        } else if (inet_ntop(AF_INET6, &ipv6, normalized, sizeof(normalized))) {
            return normalized;
        }
    }
    throw std::invalid_argument("invalid ukku runtime IP address");
}

struct Origin {
    std::string url;
    std::string host_header;
    bool secure;
};

inline Origin parse_origin(const std::string& value) {
    static const std::regex shape(R"((https?)://(\[[0-9A-Fa-f:.]+\]|[A-Za-z0-9.-]+)(:([0-9]{1,5}))?/?)");
    std::smatch parsed;
    if (!std::regex_match(value, parsed, shape)) throw std::invalid_argument("invalid ukku runtime origin");
    const bool secure = parsed[1] == "https";
    auto host = lower(parsed[2].str());
    if (!secure && host != "localhost" && host != "127.0.0.1" && host != "[::1]")
        throw std::invalid_argument("ukku runtime requires HTTPS or loopback HTTP");
    if (host.starts_with('[')) {
        const auto address = host.substr(1, host.size() - 2);
        if (address.find(':') == std::string::npos) throw std::invalid_argument("invalid ukku runtime IPv6 origin");
        (void)ip_address(address);
    }
    if (parsed[4].matched) {
        const auto port = decimal(parsed[4].str());
        if (port == 0 || port > 65535) throw std::invalid_argument("invalid ukku runtime port");
    }
    auto host_header = host + parsed[3].str();
    return {parsed[1].str() + "://" + host_header, host_header, secure};
}

struct Reply {
    int status{};
    InHeaders headers;
    std::string body;
};

class Transport {
public:
    explicit Transport(const Config& cfg)
        : socket_(cfg.unix_socket), tls_(cfg.tls), timeout_(cfg.timeout) {
        if (cfg.validator_url.empty() == socket_.empty() ||
            (socket_.empty() && !cfg.socket_origin.empty()) ||
            (!socket_.empty() && !socket_.is_absolute()))
            throw std::invalid_argument("configure one ukku runtime URL or an absolute Unix socket with its origin");
        origin_ = parse_origin(socket_.empty() ? cfg.validator_url : cfg.socket_origin);
        if (timeout_.count() <= 0 || timeout_.count() > LONG_MAX)
            throw std::invalid_argument("invalid ukku runtime timeout");
        const bool uses_tls_options = !tls_.ca_file.empty() || !tls_.certificate_file.empty() || !tls_.private_key_file.empty();
        if ((uses_tls_options && (!socket_.empty() || !origin_.secure)) ||
            tls_.certificate_file.empty() != tls_.private_key_file.empty())
            throw std::invalid_argument("invalid ukku runtime TLS options");
        static const auto initialized = curl_global_init(CURL_GLOBAL_DEFAULT);
        if (initialized != CURLE_OK) throw TransportError(initialized, "cannot initialize ukku runtime transport");
    }

    const Origin& origin() const { return origin_; }

    Reply send(std::string_view method, std::string_view path, const OutHeaders& headers,
               std::string_view body, std::size_t limit) {
        Handle handle(acquire());
        curl_easy_reset(handle.get());
        const auto url = (socket_.empty() ? origin_.url : "http://localhost") + std::string(path);
        set(handle, CURLOPT_URL, url.c_str());
        set(handle, CURLOPT_PROTOCOLS_STR, socket_.empty() && origin_.secure ? "https" : "http");
        set(handle, CURLOPT_PROXY, "");
        set(handle, CURLOPT_NOSIGNAL, 1L);
        set(handle, CURLOPT_FOLLOWLOCATION, 0L);
        // A signed attempt must reach the validator at most once. libcurl can
        // replay stale connection and refused stream requests internally.
        set(handle, CURLOPT_FRESH_CONNECT, 1L);
        set(handle, CURLOPT_FORBID_REUSE, 1L);
        set(handle, CURLOPT_HTTP_VERSION, static_cast<long>(CURL_HTTP_VERSION_1_1));
        set(handle, CURLOPT_PATH_AS_IS, 1L);
        set(handle, CURLOPT_CONNECTTIMEOUT_MS, static_cast<long>(timeout_.count()));
        set(handle, CURLOPT_TIMEOUT_MS, static_cast<long>(timeout_.count()));
        set(handle, CURLOPT_HTTP_CONTENT_DECODING, 0L);
        set(handle, CURLOPT_SSL_VERIFYPEER, 1L);
        set(handle, CURLOPT_SSL_VERIFYHOST, 2L);
        set(handle, CURLOPT_SSLVERSION, static_cast<long>(CURL_SSLVERSION_TLSv1_2));
        if (!socket_.empty()) set(handle, CURLOPT_UNIX_SOCKET_PATH, socket_.string().c_str());
        if (!tls_.ca_file.empty()) set(handle, CURLOPT_CAINFO, tls_.ca_file.string().c_str());
        if (!tls_.certificate_file.empty()) {
            set(handle, CURLOPT_SSLCERT, tls_.certificate_file.string().c_str());
            set(handle, CURLOPT_SSLKEY, tls_.private_key_file.string().c_str());
        }
        if (method == "POST") {
            set(handle, CURLOPT_POST, 1L);
            set(handle, CURLOPT_POSTFIELDS, body.data());
            set(handle, CURLOPT_POSTFIELDSIZE_LARGE, static_cast<curl_off_t>(body.size()));
        }

        HeaderList outgoing;
        outgoing.add("Host: " + origin_.host_header);
        outgoing.add("Accept-Encoding: identity");
        outgoing.add("Expect:");
        for (const auto& [name, value] : headers) {
            if (value.empty() || value.find_first_of("\r\n") != value.npos || value.find('\0') != value.npos)
                throw std::invalid_argument("invalid ukku runtime request header value");
            outgoing.add(name + ": " + value);
        }
        set(handle, CURLOPT_HTTPHEADER, outgoing.value);
        ReadState read{limit, {}, 0, false, false};
        set(handle, CURLOPT_HEADERFUNCTION, &read_header);
        set(handle, CURLOPT_HEADERDATA, &read);
        set(handle, CURLOPT_WRITEFUNCTION, &read_body);
        set(handle, CURLOPT_WRITEDATA, &read);

        const auto status = curl_easy_perform(handle.get());
        if (read.rejected) throw AuthenticationError("invalid or oversized ukku runtime response framing");
        if (status != CURLE_OK) throw TransportError(status, curl_easy_strerror(status));
        long code{};
        const auto info = curl_easy_getinfo(handle.get(), CURLINFO_RESPONSE_CODE, &code);
        if (info != CURLE_OK) throw TransportError(info, curl_easy_strerror(info));
        read.reply.status = static_cast<int>(code);
        curl_easy_reset(handle.get());
        recycle(std::move(handle));
        return std::move(read.reply);
    }

private:
    struct Deleter {
        void operator()(CURL* handle) const { curl_easy_cleanup(handle); }
    };
    using Handle = std::unique_ptr<CURL, Deleter>;

    struct HeaderList {
        curl_slist* value{};
        HeaderList() = default;
        HeaderList(const HeaderList&) = delete;
        HeaderList& operator=(const HeaderList&) = delete;
        ~HeaderList() { curl_slist_free_all(value); }
        void add(const std::string& entry) {
            auto* next = curl_slist_append(value, entry.c_str());
            if (!next) throw std::bad_alloc();
            value = next;
        }
    };

    struct ReadState {
        std::size_t limit;
        Reply reply;
        std::size_t header_bytes;
        bool section;
        bool rejected;
    };

    template<class Value>
    static void set(const Handle& handle, CURLoption option, Value value) {
        const auto result = curl_easy_setopt(handle.get(), option, value);
        if (result != CURLE_OK) throw TransportError(result, curl_easy_strerror(result));
    }

    static std::size_t read_header(char* data, std::size_t unit, std::size_t count, void* context) noexcept {
        auto& read = *static_cast<ReadState*>(context);
        const auto size = unit * count;
        try {
            read.header_bytes += size;
            if (read.header_bytes > 16 * 1024) throw AuthenticationError("oversized ukku runtime headers");
            const auto line = std::string_view(data, size);
            if (line.starts_with("HTTP/")) {
                read.reply.headers.clear();
                read.section = true;
            } else if (trim(line).empty()) {
                read.section = false;
            } else {
                const auto colon = line.find(':');
                if (!read.section || colon == line.npos || colon == 0 || trim(line.substr(0, colon)) != line.substr(0, colon))
                    throw AuthenticationError("invalid ukku runtime header");
                read.reply.headers[lower(line.substr(0, colon))].emplace_back(trim(line.substr(colon + 1)));
            }
            return size;
        } catch (...) {
            read.rejected = true;
            return 0;
        }
    }

    static std::size_t read_body(char* data, std::size_t unit, std::size_t count, void* context) noexcept {
        auto& read = *static_cast<ReadState*>(context);
        const auto size = unit * count;
        try {
            if (size > read.limit - read.reply.body.size()) throw AuthenticationError("oversized ukku runtime body");
            read.reply.body.append(data, size);
            return size;
        } catch (...) {
            read.rejected = true;
            return 0;
        }
    }

    Handle acquire() {
        std::scoped_lock lock(mutex_);
        if (pool_.empty()) {
            Handle handle(curl_easy_init());
            if (!handle) throw TransportError(CURLE_FAILED_INIT, "cannot allocate ukku runtime transport");
            return handle;
        }
        auto handle = std::move(pool_.back());
        pool_.pop_back();
        return handle;
    }

    void recycle(Handle handle) {
        std::scoped_lock lock(mutex_);
        if (pool_.size() < 16) pool_.push_back(std::move(handle));
    }

    Origin origin_;
    std::filesystem::path socket_;
    TLSOptions tls_;
    std::chrono::milliseconds timeout_;
    std::mutex mutex_;
    std::vector<Handle> pool_;
};

inline bool ambiguous(int code) {
    return code == CURLE_SEND_ERROR || code == CURLE_RECV_ERROR || code == CURLE_GOT_NOTHING ||
           code == CURLE_OPERATION_TIMEDOUT || code == CURLE_PARTIAL_FILE;
}

} // namespace ukku::runtime::detail
