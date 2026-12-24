#pragma once

#include <exception>
#include <string>

namespace inventory {
enum class Operation { inventory, catalog };
enum class Result { success, missing, denied, limited, unavailable };

template<class Client, class Read>
Result run(Client& client, const std::string& key, Read read, Operation operation = Operation::inventory) {
    if (key.empty()) return Result::missing;
    try {
        client.ensure_lease();
    } catch (const std::exception&) {
        return Result::unavailable;
    }

    auto result = Result::unavailable;
    try {
        const auto decision = operation == Operation::catalog
            ? client.validate({key, "catalog:read", {}, {}, "publishable"})
            : client.validate({key, "inventory:read", {}, {}, "secret"});
        if (decision.valid) {
            read();
            result = Result::success;
        } else {
            result = (decision.reason == "rate_limited" || decision.reason == "ip_rate_limited")
                ? Result::limited : Result::denied;
        }
    } catch (const std::exception&) {
        // Preserve the failure while still releasing the acquired lease.
    }
    try {
        client.release();
    } catch (const std::exception&) {
        return Result::unavailable;
    }
    return result;
}
}
