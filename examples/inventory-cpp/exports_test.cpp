#include "exports.hpp"
#include <map>
#include <stdexcept>
#include <vector>

template int inventory::handle_export(inventory::ExportExchange&, ukku::runtime::RuntimeClient&);

namespace {
using inventory::ApprovedExport;
using ukku::runtime::Decision;
using ukku::runtime::ValidationInput;

void check(bool condition) {
    if (!condition) throw std::runtime_error("Export check failed");
}

struct Request : inventory::ExportExchange {
    std::string route = "/exports/authorize", user = "owner", peer = "192.0.2.1";
    ApprovedExport job{"export-1", "owner", "store"};
    std::map<std::string, std::string, std::less<>> headers{
        {"X-API-Key", "example"}, {"Origin", "https://shop.example"}, {"X-Forwarded-For", "192.0.2.99"}
    };
    std::map<std::string, std::string> response;
    std::string issued;
    std::vector<std::string> jobs;

    std::string method() const override { return "POST"; }
    std::string path() const override { return route; }
    std::string single_header(std::string_view name) const override {
        const auto it = headers.find(name);
        return it == headers.end() ? "" : it->second;
    }
    std::string peer_address() const override { return peer; }
    std::string authenticated_user() const override { return user; }
    std::optional<ApprovedExport> approved_export(const std::string&) override { return job; }
    void enqueue_once(const std::string& id) override { jobs.push_back(id); }
    void set_response_header(std::string_view name, const std::string& value) override {
        response[std::string(name)] = value;
    }
    void set_token_body(const std::string& token) override { issued = token; }
};

struct Validator {
    int now = 0, calls = 0, expires = 0;
    std::string operation, token;

    Decision validate(const ValidationInput& input) {
        ++calls;
        check(input.api_key == "example" && input.key_kind == "publishable");
        check(input.scope == "exports:create" && input.consumer_id == "store");
        Decision result{};
        if (input.origin != "https://shop.example") {
            result.reason = "origin_denied";
        } else if (input.client_ip == "192.0.2.2") {
            result.reason = "ip_rate_limited";
            result.retry_after = std::chrono::seconds(2);
        } else if (input.issue_authorization_seconds) {
            check(input.client_ip == "192.0.2.1" && input.authorization_token.empty());
            check(input.issue_authorization_seconds == 60);
            operation = input.operation_id;
            expires = now + 60;
            token = "sample-" + std::to_string(calls);
            result.authorization_token = token;
            result.reason = "authorization_issued";
        } else if (input.authorization_token == "timeout") {
            throw std::runtime_error("Unavailable");
        } else {
            result.valid = now < expires && operation == input.operation_id && input.authorization_token == token;
            result.reason = result.valid ? "valid" : "authorization_invalid";
            if (result.valid) token.clear();
        }
        return result;
    }
};
}

int main() {
    Request request;
    Validator client;
    auto send = [&](int expected, std::optional<std::string> token = {}) {
        request.route = token ? "/exports" : "/exports/authorize";
        request.headers["X-Export-Token"] = token.value_or("");
        request.response.clear();
        request.issued.clear();
        check(inventory::handle_export(request, client) == expected);
        check(request.response["Cache-Control"] == "no-store");
        check((expected == 200) == !request.issued.empty());
        if (expected == 429) check(request.response["Retry-After"] == "2");
        return request.issued;
    };

    request.user.clear();
    send(401);
    request.user = "other";
    send(403);
    request.user = "owner";
    request.job.consumer_id.clear();
    send(403);
    request.job.consumer_id = "store";
    request.headers.erase("Origin");
    send(403);
    request.headers["Origin"] = "https://shop.example";
    send(403, "");
    check(client.calls == 0);
    request.headers["Origin"] = "https://other.example";
    send(403);
    request.headers["Origin"] = "https://shop.example";
    request.peer = "192.0.2.2";
    send(429);
    request.peer = "192.0.2.1";
    const auto expired = send(200);
    client.now += 60;
    send(403, expired);
    const auto token = send(200);
    request.job.id = "export-2";
    send(403, token);
    request.job.id = "export-1";
    request.user = "other";
    send(403, token);
    request.user = "owner";
    send(503, "timeout");
    check(request.jobs.empty());
    send(202, token);
    send(403, token);
    check(request.jobs == std::vector<std::string>{"export-1"});
}
