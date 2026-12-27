#pragma once

#include <chrono>
#include <cstdint>
#include <filesystem>
#include <functional>
#include <map>
#include <memory>
#include <optional>
#include <span>
#include <stdexcept>
#include <string>
#include <string_view>
#include <vector>

#include <ukku/runtime/models.hpp>

namespace ukku::runtime {

using Bytes = std::vector<std::uint8_t>;
using Metadata = std::map<std::string, std::string>;

struct AuthenticationError : std::runtime_error {
    using std::runtime_error::runtime_error;
};

struct StateError : std::runtime_error {
    using std::runtime_error::runtime_error;
};

enum class Category { Allowed, RateLimit, UsageLimit, License, Instance, Denied };

inline Category denial_category(std::string_view reason) {
    if (reason.ends_with("rate_limited")) return Category::RateLimit;
    if (reason == "usage_limit_exceeded") return Category::UsageLimit;
    if (reason.starts_with("license_")) return Category::License;
    if (reason == "instance_limit_exceeded" || reason.starts_with("runtime_instance_") ||
        reason.starts_with("runtime_lease_")) return Category::Instance;
    return Category::Denied;
}

struct HTTPError : std::runtime_error {
    int status;
    std::string reason;
    std::optional<std::string> rate_limit;
    std::optional<std::chrono::seconds> retry_after;

    Category category() const { return denial_category(reason); }

    HTTPError(int code, std::string why, std::optional<std::string> rate,
              std::optional<std::chrono::seconds> retry)
        : std::runtime_error("ukku runtime returned HTTP " + std::to_string(code) + " (" + why + ")"),
          status(code), reason(std::move(why)), rate_limit(std::move(rate)), retry_after(retry) {}
};

struct TransportError : std::runtime_error {
    int code;
    TransportError(int value, const std::string& message) : std::runtime_error(message), code(value) {}
};

struct Signer {
    Bytes public_key;
    std::function<Bytes(std::span<const std::uint8_t>)> sign;
};

struct LicenseIdentity {
    std::string license_id;
    std::string lineage_id;
    std::string enrollment_key_id;
    std::string enrollment_thumbprint;
};

struct LeaseState {
    Lease lease;
    std::string instance_thumbprint;
    TimePoint renew_at;
};

class StateStore {
public:
    virtual ~StateStore() = default;
    virtual std::optional<LeaseState> load() = 0;
    virtual void save(const std::optional<LeaseState>& state) = 0;
};

struct TLSOptions {
    std::filesystem::path ca_file;
    std::filesystem::path certificate_file;
    std::filesystem::path private_key_file;
};

struct Config {
    std::string validator_url;
    std::filesystem::path unix_socket;
    std::string socket_origin;
    TLSOptions tls;
    std::chrono::milliseconds timeout{20'000};
    std::filesystem::path license_file;
    std::optional<LicenseIdentity> license;
    Signer enrollment_signer;
    Signer instance_signer;
    std::string instance_id;
    Metadata instance_metadata;
    std::shared_ptr<StateStore> state;
};

struct CallOptions {
    std::string traceparent;
};

struct ValidationInput {
    std::string api_key;
    std::string scope;
    std::string source_ip;
    std::string remote_ip;
    std::string key_kind{"secret"};
    std::optional<std::string> consumer_id{};
    std::string origin{};
    std::string client_ip{};
    std::string operation_id{};
    std::string authorization_token{};
    std::optional<int> issue_authorization_seconds{};
};

} // namespace ukku::runtime
