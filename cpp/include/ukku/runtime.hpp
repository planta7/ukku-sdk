#pragma once

#include <condition_variable>
#include <stop_token>
#include <thread>

#include <ukku/runtime/start.hpp>

namespace ukku::runtime {

namespace detail {
inline const std::regex token_shape{"ua_[A-Za-z0-9_-]{43}"};

inline Decision validation_decision(const Verified& response, const ValidationInput& input) {
    const auto result = detail::decode(response.body);
    const auto& allowed = detail::field(result, "valid");
    const auto reason = detail::text(result, "reason");
    const auto key = detail::optional_text(result, "key_id");
    const auto kind = detail::optional_text(result, "key_kind");
    const auto consumer = detail::optional_text(result, "consumer_id");
    const auto token = detail::optional_text(result, "authorization_token");
    if ((reason == "authorization_issued" ? (!input.issue_authorization_seconds || !token || !detail::matches(*token, token_shape)) : token.has_value()) ||
        (input.issue_authorization_seconds && reason == "valid") ||
        !allowed.is_boolean() || !detail::matches(reason, detail::key_id) ||
        allowed.get<bool>() != (reason == "valid") ||
        (allowed.get<bool>() ? (!key || !detail::matches(*key, detail::uuid) ||
            kind != input.key_kind || consumer != input.consumer_id) : (key || kind || consumer)))
        throw AuthenticationError("invalid ukku runtime validation decision");
    return {allowed.get<bool>(), reason, consumer, key, kind, response.rate_limit, response.retry_after, token};
}
} // namespace detail

class RuntimeClient {
    friend RuntimeClient start(StartOptions);

    explicit RuntimeClient(detail::Prepared prepared)
        : RuntimeClient(std::move(prepared.config), std::move(prepared.keys)) {
        ensure_lease();
        managed_ = true;
        release_on_close_ = !prepared.retain_lease;
        renewal_ = std::jthread([this](std::stop_token stop) { renew_background(stop); });
    }

    RuntimeClient(Config config, detail::VerificationKeys keys)
        : transport_(config), keys_(std::move(keys)), license_(select_license(config)),
          enrollment_(std::move(config.enrollment_signer)), instance_(std::move(config.instance_signer)),
          instance_id_(std::move(config.instance_id)), instance_jwk_(detail::jwk(instance_)),
          instance_thumbprint_(detail::thumbprint(instance_jwk_)),
          metadata_(normalize(std::move(config.instance_metadata))), store_(std::move(config.state)),
          margin_(0.1 + detail::sha256(license_.lineage_id + "/" + instance_id_)[0] / 2550.0) {
        if (!store_ || !detail::matches(instance_id_, detail::instance_id))
            throw std::invalid_argument("a state store and canonical ukku runtime instance ID are required");
        const auto enrollment_thumbprint = detail::thumbprint(detail::jwk(enrollment_));
        if (enrollment_thumbprint != license_.enrollment_thumbprint || enrollment_thumbprint == instance_thumbprint_)
            throw std::invalid_argument("runtime enrollment key must match the license and differ from the instance key");
    }

public:
    explicit RuntimeClient(Config config) : RuntimeClient(std::move(config), detail::VerificationKeys{}) {}

    ~RuntimeClient() {
        // Explicit close() reports release errors. Destruction must be safe while unwinding.
        if (managed_) {
            try { close(); } catch (...) {}
        }
    }

    RuntimeClient& raw() { return *this; }

    Status status() {
        std::scoped_lock lock(mutex_);
        if (!state_) return {instance_id_, {}, {}, false, renewal_failed_};
        const auto& lease = state_->lease;
        return {instance_id_, lease.id, lease.expires_at, !closed_ && lease.expires_at > detail::now(), renewal_failed_};
    }

    [[nodiscard]] AccessDecision check(const Access& input, const CallOptions& options = {}) {
        return {validate(detail::request(input, "secret"), options)};
    }

    [[nodiscard]] AccessDecision check_public(const Access& input, const CallOptions& options = {}) {
        return {validate(detail::request(input, "publishable"), options)};
    }

    AccessDecision require(const Access& input, const CallOptions& options = {}) {
        return detail::require_allowed(check(input, options));
    }

    [[nodiscard]] Approval issue_authorization(const Access& input, int seconds = 60, const CallOptions& options = {}) {
        if (detail::trim(input.operation_id).empty()) throw std::invalid_argument("supply an operation ID");
        auto request = detail::request(input, "publishable");
        request.issue_authorization_seconds = seconds;
        return detail::approval({validate(request, options)});
    }

    AccessDecision redeem_authorization(const Access& input, std::string token, const CallOptions& options = {}) {
        if (detail::trim(input.operation_id).empty() || !detail::matches(token, detail::token_shape))
            throw std::invalid_argument("supply an operation ID and an authorization token");
        auto request = detail::request(input, "publishable");
        request.authorization_token = std::move(token);
        return detail::require_allowed({validate(request, options)});
    }

    Settings config() { return {license_configuration()}; }
    Settings config(std::string_view key) { return {api_key_configuration(key)}; }

    Lease ensure_lease(const CallOptions& options = {}) { return ensure(options); }

    Lease renew_lease(const CallOptions& options = {}) { return ensure(options, {}, true); }

    Decision validate(const ValidationInput& input, const CallOptions& options = {}) {
        if ((input.key_kind != "secret" && input.key_kind != "publishable") ||
            (input.consumer_id && detail::trim(*input.consumer_id).empty()) ||
            detail::trim(input.api_key).empty() || detail::trim(input.scope).empty() ||
            input.scope.size() > 256 || input.scope.find('\0') != input.scope.npos)
            throw std::invalid_argument("invalid ukku runtime validation input");
        using detail::Json;
        Json payload{{"api_key", input.api_key}, {"scope", input.scope}, {"key_kind", input.key_kind}};
        if (const auto ttl = input.issue_authorization_seconds) {
            if (*ttl < 1 || *ttl > 300 || input.key_kind != "publishable" || input.operation_id.empty() || !input.authorization_token.empty())
                throw std::invalid_argument("invalid authorization request");
            payload["issue_authorization_seconds"] = *ttl;
        }
        if (!input.origin.empty()) payload["origin"] = input.origin;
        if (!input.client_ip.empty()) payload["client_ip"] = detail::ip_address(input.client_ip);
        if (!input.operation_id.empty()) payload["operation_id"] = input.operation_id;
        if (!input.authorization_token.empty()) payload["authorization_token"] = input.authorization_token;
        if (input.consumer_id) payload["consumer_id"] = *input.consumer_id;
        if (!input.remote_ip.empty()) payload["remote_ip"] = detail::ip_address(input.remote_ip);
        detail::Verified response;
        try {
            response = instance_call(contract::validate_path, payload.dump(), detail::ip_address(input.source_ip), options);
        } catch (const HTTPError& failed) {
            if (failed.status != 429 || (failed.reason != "rate_limited" && failed.reason != "ip_rate_limited")) throw;
            return {false, failed.reason, std::nullopt, std::nullopt, std::nullopt, failed.rate_limit, failed.retry_after};
        }
        return detail::validation_decision(response, input);
    }

    Configuration license_configuration(const CallOptions& options = {}) {
        return configuration(contract::license_config_path, "{}", {}, options);
    }

    Configuration api_key_configuration(std::string_view api_key, std::string_view source_ip = {},
                                        const CallOptions& options = {}) {
        if (detail::trim(api_key).empty()) throw std::invalid_argument("invalid ukku runtime configuration key");
        return configuration(contract::key_config_path, detail::Json{{"api_key", api_key}}.dump(),
                             detail::ip_address(source_ip), options);
    }

    void maintain_lease(std::stop_token stop, const CallOptions& options = {}) {
        std::condition_variable_any wake;
        while (!stop.stop_requested()) {
            ensure_lease(options);
            std::unique_lock lock(mutex_);
            const auto deadline = state_ ? state_->renew_at : detail::now();
            wake.wait_until(lock, stop, deadline, [] { return false; });
        }
    }

    void release(const CallOptions& options = {}) {
        std::scoped_lock lifecycle(lifecycle_);
        stop_renewal();
        std::scoped_lock lock(mutex_);
        if (!closed_) release_lease(options);
    }

    void close() { close(release_on_close_); }

    // Drain traffic first. Pass false to keep the current lease for a restart.
    void close(bool release_lease_on_close) {
        std::scoped_lock lifecycle(lifecycle_);
        stop_renewal();
        std::scoped_lock lock(mutex_);
        if (std::exchange(closed_, true)) return;
        if (release_lease_on_close) release_lease({});
    }

private:
    void stop_renewal() {
        if (renewal_.joinable()) {
            renewal_.request_stop();
            renewal_.join();
        }
    }

    void renew_background(std::stop_token stop) {
        std::condition_variable_any wake;
        while (!stop.stop_requested()) {
            bool failed = false;
            try {
                ensure_lease();
            } catch (...) {
                // Foreground requests also ensure a valid lease and propagate failures.
                failed = true;
            }
            std::unique_lock lock(mutex_);
            renewal_failed_ = failed;
            const auto deadline = failed || !state_ ? detail::now() + std::chrono::seconds(5) : state_->renew_at;
            wake.wait_until(lock, stop, deadline, [] { return false; });
        }
    }

    void release_lease(const CallOptions& options) {
        load();
        if (!state_) return;
        const auto& lease = state_->lease;
        if (lease.license_id != license_.license_id)
            throw StateError("obtain a ukku lease for the current license before releasing");
        if (lease.expires_at > detail::now()) {
            try {
                const auto reply = call({lease_path(contract::release_path), lease, "{}", {}}, options);
                const auto result = detail::decode(reply.body);
                if (detail::field(result, "released") != true)
                    throw AuthenticationError("invalid ukku lease release response");
            } catch (const HTTPError& failed) {
                if (!lease_expired(failed)) throw;
            }
        }
        save(std::nullopt);
    }

    struct Operation {
        std::string path;
        std::optional<Lease> lease;
        std::string body;
        std::string forwarded;
    };

    static LicenseIdentity select_license(const Config& cfg) {
        if (cfg.license.has_value() == !cfg.license_file.empty())
            throw std::invalid_argument("configure one ukku runtime license identity source");
        if (!cfg.license) return read_license_identity(cfg.license_file);
        detail::check_identity(*cfg.license);
        return *cfg.license;
    }

    static Metadata normalize(Metadata input) {
        static const std::regex key("[A-Za-z0-9._-]{1,64}");
        Metadata result;
        if (input.size() > 50) throw std::invalid_argument("too many ukku instance metadata fields");
        for (auto& [name, value] : input) {
            const auto trimmed = detail::trim(name);
            if (!detail::matches(trimmed, key) || value.size() > 1024 || value.find('\0') != value.npos ||
                !result.emplace(std::string(trimmed), std::move(value)).second)
                throw std::invalid_argument("invalid ukku instance metadata");
        }
        auto encoded = detail::Json(result).dump();
        for (const auto unicode : {"\xe2\x80\xa8", "\xe2\x80\xa9"}) {
            std::size_t offset = 0;
            while ((offset = encoded.find(unicode, offset)) != encoded.npos) {
                encoded.replace(offset, 3, "\\u2028");
                offset += 6;
            }
        }
        if (encoded.size() > 8192) throw std::invalid_argument("ukku instance metadata exceeds its size limit");
        return result;
    }

    std::string lease_path(std::string_view pattern) const {
        std::string path(pattern);
        path.replace(path.find("{id}"), 4, instance_id_);
        return path;
    }

    static bool lease_expired(const HTTPError& error) {
        return error.status == 403 && error.reason == "runtime_lease_expired";
    }

    bool matches_replica(const Lease& lease) const {
        return detail::matches(lease.id, detail::uuid) && detail::matches(lease.license_id, detail::uuid) &&
            lease.lineage_id == license_.lineage_id && lease.instance_id == instance_id_ && lease.expires_at > lease.issued_at;
    }

    void load() {
        if (loaded_) return;
        try {
            auto saved = store_->load();
            if (saved && (!matches_replica(saved->lease) || saved->instance_thumbprint != instance_thumbprint_ ||
                          saved->renew_at >= saved->lease.expires_at))
                throw StateError("saved ukku lease does not match the replica identity");
            state_ = std::move(saved);
            loaded_ = true;
        } catch (const std::exception&) {
            std::throw_with_nested(StateError("unable to load ukku runtime lease state"));
        }
    }

    void save(std::optional<LeaseState> state) {
        try {
            store_->save(state);
            state_ = std::move(state);
        } catch (const std::exception&) {
            std::throw_with_nested(StateError("unable to persist ukku runtime lease state"));
        }
    }

    Lease ensure(const CallOptions& options, std::string_view rejected = {}, bool force = false) {
        std::scoped_lock lock(mutex_);
        if (closed_) throw StateError("ukku client closed");
        load();
        const Operation enrollment{std::string(contract::enroll_path), {}, {}, {}};
        Operation operation = enrollment;
        const auto time = detail::now();
        if (state_ && state_->lease.license_id == license_.license_id && state_->lease.expires_at > time &&
            state_->lease.id != rejected) {
            if (!force && state_->renew_at > time) return state_->lease;
            operation = {lease_path(contract::renew_path), state_->lease, "{}", {}};
        }
        detail::Verified reply;
        try {
            reply = call(operation, options);
        } catch (const HTTPError& failed) {
            if (!operation.lease || !lease_expired(failed)) throw;
            operation = enrollment;
            reply = call(operation, options);
        }
        const auto document = detail::decode(reply.body);
        const auto& instance = detail::field(document, "instance");
        const auto lease = detail::lease_from(detail::field(document, "lease"));
        const auto checked_at = detail::now();
        if (!matches_replica(lease) || lease.license_id != license_.license_id || lease.expires_at <= checked_at ||
            (operation.lease && operation.lease->id != lease.id) ||
            detail::text(instance, "status") != "active" || detail::text(instance, "id") != instance_id_ ||
            detail::text(instance, "license_lineage_id") != license_.lineage_id ||
            detail::text(instance, "thumbprint") != instance_thumbprint_ ||
            detail::field(instance, "public_jwk") != instance_jwk_)
            throw AuthenticationError("ukku runtime lease response does not match this replica");
        const auto lead = std::chrono::duration_cast<std::chrono::milliseconds>((lease.expires_at - checked_at) * margin_);
        save(LeaseState{lease, instance_thumbprint_, lease.expires_at - lead});
        return lease;
    }

    detail::Verified instance_call(std::string_view path, std::string body, std::string forwarded,
                                   const CallOptions& options) {
        Operation op{std::string(path), ensure_lease(options), std::move(body), std::move(forwarded)};
        try {
            return call(op, options);
        } catch (const HTTPError& failed) {
            if (!lease_expired(failed)) throw;
            op.lease = ensure(options, op.lease->id);
            return call(op, options);
        }
    }

    Configuration configuration(std::string_view path, std::string body, std::string forwarded,
                                const CallOptions& options) {
        auto response = instance_call(path, std::move(body), std::move(forwarded), options);
        auto result = detail::decode(response.body);
        auto product = detail::text(result, "product_id");
        auto license = detail::optional_text(result, "license_id");
        auto key = detail::optional_text(result, "api_key_id");
        const auto generated = detail::timestamp(detail::text(result, "generated_at"));
        auto entries = result.find("entries");
        if (entries == result.end() || !entries->is_array() || !detail::matches(product, detail::uuid) ||
            (path == contract::license_config_path ? (license != license_.license_id || key)
                                                   : (license || !key || !detail::matches(*key, detail::uuid))))
            throw AuthenticationError("invalid ukku runtime configuration binding");
        Configuration snapshot;
        snapshot.entries.reserve(entries->size());
        for (const auto& entry : *entries) snapshot.entries.push_back(detail::configuration_entry(entry, product));
        snapshot.product_id = std::move(product);
        snapshot.license_id = std::move(license);
        snapshot.api_key_id = std::move(key);
        snapshot.generated_at = generated;
        snapshot.raw_json = std::move(response.body);
        return snapshot;
    }

    std::string enrollment_body(std::span<const std::uint8_t> nonce) const {
        std::string message = "ukku:runtime-instance-enrollment:v1";
        message += '\0';
        message.append(reinterpret_cast<const char*>(nonce.data()), nonce.size());
        message += license_.lineage_id + license_.license_id + instance_id_;
        message.append(reinterpret_cast<const char*>(instance_.public_key.data()), instance_.public_key.size());
        const auto seal = detail::proof(instance_, detail::as_bytes(message));
        detail::Json payload{{"instance_id", instance_id_}, {"public_jwk", instance_jwk_},
                             {"thumbprint", instance_thumbprint_}, {"proof", detail::base64(seal, true)}};
        if (!metadata_.empty()) payload["metadata"] = metadata_;
        return payload.dump();
    }

    detail::Verified call(const Operation& op, const CallOptions& options) {
        detail::OutHeaders headers{{detail::version_header, std::string(contract::api_version)},
                                   {detail::lineage_header, license_.lineage_id},
                                   {detail::license_header, license_.license_id}};
        if (!options.traceparent.empty()) headers["traceparent"] = options.traceparent;
        if (op.lease) {
            headers.emplace(detail::instance_header, instance_id_);
            headers.emplace(detail::lease_header, op.lease->id);
            if (!op.forwarded.empty()) headers["x-forwarded-for"] = op.forwarded;
        }
        const bool enroll = !op.lease;
        for (int attempt = 0;; ++attempt) {
            const auto request = detail::sign_request(transport_.origin().url + op.path, headers, enroll,
                enroll ? enrollment_ : instance_, enroll ? license_.enrollment_key_id : instance_thumbprint_,
                [&](const auto& nonce) { return enroll ? enrollment_body(nonce) : op.body; });
            detail::Reply reply;
            try {
                reply = transport_.send("POST", op.path, request.headers, request.body, detail::max_response);
            } catch (const TransportError& failed) {
                if (attempt != 0 || !detail::ambiguous(failed.code)) throw;
                continue;
            }
            const auto status = reply.status;
            auto authenticated = detail::authenticate(std::move(reply), request.binding, keys_);
            if (status == (enroll ? 201 : 200)) return authenticated;
            const auto reason = detail::text(detail::decode(authenticated.body), "reason");
            if (status < 400 || !detail::matches(reason, detail::key_id))
                throw AuthenticationError("unexpected signed ukku runtime status");
            throw HTTPError(status, reason, authenticated.rate_limit, authenticated.retry_after);
        }
    }

    detail::Transport transport_;
    detail::VerificationKeys keys_;
    LicenseIdentity license_;
    Signer enrollment_;
    Signer instance_;
    std::string instance_id_;
    detail::Json instance_jwk_;
    std::string instance_thumbprint_;
    Metadata metadata_;
    std::shared_ptr<StateStore> store_;
    double margin_;
    std::mutex mutex_;
    bool loaded_{false};
    std::optional<LeaseState> state_;
    std::mutex lifecycle_;
    bool managed_{false}, release_on_close_{false}, renewal_failed_{false}, closed_{false};
    std::jthread renewal_;
};

inline RuntimeClient start(StartOptions options = {}) {
    return RuntimeClient(detail::prepare(std::move(options)));
}

} // namespace ukku::runtime
