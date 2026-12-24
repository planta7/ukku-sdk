// Code generated from https://ukku.io/docs/openapi.yaml. DO NOT EDIT.
#pragma once

#include <string_view>

namespace ukku::runtime::contract {
inline constexpr std::string_view api_version = "2026-12-12";
inline constexpr std::string_view version_header = "Ukku-Version";
inline constexpr std::string_view keys_path = "/.well-known/ukku-runtime-jwks.json";
inline constexpr std::string_view enroll_path = "/runtime/instances/enroll";
inline constexpr std::string_view renew_path = "/runtime/instances/{id}/leases/renew";
inline constexpr std::string_view release_path = "/runtime/instances/{id}/leases/release";
inline constexpr std::string_view validate_path = "/validate";
inline constexpr std::string_view license_config_path = "/runtime/configuration/license";
inline constexpr std::string_view key_config_path = "/runtime/configuration/api-key";
inline constexpr std::string_view lineage_header = "Ukku-License-Lineage-Id";
inline constexpr std::string_view license_header = "Ukku-License-Id";
inline constexpr std::string_view instance_header = "Ukku-Runtime-Instance-Id";
inline constexpr std::string_view lease_header = "Ukku-Runtime-Lease-Id";
} // namespace ukku::runtime::contract
