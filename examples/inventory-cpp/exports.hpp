#pragma once

#include <ukku/runtime.hpp>

#include <chrono>
#include <map>
#include <mutex>
#include <optional>
#include <set>
#include <string>
#include <string_view>
#include <utility>

namespace inventory {

// Save one approved SKU with a server-generated ID after checking access.
struct SavedExport {
    std::string id, owner, consumer, sku, api_key, origin, address;
};

struct Request {
    std::string id, user, consumer, api_key, origin, address;
};

struct Response {
    int status;
    std::string token{};
    std::string_view cache_control = "no-store";
};

inline bool blank(std::string_view value) {
    return value.find_first_not_of(" \r\n\t") == std::string_view::npos;
}

struct RuntimeApprovals {
    decltype(ukku::runtime::start())& client;

    std::string issue(const ukku::runtime::Access& input) {
        return client.issue_authorization(input, 60).token;
    }

    void redeem(const ukku::runtime::Access& input, const std::string& token) {
        client.redeem_authorization(input, token);
    }
};

class Exports {
    using Clock = std::chrono::steady_clock;
    mutable std::mutex gate;
    std::map<std::string, SavedExport> saved;
    std::map<std::string, Clock::time_point> attempts;
    std::set<std::string> pending;
    std::map<std::string, std::string> jobs;

    // Caller holds the lock. The session, consumer and socket address are trusted.
    bool matches(const Request& request) const {
        auto it = saved.find(request.id);
        if (it == saved.end()) return false;
        const auto& item = it->second;
        return request.user == item.owner && request.consumer == item.consumer &&
               request.api_key == item.api_key && request.origin == item.origin &&
               request.address == item.address;
    }

    static ukku::runtime::Access context(const Request& request) {
        return {request.api_key, "exports:create", request.origin, request.address,
                request.consumer, request.id};
    }

public:
    bool save(SavedExport item) {
        if (blank(item.id) || blank(item.owner) || blank(item.consumer) || blank(item.sku) ||
            blank(item.api_key) || blank(item.origin) || blank(item.address)) return false;
        std::lock_guard lock(gate);
        auto id = item.id;
        return saved.emplace(std::move(id), std::move(item)).second;
    }

    std::optional<std::string> queued_sku(const std::string& id) const {
        std::lock_guard lock(gate);
        if (auto job = jobs.find(id); job != jobs.end()) return job->second;
        return std::nullopt;
    }

    // POST /exports/authorize
    template <class Approvals>
    Response authorize(Approvals& client, const Request& request) {
        {
            std::lock_guard lock(gate);
            if (!matches(request)) return {403};
            if (pending.contains(request.id) || jobs.contains(request.id)) return {409};
            auto now = Clock::now();
            auto last = attempts.find(request.user);
            if (last != attempts.end() && now - last->second < std::chrono::seconds(60)) {
                return {429};
            }
            attempts[request.user] = now;
        }
        try {
            auto token = client.issue(context(request));
            if (blank(token)) return {403};
            return {200, std::move(token)};
        } catch (...) {
            return {403};
        }
    }

    // POST /exports. Do not hold the application lock across a network call.
    template <class Approvals>
    Response submit(Approvals& client, const Request& request, const std::string& token) {
        {
            std::lock_guard lock(gate);
            if (!matches(request)) return {403};
            if (blank(token)) return {400};
            if (jobs.contains(request.id) || !pending.insert(request.id).second) return {409};
        }
        try {
            client.redeem(context(request), token);
        } catch (...) {
            std::lock_guard lock(gate);
            pending.erase(request.id);
            return {403};
        }
        std::lock_guard lock(gate);
        jobs.emplace(request.id, saved.at(request.id).sku);
        pending.erase(request.id);
        return {202};
    }
};

} // namespace inventory
