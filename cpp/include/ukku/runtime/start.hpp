#pragma once

#include <cstdlib>
#include <ukku/runtime/detail/signatures.hpp>
#include <ukku/runtime/state.hpp>

#ifndef _WIN32
#include <sys/stat.h>
#endif

namespace ukku::runtime {

struct StartOptions {
    std::filesystem::path credentials{};
    std::string instance_id{};
    std::filesystem::path state_dir{};
    std::string validator_url{};
    std::filesystem::path license_file{};
    std::filesystem::path enrollment_key{};
    TLSOptions tls{};
    bool retain_lease{false};
};

// The server method fixes the key type and whether an operation is being approved or redeemed.
struct Access {
    std::string api_key;
    std::string scope;
    std::string origin{};
    std::string client_ip{};
    std::optional<std::string> consumer_id{};
    std::string operation_id{};
    std::string source_ip{};
    std::string remote_ip{};
};

struct AccessDecision : Decision {
    bool allowed() const { return valid; }
    Category category() const { return valid ? Category::Allowed : denial_category(reason); }
};

struct AccessDenied : std::runtime_error {
    AccessDecision decision;
    explicit AccessDenied(AccessDecision denied)
        : std::runtime_error("ukku access denied (" + denied.reason + ")"), decision(std::move(denied)) {}
};

struct Approval { std::string token; };

struct Settings {
    Configuration raw;

    // Missing and masked values are absent. An explicit JSON null remains a JSON value.
    std::optional<nlohmann::json> get(std::string_view key) const {
        for (const auto& entry : raw.entries)
            if (entry.key == key && !entry.masked) return entry.value;
        return std::nullopt;
    }
};

struct Status {
    std::string instance_id;
    std::string lease_id;
    TimePoint expires_at;
    bool active;
    bool renewal_failed;
};

namespace detail {

inline Signer parse_signer(std::string raw) {
    struct Wipe {
        std::string& value;
        ~Wipe() { OPENSSL_cleanse(value.data(), value.size()); }
    } wipe{raw};
    constexpr std::string_view begin = "-----BEGIN PRIVATE KEY-----";
    constexpr std::string_view end = "-----END PRIVATE KEY-----";
    auto pem = detail::trim(raw);
    Bytes decoded;
    struct WipeBytes {
        Bytes& value;
        ~WipeBytes() { if (!value.empty()) OPENSSL_cleanse(value.data(), value.size()); }
    } wipe_bytes{decoded};
    auto data = detail::as_bytes(raw);
    if (pem.starts_with("-----")) {
        if (!pem.starts_with(begin) || !pem.ends_with(end) || pem.size() <= begin.size() + end.size())
            throw std::invalid_argument("expected one unencrypted PKCS#8 private key");
        std::string encoded(detail::trim(pem.substr(begin.size(), pem.size() - begin.size() - end.size())));
        const Wipe wipe_encoded{encoded};
        std::erase_if(encoded, [](char value) { return value == '\r' || value == '\n'; });
        decoded = detail::unbase64(encoded);
        data = decoded;
    }
    const auto* cursor = data.data();
    std::unique_ptr<PKCS8_PRIV_KEY_INFO, decltype(&PKCS8_PRIV_KEY_INFO_free)> pkcs8(
        d2i_PKCS8_PRIV_KEY_INFO(nullptr, &cursor, static_cast<long>(data.size())), PKCS8_PRIV_KEY_INFO_free);
    if (!pkcs8 || cursor != data.data() + data.size())
        throw std::invalid_argument("expected one unencrypted PKCS#8 private key");
    return detail::make_signer({EVP_PKCS82PKEY(pkcs8.get()), EVP_PKEY_free});
}

inline LicenseIdentity parse_identity(const Json& envelope, Json* parsed = nullptr) {
    if (detail::text(envelope, "version") != "ukku-signed-envelope/v1" || detail::text(envelope, "algorithm") != "Ed25519")
        throw AuthenticationError("invalid ukku runtime license envelope");
    detail::unbase64(detail::text(envelope, "signature"), true, 64);
    const auto payload = detail::unbase64(detail::text(envelope, "payload"), true);
    const auto claims = detail::decode({reinterpret_cast<const char*>(payload.data()), payload.size()});
    if (parsed) *parsed = claims;
    const auto& authentication = detail::field(claims, "deployment_authentication");
    LicenseIdentity id{detail::text(claims, "id"), detail::text(claims, "license_lineage_id"),
                       detail::text(authentication, "key_id"), detail::text(authentication, "thumbprint")};
    detail::check_identity(id);
    return id;
}

} // namespace detail

inline Signer load_signer(const std::filesystem::path& path) {
    return detail::parse_signer(detail::read_file(path, 16 << 10));
}

inline LicenseIdentity read_license_identity(const std::filesystem::path& file) {
    return detail::parse_identity(detail::decode(detail::read_file(file, detail::max_response)));
}

namespace detail {

inline void create_key(const std::filesystem::path& path) {
    PrivateKey key(EVP_PKEY_Q_keygen(nullptr, nullptr, "ED25519"), EVP_PKEY_free);
    std::unique_ptr<BIO, decltype(&BIO_free)> bio(BIO_new(BIO_s_mem()), BIO_free);
    if (!key || !bio || PEM_write_bio_PrivateKey(bio.get(), key.get(), nullptr, nullptr, 0, nullptr, nullptr) != 1)
        throw StateError("cannot generate a ukku instance key");
    char* pem{};
    const auto size = BIO_get_mem_data(bio.get(), &pem);
    if (!pem || size <= 0) throw StateError("cannot encode a ukku instance key");
    struct Wipe {
        char* data;
        std::size_t size;
        ~Wipe() { OPENSSL_cleanse(data, size); }
    } wipe{pem, static_cast<std::size_t>(size)};
    write_private(path, {pem, wipe.size}, false);
}

inline Signer instance_signer(const std::filesystem::path& directory) {
    namespace fs = std::filesystem;
    fs::create_directories(directory.parent_path());
#ifdef _WIN32
    fs::create_directory(directory);
#else
    if (::mkdir(directory.c_str(), 0700) != 0 && errno != EEXIST)
        throw StateError("unable to create ukku replica directory");
#endif
    const auto private_file = [](const fs::path& path) {
        const auto info = fs::symlink_status(path);
#ifndef _WIN32
        if ((info.permissions() & (fs::perms::group_all | fs::perms::others_all)) != fs::perms::none)
            throw StateError("use a private ukku replica directory and key");
#endif
        return info;
    };
    if (!fs::is_directory(private_file(directory))) throw StateError("expected a ukku replica directory");
    const auto lease = fs::symlink_status(directory / "lease.json");
    if (fs::exists(lease) && !fs::is_regular_file(lease)) throw StateError("expected a ukku lease file");
    const auto key = directory / "instance.pem";
    if (!fs::exists(fs::symlink_status(key))) {
        if (fs::exists(lease)) throw StateError("restore the missing ukku instance key");
        create_key(key);
    }
    if (!fs::is_regular_file(private_file(key))) throw StateError("expected a ukku instance key file");
    return load_signer(key);
}

inline std::string outpost_origin(const Json& envelope, const Json& claims, const Json* file,
                                  std::string target, const char* explicit_keys, const char* approval) {
    using namespace std::string_literals;
    if (!claims.contains("validator_urls")) throw std::invalid_argument("missing approved Outpost origins");
    const auto& origins = field(claims, "validator_urls");
    if (!origins.is_array() || origins.empty())
        throw std::invalid_argument("missing approved Outpost origins");
    if (file) {
        const auto payload = unbase64(text(envelope, "payload"), true);
        auto input = "ukku:license:v1\0ukku-signed-envelope/v1\0Ed25519\0"s + text(envelope, "key_id") + '\0';
        input.append(reinterpret_cast<const char*>(payload.data()), payload.size());
        verify(unbase64(text(*file, "issuer_key"), true, 32), input, unbase64(text(envelope, "signature"), true, 64));
        const auto primary = text(*file, "validator_url");
        if (origins.front() != primary) throw AuthenticationError("unexpected default Outpost origin");
        if (target.empty()) target = primary;
    }
    const auto& pins = field(field(claims, "ukku_trust"), "runtime_response_signing_keys");
    auto check = [&](const Json& jwks) {
        VerificationKeys keys(jwks.dump().c_str());
        if (!pins.is_array() || pins.size() != field(jwks, "keys").size())
            throw AuthenticationError("unexpected Outpost response keys");
        for (const auto& pin : pins) {
            if (keys.get(text(pin, "key_id")) != unbase64(text(field(pin, "public_jwk"), "x"), true, 32))
                throw AuthenticationError("unexpected Outpost response key");
        }
        return keys;
    };
    if (!explicit_keys && !file) throw AuthenticationError("configure trusted Outpost response keys");
    const auto keys = file ? check(field(*file, "response_jwks")) : check(decode(explicit_keys));
    if (file && explicit_keys) check(decode(explicit_keys));
    const auto origin = parse_origin(target);
    const auto host = origin.host_header.substr(0, origin.host_header.find(':'));
    if (host == "api.ukku.io" || host == "api.ukku.io.")
        throw std::invalid_argument("configure an Outpost origin");
    if (approval) {
        const std::string_view grant(approval);
        const auto colon = grant.find(':');
        if (colon == grant.npos) throw AuthenticationError("invalid Outpost approval");
        verify(keys.get(grant.substr(0, colon)), "ukku:outpost-url:v1\0"s + text(claims, "id") + '\0' + target,
               unbase64(grant.substr(colon + 1), true, 64));
    } else if (std::find(origins.begin(), origins.end(), target) == origins.end()) {
        throw AuthenticationError("Outpost origin is not approved for this license");
    }
    return target;
}

struct Prepared {
    Config config;
    VerificationKeys keys;
    bool retain_lease;
};

inline Prepared prepare(StartOptions options, const std::function<const char*(const char*)>& env = std::getenv) {
    constexpr std::string_view hosted = "https://api.ukku.io";
    Config config;
    auto setting = [&](auto& value, const char* name, const char* fallback) {
        if (value.empty()) {
            const auto* raw = env(name);
            value = raw ? raw : fallback;
        }
        if (value.empty()) throw std::invalid_argument(std::string("configure ") + name);
    };
    setting(options.instance_id, "UKKU_INSTANCE_ID", "");
    setting(options.state_dir, "UKKU_STATE_DIR", ".ukku-state");
    if (options.validator_url.empty() && env("UKKU_VALIDATOR_URL"))
        setting(options.validator_url, "UKKU_VALIDATOR_URL", "");
    if (!matches(options.instance_id, instance_id)) throw std::invalid_argument("invalid ukku instance ID");
    config.instance_id = options.instance_id;
    config.validator_url = options.validator_url;
    config.tls = options.tls;
    const auto* explicit_keys = env("UKKU_RUNTIME_RESPONSE_JWKS");
    std::string embedded;
    auto configure = [&](const Json& envelope, const Json* file) {
        Json claims;
        config.license = parse_identity(envelope, &claims);
        const auto mode = optional_text(claims, "mode");
        if (mode != "online" && mode != "outpost") throw std::invalid_argument("invalid ukku license mode");
        if (mode == "outpost") {
            config.validator_url = outpost_origin(envelope, claims, file, config.validator_url, explicit_keys,
                                                  env("UKKU_VALIDATOR_APPROVAL"));
        } else if (config.validator_url.empty()) config.validator_url = hosted;
        const auto origin = parse_origin(config.validator_url);
        const auto use_hosted = mode == "online" && (origin.url == hosted || origin.url == "https://api.ukku.io:443");
        if (!explicit_keys && file && (mode == "outpost" || use_hosted) && file->contains("response_jwks"))
            embedded = file->at("response_jwks").dump();
    };
    if (!options.license_file.empty() || !options.enrollment_key.empty()) {
        if (!options.credentials.empty() || options.license_file.empty() || options.enrollment_key.empty())
            throw std::invalid_argument("supply credentials or both the license and enrollment key");
        configure(decode(read_file(options.license_file, max_response)), nullptr);
        config.enrollment_signer = load_signer(options.enrollment_key);
    } else {
        setting(options.credentials, "UKKU_CREDENTIALS", "./ukku.json");
        auto data = read_file(options.credentials, 8 << 20);
        struct Wipe {
            std::string& data;
            ~Wipe() { OPENSSL_cleanse(data.data(), data.size()); }
        } wipe{data};
        auto root = decode(data);
        if (text(root, "version") != "ukku-credentials/v1")
            throw std::invalid_argument("unsupported ukku credentials");
        configure(field(root, "license"), &root);
        auto pem = root.find("enrollment_private_key");
        if (pem == root.end() || !pem->is_string()) throw std::invalid_argument("missing ukku enrollment key");
        auto& key = pem->get_ref<std::string&>();
        if (key.size() > 16384 || !key.starts_with("-----BEGIN PRIVATE KEY-----"))
            throw std::invalid_argument("expected an Ed25519 enrollment key");
        config.enrollment_signer = parse_signer(std::move(key));
    }
    VerificationKeys keys(explicit_keys ? explicit_keys : embedded.empty() ? nullptr : embedded.c_str());
    if (thumbprint(jwk(config.enrollment_signer)) != config.license->enrollment_thumbprint)
        throw std::invalid_argument("enrollment key does not match the license");
    const auto replica = std::filesystem::absolute(options.state_dir) / options.instance_id;
    config.instance_signer = instance_signer(replica);
    config.state = std::make_shared<FileStateStore>(replica / "lease.json");
    return {std::move(config), std::move(keys), options.retain_lease};
}

inline ValidationInput request(const Access& input, const char* kind) {
    return {input.api_key, input.scope, input.source_ip, input.remote_ip, kind, input.consumer_id,
            input.origin, input.client_ip, input.operation_id};
}

inline AccessDecision require_allowed(AccessDecision decision) {
    if (!decision.allowed()) throw AccessDenied(std::move(decision));
    return decision;
}

inline Approval approval(AccessDecision decision) {
    if (decision.valid || decision.reason != "authorization_issued" || !decision.authorization_token)
        throw AccessDenied(std::move(decision));
    return {std::move(*decision.authorization_token)};
}

} // namespace detail
} // namespace ukku::runtime
