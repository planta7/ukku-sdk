#include "inventory.hpp"

#include <iostream>
#include <stdexcept>

namespace {
struct Request {
    std::string key, scope, source_ip, remote_ip, key_kind;
};
struct Decision {
    bool valid;
    std::string reason;
};
struct TestClient {
    std::string scenario;
    std::string events;

    void ensure_lease() {
        events += 'E';
        if (scenario == "lease") throw std::runtime_error("lease");
    }
    Decision validate(Request request) {
        events += 'V';
        const bool catalog = scenario.starts_with("catalog");
        if (request.scope != (catalog ? "catalog:read" : "inventory:read") ||
            request.key_kind != (catalog ? "publishable" : "secret") || request.key != "synthetic") events += '!';
        if (scenario == "timeout") throw std::runtime_error("timeout");
        if (scenario == "catalog_limit") return {false, "ip_rate_limited"};
        if (scenario == "catalog_denied" || scenario == "key_kind_mismatch" || scenario == "snapshot_expired" ||
            scenario == "wrong_scope" || scenario == "rate_limited") return {false, scenario};
        return {true, {}};
    }
    void release() {
        events += 'R';
        if (scenario == "release") throw std::runtime_error("release");
    }
};
}

int main() {
    using inventory::Result;
    int failures = 0;
    auto check = [&](std::string scenario, Result expected, std::string events) {
        TestClient client{scenario, {}};
        auto result = inventory::run(client, scenario == "missing" ? "" : "synthetic", [&] {
            client.events += 'I';
            if (scenario == "read") throw std::runtime_error("read");
        }, scenario.starts_with("catalog") ? inventory::Operation::catalog : inventory::Operation::inventory);
        if (result != expected || client.events != events) {
            std::cerr << "Failed scenario " << scenario << '\n';
            ++failures;
        }
    };
    check("success", Result::success, "EVIR");
    check("catalog", Result::success, "EVIR");
    check("catalog_denied", Result::denied, "EVR");
    check("catalog_limit", Result::limited, "EVR");
    check("key_kind_mismatch", Result::denied, "EVR");
    check("snapshot_expired", Result::denied, "EVR");
    check("missing", Result::missing, "");
    check("wrong_scope", Result::denied, "EVR");
    check("rate_limited", Result::limited, "EVR");
    check("timeout", Result::unavailable, "EVR");
    check("lease", Result::unavailable, "E");
    check("release", Result::unavailable, "EVIR");
    check("read", Result::unavailable, "EVIR");
    return failures != 0;
}
