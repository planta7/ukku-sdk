#include "inventory.hpp"
#include <ukku/runtime.hpp>

#include <filesystem>
#include <fstream>
#include <iostream>
#include <memory>
#include <utility>

namespace {
using inventory::Result;
using inventory::Operation;

Result execute(const std::string& origin, const std::string& ca_file,
               const std::filesystem::path& bundle, const std::string& instance_id,
               Operation operation) {
    using namespace ukku::runtime;
    std::ifstream input(bundle / (operation == Operation::catalog ? "catalog.key" : "consumer.key"));
    std::string key;
    if (!std::getline(input, key)) return Result::missing;
    if (key.ends_with('\r')) key.pop_back();
    if (key.empty() || input.peek() != std::char_traits<char>::eof() || input.bad())
        return Result::missing;

    const auto replica = bundle / instance_id;
    Config config;
    config.validator_url = origin;
    config.tls.ca_file = ca_file;
    config.license_file = bundle / "license.json";
    config.enrollment_signer = load_signer(bundle / "enrollment.pem");
    config.instance_signer = load_signer(replica / "instance.pem");
    config.instance_id = instance_id;
    config.state = std::make_shared<FileStateStore>(replica / "lease.json");
    RuntimeClient client(std::move(config));

    return inventory::run(client, key, [operation] {
        std::cout.exceptions(std::ios::badbit | std::ios::failbit);
        if (operation == Operation::catalog) {
            std::cout << "SKU\nBOLT-M6\nWASHER-M6\n" << std::flush;
            return;
        }
        std::cout << "SKU,Quantity\nBOLT-M6,125\nWASHER-M6,250\n" << std::flush;
    }, operation);
}
}

int main(int argc, char** argv) {
    if (argc != 5 && !(argc == 6 && std::string(argv[5]) == "catalog")) {
        std::cerr << "Usage: inventory HTTPS_ORIGIN CA_PEM BUNDLE INSTANCE_ID [catalog]\n";
        return 2;
    }
    const std::string origin = argv[1], instance = argv[4];
    if (!origin.starts_with("https://") || origin.size() <= 8 ||
        origin.find_first_of("/?#@ \t\r\n", 8) != std::string::npos ||
        !*argv[2] || !*argv[3] || instance.empty() || instance == "." || instance == ".." ||
        instance.find_first_of("/\\") != std::string::npos) {
        std::cerr << "Invalid validator origin, file path or instance ID.\n";
        return 2;
    }

    try {
        switch (execute(origin, argv[2], argv[3], instance,
                        argc == 6 ? Operation::catalog : Operation::inventory)) {
        case Result::success: return 0;
        case Result::missing: std::cerr << "Missing or malformed consumer key.\n"; return 2;
        case Result::denied: std::cerr << "Access denied.\n"; return 3;
        case Result::limited: std::cerr << "Rate limit reached.\n"; return 4;
        case Result::unavailable: break;
        }
    } catch (const std::exception&) {
        // SDK diagnostics can contain sensitive configuration.
    }
    std::cerr << "Inventory request or lease management failed.\n";
    return 5;
}
