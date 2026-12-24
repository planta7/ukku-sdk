#pragma once

#include <cstdlib>

#include <ukku/runtime/contract.hpp>
#include <ukku/runtime/detail/transport.hpp>

namespace ukku::runtime::detail {

using Fields = std::vector<std::pair<std::string, std::string>>;
inline const auto version_header = lower(contract::version_header);
inline const auto lineage_header = lower(contract::lineage_header);
inline const auto license_header = lower(contract::license_header);
inline const auto instance_header = lower(contract::instance_header);
inline const auto lease_header = lower(contract::lease_header);

struct Binding {
    Fields fields;
    std::string nonce;
};

struct SignedRequest {
    Binding binding;
    OutHeaders headers;
    std::string body;
};

struct Verified {
    std::string body;
    std::optional<std::string> rate_limit;
    std::optional<seconds> retry_after;
};

inline std::string digest(std::string_view body) { return "sha-256=:" + base64(sha256(body)) + ":"; }

inline std::string component(std::string_view name) { return '"' + std::string(name) + '"'; }

inline std::string names(const Fields& fields) {
    std::string list = "(";
    for (const auto& [name, _] : fields) {
        if (list.size() != 1) list += ' ';
        list += name;
    }
    return list + ')';
}

inline std::string signing_base(const Fields& fields, std::string_view params) {
    std::string base;
    for (const auto& [name, value] : fields) base += name + ": " + value + '\n';
    base += "\"@signature-params\": ";
    base += params;
    return base;
}

template<class BuildBody>
SignedRequest sign_request(std::string_view target, OutHeaders headers, bool enroll, const Signer& signer,
                           std::string_view id, BuildBody build_body) {
    const auto challenge = nonce();
    auto body = build_body(challenge);
    if (body.size() > max_request) throw std::invalid_argument("ukku runtime request exceeds 256 KiB");
    headers["content-type"] = "application/json";
    headers["content-digest"] = digest(body);
    Binding binding{{{"\"@method\"", "POST"}, {"\"@target-uri\"", std::string(target)}}, base64(challenge, true)};
    const auto cover = [&](const std::string& name) { binding.fields.emplace_back(component(name), headers.at(name)); };
    cover("content-type");
    cover("content-digest");
    cover(lineage_header);
    cover(license_header);
    if (!enroll) {
        cover(instance_header);
        cover(lease_header);
    }
    cover(version_header);
    const auto created = floor<seconds>(system_clock::now()).time_since_epoch().count();
    const auto tag = enroll ? "ukku-runtime-enrollment-v1" : "ukku-runtime-request-v1";
    const auto params = names(binding.fields) + ";created=" + std::to_string(created) + ";expires=" +
        std::to_string(created + 60) + ";nonce=\"" + binding.nonce + "\";keyid=\"" + std::string(id) +
        "\";alg=\"ed25519\";tag=\"" + tag + '"';
    headers["Signature-Input"] = "sig1=" + params;
    const auto signature = proof(signer, as_bytes(signing_base(binding.fields, params)));
    headers["Signature"] = "sig1=:" + base64(signature) + ':';
    return {std::move(binding), std::move(headers), std::move(body)};
}

inline const std::string& single(const InHeaders& headers, std::string_view name) {
    const auto it = headers.find(name);
    if (it == headers.end() || it->second.size() != 1) throw AuthenticationError("missing or duplicate ukku runtime header");
    const auto& value = it->second.front();
    if (value.empty() || value.find_first_of("\r\n") != value.npos || value.find('\0') != value.npos)
        throw AuthenticationError("invalid ukku runtime header value");
    return value;
}

inline Fields response_fields(const Reply& reply, const Binding& request) {
    if (reply.status < 200 || reply.status > 599 || reply.headers.contains("content-encoding"))
        throw AuthenticationError("invalid ukku runtime response framing");
    Fields fields{{"\"@status\"", std::to_string(reply.status)}};
    const auto add = [&](std::string_view name) { fields.emplace_back(component(name), single(reply.headers, name)); };
    for (const auto name : {"content-type", "content-digest", "cache-control"}) add(name);
    add(version_header);
    if (fields[1].second != "application/json" || fields[2].second != digest(reply.body) ||
        fields[3].second != "no-store" || fields[4].second != contract::api_version)
        throw AuthenticationError("invalid ukku runtime content type, digest, or API version");
    for (const auto name : {"ratelimit", "ratelimit-policy", "retry-after"}) {
        if (reply.headers.contains(name)) add(name);
    }
    for (const auto& [name, value] : request.fields) fields.emplace_back(name + ";req", value);
    return fields;
}

inline std::map<std::string_view, std::string_view> parameters(std::string_view suffix) {
    static const std::regex item(R"sig([a-z]+=("[-A-Za-z0-9._]+"|[1-9][0-9]{0,14}))sig");
    std::map<std::string_view, std::string_view> result;
    for (;;) {
        const auto sep = suffix.find(';');
        const auto part = suffix.substr(0, sep);
        if (!matches(part, item)) throw AuthenticationError("invalid ukku runtime signature parameters");
        const auto equals = part.find('=');
        if (!result.emplace(part.substr(0, equals), part.substr(equals + 1)).second)
            throw AuthenticationError("duplicate ukku runtime signature parameter");
        if (sep == suffix.npos) break;
        suffix.remove_prefix(sep + 1);
    }
    return result;
}

inline long long epoch(std::string_view text) {
    long long value{};
    const auto parsed = std::from_chars(text.data(), text.data() + text.size(), value);
    if (parsed.ec != std::errc{} || parsed.ptr != text.data() + text.size() || value <= 0)
        throw AuthenticationError("invalid ukku runtime signature time");
    return value;
}

class VerificationKeys {
public:
    explicit VerificationKeys(const char* raw = std::getenv("UKKU_RUNTIME_RESPONSE_JWKS")) {
        if (!raw || std::string_view(raw).size() > (128 << 10))
            throw AuthenticationError("configure trusted UKKU_RUNTIME_RESPONSE_JWKS");
        const auto document = decode(raw);
        const auto& entries = field(document, "keys");
        if (!entries.is_array() || entries.empty()) throw AuthenticationError("empty ukku runtime response key set");
        for (const auto& entry : entries) {
            auto kid = text(entry, "kid");
            if (!matches(kid, key_id) || text(entry, "kty") != "OKP" || text(entry, "crv") != "Ed25519" ||
                text(entry, "alg") != "Ed25519" || text(entry, "use") != "sig" ||
                !keys_.emplace(std::move(kid), unbase64(text(entry, "x"), true, 32)).second)
                throw AuthenticationError("invalid ukku runtime response key");
        }
    }

    Bytes get(std::string_view id) const {
        auto key = keys_.find(id);
        if (key == keys_.end()) throw AuthenticationError("unknown ukku runtime verification key");
        return key->second;
    }

private:
    std::map<std::string, Bytes, std::less<>> keys_;
};

template<class Keys>
Verified authenticate(Reply reply, const Binding& request, Keys& keys,
                      system_clock::time_point now = system_clock::now()) {
    static const std::regex label_rule("[a-z*][a-z0-9_.*-]{0,31}");
    const auto fields = response_fields(reply, request);
    const auto& header = single(reply.headers, "signature-input");
    const auto sep = header.find('=');
    const auto label = std::string_view(header).substr(0, sep);
    if (header.size() > 4096 || sep == header.npos || !matches(label, label_rule))
        throw AuthenticationError("invalid ukku runtime response signature label");
    const auto serialized = std::string_view(header).substr(sep + 1);
    const auto covered = names(fields) + ';';
    if (!serialized.starts_with(covered)) throw AuthenticationError("invalid ukku runtime response signature coverage");
    const auto values = parameters(serialized.substr(covered.size()));
    const auto get = [&](std::string_view key) {
        const auto it = values.find(key);
        if (it == values.end()) throw AuthenticationError("missing ukku runtime signature parameter");
        return it->second;
    };
    const auto raw_id = get("keyid");
    const auto id = raw_id.starts_with('"') ? raw_id.substr(1, raw_id.size() - 2) : std::string_view{};
    const auto created = epoch(get("created"));
    const auto expires = epoch(get("expires"));
    const auto clock = now.time_since_epoch();
    if (values.size() != 6 || !matches(id, key_id) || get("alg") != "\"ed25519\"" ||
        get("nonce") != '"' + request.nonce + '"' || get("tag") != "\"ukku-runtime-response-v1\"" ||
        expires != created + 60 || created > floor<seconds>(clock).count() + 30 ||
        expires <= floor<seconds>(clock).count())
        throw AuthenticationError("ukku runtime response signature does not match the request");
    const auto& signature = single(reply.headers, "signature");
    const auto prefix = std::string(label) + "=:";
    if (!signature.starts_with(prefix) || !signature.ends_with(':') || signature.size() <= prefix.size())
        throw AuthenticationError("invalid ukku runtime response signature");
    const auto proof = unbase64(std::string_view(signature).substr(prefix.size(), signature.size() - prefix.size() - 1), false, 64);
    verify(keys.get(id), signing_base(fields, serialized), proof);

    Verified result{std::move(reply.body), std::nullopt, std::nullopt};
    if (reply.headers.contains("ratelimit")) result.rate_limit = single(reply.headers, "ratelimit");
    if (reply.headers.contains("retry-after")) {
        const auto& raw = single(reply.headers, "retry-after");
        long long time{};
        const auto parsed = std::from_chars(raw.data(), raw.data() + raw.size(), time);
        if (parsed.ec == std::errc{} && parsed.ptr == raw.data() + raw.size() && time >= 0 && time <= 9223372036LL)
            result.retry_after = seconds(time);
    }
    return result;
}

} // namespace ukku::runtime::detail
