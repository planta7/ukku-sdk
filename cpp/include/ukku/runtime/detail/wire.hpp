#pragma once

#include <algorithm>
#include <array>
#include <charconv>
#include <cstdio>
#include <fstream>
#include <limits>
#include <regex>
#include <set>
#include <stdexcept>
#include <string_view>
#include <system_error>
#include <utility>
#include <openssl/evp.h>
#include <openssl/pem.h>
#include <openssl/rand.h>

#include <ukku/runtime/types.hpp>

namespace ukku::runtime::detail {

using Json = nlohmann::json;
using namespace std::chrono;
inline constexpr std::size_t max_request = 256 << 10;
inline constexpr std::size_t max_response = 4 << 20;
inline const std::regex uuid("[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}");
inline const std::regex instance_id("[a-z0-9][a-z0-9._-]{0,127}");
inline const std::regex key_id("[A-Za-z0-9._-]{1,128}");

inline TimePoint now() { return floor<milliseconds>(system_clock::now()); }

inline std::string lower(std::string_view input) {
    std::string result(input);
    for (auto& ch : result) {
        if (ch >= 'A' && ch <= 'Z') ch = static_cast<char>(ch + ('a' - 'A'));
    }
    return result;
}

inline std::string_view trim(std::string_view text) {
    const auto start = text.find_first_not_of(" \t\r\n\v\f");
    if (start == text.npos) return {};
    return text.substr(start, text.find_last_not_of(" \t\r\n\v\f") - start + 1);
}

inline bool matches(std::string_view text, const std::regex& pattern) {
    return std::regex_match(text.begin(), text.end(), pattern);
}

inline std::span<const std::uint8_t> as_bytes(std::string_view text) {
    return {reinterpret_cast<const std::uint8_t*>(text.data()), text.size()};
}

inline std::string read_file(const std::filesystem::path& path, std::size_t limit) {
    std::ifstream stream(path, std::ios::binary);
    if (!stream) throw std::runtime_error("unable to open ukku runtime file");
    std::string data(limit + 1, '\0');
    stream.read(data.data(), static_cast<std::streamsize>(data.size()));
    data.resize(static_cast<std::size_t>(stream.gcount()));
    if (stream.bad() || data.size() > limit) throw std::runtime_error("unable to read bounded ukku runtime file");
    return data;
}

inline std::string base64(std::span<const std::uint8_t> data, bool url = false) {
    if (data.empty()) return {};
    if (data.size() > static_cast<std::size_t>(std::numeric_limits<int>::max() / 2))
        throw std::length_error("ukku runtime base64 input exceeds its size limit");
    std::string result(4 * ((data.size() + 2) / 3) + 1, '\0');
    const auto size = EVP_EncodeBlock(reinterpret_cast<unsigned char*>(result.data()), data.data(),
                                      static_cast<int>(data.size()));
    if (size < 0) throw std::runtime_error("cannot encode ukku runtime base64");
    result.resize(static_cast<std::size_t>(size));
    if (url) {
        std::replace(result.begin(), result.end(), '+', '-');
        std::replace(result.begin(), result.end(), '/', '_');
        while (result.ends_with('=')) result.pop_back();
    }
    return result;
}

inline Bytes unbase64(std::string_view text, bool url = false, std::optional<std::size_t> expected = std::nullopt) {
    const auto invalid = [] { return AuthenticationError("invalid ukku runtime base64"); };
    if (text.empty() || text.size() > max_response || text.size() % 4 == 1) throw invalid();
    std::string input(text);
    if (url) {
        std::replace(input.begin(), input.end(), '-', '+');
        std::replace(input.begin(), input.end(), '_', '/');
        input.append((4 - input.size() % 4) % 4, '=');
    }
    if (input.size() % 4 != 0) throw invalid();
    Bytes result(input.size());
    const int decoded = EVP_DecodeBlock(result.data(), reinterpret_cast<const unsigned char*>(input.data()),
                                        static_cast<int>(input.size()));
    const auto padding = input.ends_with("==") ? 2 : (input.ends_with('=') ? 1 : 0);
    if (decoded < padding) throw invalid();
    result.resize(static_cast<std::size_t>(decoded - padding));
    if ((expected && result.size() != *expected) || base64(result, url) != text) throw invalid();
    return result;
}

inline std::array<std::uint8_t, 32> sha256(std::string_view value) {
    std::array<std::uint8_t, 32> digest{};
    std::size_t size = digest.size();
    if (EVP_Q_digest(nullptr, "SHA256", nullptr, value.data(), value.size(), digest.data(), &size) != 1 ||
        size != digest.size())
        throw std::runtime_error("cannot hash ukku runtime message");
    return digest;
}

inline Bytes nonce() {
    Bytes value(32);
    if (RAND_bytes(value.data(), static_cast<int>(value.size())) != 1)
        throw std::runtime_error("cannot generate ukku runtime nonce");
    return value;
}

using PrivateKey = std::shared_ptr<EVP_PKEY>;

inline Signer make_signer(PrivateKey key) {
    if (!key || !EVP_PKEY_is_a(key.get(), "ED25519")) throw std::invalid_argument("expected an Ed25519 private key");
    Bytes pub(32);
    auto size = pub.size();
    if (EVP_PKEY_get_raw_public_key(key.get(), pub.data(), &size) != 1 || size != pub.size())
        throw std::runtime_error("cannot read the Ed25519 public key");
    return {std::move(pub), [key = std::move(key)](auto input) {
        std::unique_ptr<EVP_MD_CTX, decltype(&EVP_MD_CTX_free)> context(EVP_MD_CTX_new(), EVP_MD_CTX_free);
        Bytes signature(64);
        auto length = signature.size();
        if (!context || EVP_DigestSignInit(context.get(), nullptr, nullptr, nullptr, key.get()) != 1 ||
            EVP_DigestSign(context.get(), signature.data(), &length, input.data(), input.size()) != 1 ||
            length != signature.size())
            throw AuthenticationError("cannot sign ukku runtime message");
        return signature;
    }};
}

inline Bytes proof(const Signer& signer, std::span<const std::uint8_t> message) {
    auto signature = signer.sign(message);
    if (signature.size() != 64) throw AuthenticationError("invalid ukku runtime Ed25519 signature");
    return signature;
}

inline void verify(std::span<const std::uint8_t> key, std::string_view input, std::span<const std::uint8_t> sig) {
    PrivateKey public_key(EVP_PKEY_new_raw_public_key_ex(nullptr, "ED25519", nullptr, key.data(), key.size()),
                          EVP_PKEY_free);
    std::unique_ptr<EVP_MD_CTX, decltype(&EVP_MD_CTX_free)> context(EVP_MD_CTX_new(), EVP_MD_CTX_free);
    if (!public_key || !context || EVP_DigestVerifyInit(context.get(), nullptr, nullptr, nullptr, public_key.get()) != 1 ||
        EVP_DigestVerify(context.get(), sig.data(), sig.size(), as_bytes(input).data(), input.size()) != 1)
        throw AuthenticationError("ukku runtime response failed signature verification");
}

inline Json decode(std::string_view raw) {
    try {
        std::vector<std::set<std::string, std::less<>>> object_keys;
        auto value = Json::parse(raw.begin(), raw.end(), [&](int depth, auto event, Json& item) {
            if (depth > 256) throw AuthenticationError("ukku runtime JSON nesting exceeds its limit");
            switch (event) {
            case Json::parse_event_t::object_start: object_keys.emplace_back(); break;
            case Json::parse_event_t::object_end: object_keys.pop_back(); break;
            case Json::parse_event_t::key:
                if (!object_keys.back().insert(item.get<std::string>()).second)
                    throw AuthenticationError("ukku runtime JSON includes a duplicate key");
                break;
            default: break;
            }
            return true;
        });
        if (!value.is_object()) throw AuthenticationError("expected an object in ukku runtime JSON");
        return value;
    } catch (const Json::exception&) {
        throw AuthenticationError("malformed ukku runtime JSON");
    }
}

inline const Json& field(const Json& value, std::string_view name) {
    const auto it = value.find(name);
    if (it == value.end()) throw AuthenticationError("missing field in ukku runtime data");
    return *it;
}

inline std::string text(const Json& value, std::string_view name) {
    const auto& item = field(value, name);
    if (!item.is_string()) throw AuthenticationError("invalid field type in ukku runtime data");
    return item.get<std::string>();
}

inline std::optional<std::string> optional_text(const Json& value, std::string_view name) {
    if (!value.contains(name)) return std::nullopt;
    return text(value, name);
}

inline ConfigurationEntry configuration_entry(const Json& item, std::string_view product) {
    auto kind = configuration_value_type(text(item, "value_type"));
    auto source = configuration_source(text(item, "source"));
    const auto& secret = field(item, "secret");
    const auto& masked = field(item, "masked");
    if (text(item, "product_id") != product || !kind || !source || !secret.is_boolean() || !masked.is_boolean())
        throw AuthenticationError("invalid ukku runtime configuration entry");
    ConfigurationEntry entry{std::string(product), text(item, "key"), *kind, secret.get<bool>(),
                             masked.get<bool>(), *source, std::nullopt};
    if (item.contains("value")) entry.value = item.at("value");
    return entry;
}

inline unsigned decimal(std::string_view text) {
    unsigned result{};
    if (auto parsed = std::from_chars(text.data(), text.data() + text.size(), result);
        parsed.ec != std::errc{} || parsed.ptr != text.data() + text.size())
        throw AuthenticationError("invalid decimal value in ukku runtime data");
    return result;
}

inline TimePoint timestamp(std::string_view value) {
    static const std::regex shape(R"([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2}))");
    if (!matches(value, shape)) throw AuthenticationError("invalid ukku runtime timestamp");
    const auto at = [&](std::size_t offset, std::size_t size) { return decimal(value.substr(offset, size)); };
    const year_month_day date{year(static_cast<int>(at(0, 4))), month(at(5, 2)), day(at(8, 2))};
    const auto h = at(11, 2), m = at(14, 2), s = at(17, 2);
    if (!date.ok() || h > 23 || m > 59 || s > 59) throw AuthenticationError("invalid ukku runtime timestamp");
    const auto zone = value.find_first_of("Z+-", 19);
    auto result = TimePoint(sys_days(date)) + hours(h) + minutes(m) + seconds(s);
    if (zone > 19) {
        auto fraction = std::string(value.substr(20, std::min<std::size_t>(3, zone - 20)));
        fraction.append(3 - fraction.size(), '0');
        result += milliseconds(decimal(fraction));
    }
    if (value[zone] != 'Z') {
        const auto zh = at(zone + 1, 2), zm = at(zone + 4, 2);
        if (zh > 23 || zm > 59) throw AuthenticationError("invalid ukku runtime timestamp offset");
        const auto offset = hours(zh) + minutes(zm);
        result += value[zone] == '+' ? -offset : offset;
    }
    return result;
}

inline std::string format_time(TimePoint value) {
    const auto day_start = floor<days>(value);
    const year_month_day date{day_start};
    const hh_mm_ss clock{value - day_start};
    char formatted[40];
    std::snprintf(formatted, sizeof(formatted), "%04d-%02u-%02uT%02d:%02d:%02d.%03dZ",
                  int(date.year()), unsigned(date.month()), unsigned(date.day()),
                  int(clock.hours().count()), int(clock.minutes().count()),
                  int(clock.seconds().count()), int(clock.subseconds().count()));
    return formatted;
}

inline Lease lease_from(const Json& value) {
    Lease lease{
        text(value, "id"), text(value, "runtime_instance_id"), text(value, "license_lineage_id"),
        text(value, "license_id"), timestamp(text(value, "issued_at")), timestamp(text(value, "expires_at")),
    };
    if (!matches(lease.id, uuid) || !matches(lease.instance_id, instance_id) ||
        !matches(lease.lineage_id, uuid) || !matches(lease.license_id, uuid) || lease.expires_at <= lease.issued_at)
        throw AuthenticationError("invalid ukku runtime lease");
    return lease;
}

inline Json lease_json(const Lease& lease) {
    return {{"id", lease.id}, {"runtime_instance_id", lease.instance_id}, {"license_lineage_id", lease.lineage_id},
            {"license_id", lease.license_id}, {"issued_at", format_time(lease.issued_at)},
            {"expires_at", format_time(lease.expires_at)}};
}

inline void check_identity(const LicenseIdentity& id) {
    if (!matches(id.license_id, uuid) || !matches(id.lineage_id, uuid) || !matches(id.enrollment_key_id, uuid))
        throw std::invalid_argument("invalid ukku runtime license identifiers");
    unbase64(id.enrollment_thumbprint, true, 32);
}

inline Json jwk(const Signer& signer) {
    if (signer.public_key.size() != 32 || !signer.sign) throw std::invalid_argument("invalid ukku runtime signer");
    return {{"crv", "Ed25519"}, {"kty", "OKP"}, {"x", base64(signer.public_key, true)}};
}

inline std::string thumbprint(const Json& key) {
    return base64(sha256(key.dump()), true);
}

} // namespace ukku::runtime::detail
