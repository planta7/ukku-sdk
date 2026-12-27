#pragma once

#include <ukku/runtime.hpp>

#include <cstdlib>
#include <filesystem>
#include <fstream>
#include <optional>
#include <stdexcept>
#include <string>
#include <string_view>

namespace inventory {

enum class Read { inventory, catalog, report };

inline std::optional<Read> parse(std::string_view command) {
    if (command == "inventory") return Read::inventory;
    if (command == "catalog") return Read::catalog;
    if (command == "report") return Read::report;
    return std::nullopt;
}

inline const char* key_file(Read operation) {
    return operation == Read::catalog ? "catalog.key" : "consumer.key";
}

inline std::string read_key(Read operation) {
    const auto* dir = std::getenv("UKKU_EXAMPLE_BUNDLE_DIR");
    std::ifstream input(std::filesystem::path(dir ? dir : ".") / key_file(operation));
    std::string key, extra;
    if (!(input >> key) || input >> extra || input.bad()) {
        throw std::runtime_error("Missing or unreadable API key.");
    }
    return key;
}

inline auto open_runtime() {
    const auto* ca = std::getenv("UKKU_VALIDATOR_CA_FILE");
    if (!ca || !*ca) return ukku::runtime::start();
    ukku::runtime::StartOptions options{};
    options.tls.ca_file = ca;
    return ukku::runtime::start(options);
}

template <class Client>
inline bool allowed(Client& client, const std::string& key, Read operation) {
    switch (operation) {
    case Read::inventory:
        return client.check({key, "inventory:read"}).allowed();
    case Read::catalog:
        return client.check_public({key, "catalog:read"}).allowed();
    case Read::report:
        return client.check({key, "reports:read"}).allowed();
    }
    return false;
}

template <class Check>
std::optional<std::string_view> read(Read operation, const std::string& key, Check check) {
    if (key.find_first_not_of(" \r\n\t") == std::string::npos || !check(key, operation)) {
        return std::nullopt;
    }
    switch (operation) {
    case Read::inventory: return "SKU,Quantity\nA100,12";
    case Read::catalog: return "SKU\nA100";
    case Read::report: return R"({"report":"ready"})";
    }
    return std::nullopt;
}

} // namespace inventory
