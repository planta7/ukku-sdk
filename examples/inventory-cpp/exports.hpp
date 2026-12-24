#pragma once

#include <ukku/runtime.hpp>
#include <optional>
#include <string>
#include <string_view>

namespace inventory {
struct ApprovedExport {
    std::string id, owner_id, consumer_id;
};

// Bind these operations to the current HTTPS request and the signed-in user's session.
struct ExportExchange {
    virtual ~ExportExchange() = default;
    virtual std::string method() const = 0;
    virtual std::string path() const = 0;
    // Return an empty string for a missing or repeated header.
    virtual std::string single_header(std::string_view name) const = 0;
    virtual std::string peer_address() const = 0;
    virtual std::string authenticated_user() const = 0;
    virtual std::optional<ApprovedExport> approved_export(const std::string& user) = 0;
    virtual void enqueue_once(const std::string& operation_id) = 0;
    virtual void set_response_header(std::string_view name, const std::string& value) = 0;
    virtual void set_token_body(const std::string& token) = 0;
};

template<class Client>
int handle_export(ExportExchange& request, Client& client) {
    request.set_response_header("Cache-Control", "no-store");
    const bool issuing = request.path() == "/exports/authorize";
    if (request.method() != "POST" || (!issuing && request.path() != "/exports")) return 404;

    try {
        const auto user = request.authenticated_user();
        ukku::runtime::ValidationInput input{};
        input.api_key = request.single_header("X-API-Key");
        if (user.empty() || input.api_key.empty()) return 401;
        const auto job = request.approved_export(user);
        if (!job || job->owner_id != user || job->id.empty() || job->consumer_id.empty()) return 403;

        input.key_kind = "publishable";
        input.scope = "exports:create";
        input.consumer_id = job->consumer_id;
        input.operation_id = job->id;
        input.origin = request.single_header("Origin");
        input.client_ip = request.peer_address();
        if (input.origin.empty() || input.origin == "null" || input.client_ip.empty()) return 403;
        if (issuing) {
            input.issue_authorization_seconds = 60;
        } else {
            input.authorization_token = request.single_header("X-Export-Token");
            if (input.authorization_token.empty()) return 403;
        }

        const auto decision = client.validate(input);
        if (decision.reason == "ip_rate_limited" || decision.reason == "rate_limited") {
            if (decision.retry_after) {
                request.set_response_header("Retry-After", std::to_string(decision.retry_after->count()));
            }
            return 429;
        }
        if (issuing) {
            if (decision.valid || decision.reason != "authorization_issued" ||
                !decision.authorization_token || decision.authorization_token->empty()) return 403;
            request.set_token_body(*decision.authorization_token);
            return 200;
        }
        if (!decision.valid) return 403;
        request.enqueue_once(job->id);
        return 202;
    } catch (const std::exception&) {
        return 503;
    }
}
} // namespace inventory
