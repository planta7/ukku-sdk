#include "inventory.hpp"

#include <iostream>

int main(int argc, char** argv) {
    auto operation = argc == 2 ? inventory::parse(argv[1]) : std::nullopt;
    if (!operation) {
        std::cerr << "Usage: inventory inventory|catalog|report\n";
        return 2;
    }

    try {
        auto key = inventory::read_key(*operation);
        auto client = inventory::open_runtime();
        std::optional<std::string_view> data;
        try {
            data = inventory::read(*operation, key, [&](const auto& api_key, auto route) {
                return inventory::allowed(client, api_key, route);
            });
        } catch (...) {
            client.close();
            throw;
        }
        client.close();

        if (data) {
            std::cout << *data << '\n';
            return 0;
        }
        std::cerr << "Access denied.\n";
    } catch (...) {
        std::cerr << "Unable to complete the protected read.\n";
    }
    return 1;
}
