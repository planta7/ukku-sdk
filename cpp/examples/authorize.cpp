#include <ukku/runtime.hpp>

#include <cstdlib>
#include <filesystem>
#include <fstream>
#include <iostream>
#include <string>
#include <string_view>

int main(int argc, char** argv) {
    if (argc != 2 || std::string_view(argv[1]).find_first_not_of(" \t\r\n") == std::string_view::npos) {
        std::cerr << "Usage: authorize SCOPE\n";
        return 2;
    }
    try {
        const auto* dir = std::getenv("UKKU_EXAMPLE_BUNDLE_DIR");
        std::ifstream input(std::filesystem::path(dir ? dir : ".") / "consumer.key");
        std::string key, extra;
        if (!(input >> key) || input >> extra || input.bad()) {
            std::cerr << "Missing or unreadable consumer.key.\n";
            return 1;
        }

        ukku::runtime::StartOptions options{};
        if (const auto* ca = std::getenv("UKKU_VALIDATOR_CA_FILE"); ca && *ca) {
            options.tls.ca_file = ca;
        }
        auto client = ukku::runtime::start(options);
        try {
            client.require({key, argv[1]});
        } catch (...) {
            client.close();
            throw;
        }
        client.close();
        std::cout << "allowed\n";
        return 0;
    } catch (...) {
        std::cerr << "Authorization failed.\n";
        return 1;
    }
}
