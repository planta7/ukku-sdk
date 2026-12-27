#include "inventory.hpp"

#include <iostream>
#include <stdexcept>
#include <string_view>

void export_checks();

namespace {
void expect(bool ok) {
    if (!ok) throw std::logic_error("Unexpected read result.");
}

struct FakeReader {
    struct Input {
        std::string key, scope;
    };

    struct Decision {
        bool verified;
        bool allowed() const { return verified; }
    };

    std::string_view scope;
    bool publishable;
    bool granted = true;
    bool available = true;
    int calls = 0;

    Decision validate(const Input& input, bool browser) {
        ++calls;
        if (!available) throw std::runtime_error("Unavailable.");
        return {granted && browser == publishable && scope == input.scope &&
                input.key == (browser ? "public" : "secret")};
    }

    Decision check(const Input& input) { return validate(input, false); }
    Decision check_public(const Input& input) { return validate(input, true); }
};

void read_checks() {
    struct Case {
        std::string_view command, file, scope;
        bool publishable;
        std::string_view output;
    };
    for (const auto& test : {
             Case{"inventory", "consumer.key", "inventory:read", false, "SKU,Quantity\nA100,12"},
             Case{"catalog", "catalog.key", "catalog:read", true, "SKU\nA100"},
             Case{"report", "consumer.key", "reports:read", false, R"({"report":"ready"})"},
         }) {
        auto operation = inventory::parse(test.command).value();
        expect(inventory::key_file(operation) == test.file);
        FakeReader reader{test.scope, test.publishable};
        auto read = [&](const std::string& key) {
            return inventory::read(operation, key, [&](const auto& api_key, auto route) {
                return inventory::allowed(reader, api_key, route);
            });
        };
        auto key = test.publishable ? "public" : "secret";
        expect(!read("") && reader.calls == 0);
        expect(read(key) == test.output);
        expect(!read(test.publishable ? "secret" : "public"));
        reader.scope = "wrong";
        expect(!read(key));
        reader.scope = test.scope;
        reader.granted = false;
        expect(!read(key));
        reader.available = false;
        bool failed = false;
        try {
            read(key);
        } catch (const std::runtime_error&) {
            failed = true;
        }
        expect(failed);
    }
    expect(!inventory::parse("unknown"));
}
} // namespace

int main() {
    try {
        read_checks();
        export_checks();
        std::cout << "All checks passed.\n";
        return 0;
    } catch (const std::exception& error) {
        std::cerr << error.what() << '\n';
        return 1;
    }
}
