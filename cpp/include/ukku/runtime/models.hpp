// Code generated from https://ukku.io/docs/openapi.yaml. DO NOT EDIT.
#pragma once

#include <chrono>
#include <optional>
#include <string>
#include <string_view>
#include <vector>
#include <nlohmann/json.hpp>

namespace ukku::runtime {

using TimePoint = std::chrono::sys_time<std::chrono::milliseconds>;

enum class ConfigurationSource {
    ProductDefault,
    LicenseOverride,
    APIKeyOverride,
};

inline std::optional<ConfigurationSource> configuration_source(std::string_view value) {
    if (value == "product_default") return ConfigurationSource::ProductDefault;
    if (value == "license_override") return ConfigurationSource::LicenseOverride;
    if (value == "api_key_override") return ConfigurationSource::APIKeyOverride;
    return std::nullopt;
}

enum class ConfigurationValueType {
    String,
    Int,
    Float,
    Bool,
    Json,
};

inline std::optional<ConfigurationValueType> configuration_value_type(std::string_view value) {
    if (value == "string") return ConfigurationValueType::String;
    if (value == "int") return ConfigurationValueType::Int;
    if (value == "float") return ConfigurationValueType::Float;
    if (value == "bool") return ConfigurationValueType::Bool;
    if (value == "json") return ConfigurationValueType::Json;
    return std::nullopt;
}

struct Lease {
    std::string id{};
    std::string instance_id{};
    std::string lineage_id{};
    std::string license_id{};
    TimePoint issued_at{};
    TimePoint expires_at{};
};

struct Decision {
    bool valid{};
    std::string reason{};
    std::optional<std::string> consumer_id{};
    std::optional<std::string> key_id{};
    std::optional<std::string> key_kind{};
    std::optional<std::string> rate_limit;
    std::optional<std::chrono::seconds> retry_after;
    std::optional<std::string> authorization_token{};
};

struct ConfigurationEntry {
    std::string product_id{};
    std::string key{};
    ConfigurationValueType value_type{};
    bool secret{};
    bool masked{};
    ConfigurationSource source{};
    std::optional<nlohmann::json> value;
};

struct Configuration {
    std::string product_id{};
    TimePoint generated_at{};
    std::vector<ConfigurationEntry> entries{};
    std::optional<std::string> license_id{};
    std::optional<std::string> api_key_id{};
    std::string raw_json;
};

} // namespace ukku::runtime
