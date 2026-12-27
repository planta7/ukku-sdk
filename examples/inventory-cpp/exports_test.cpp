#include "exports.hpp"

#include <atomic>
#include <future>
#include <stdexcept>

namespace {
using namespace inventory;

void expect(bool ok) {
    if (!ok) throw std::logic_error("Unexpected export result.");
}

const Request owner{"one", "user", "store", "public", "https://shop.example", "192.0.2.1"};

struct FakeApprovals {
    std::atomic_int issues = 0, redemptions = 0;
    bool expired = false, unavailable = false, empty = false;

    bool valid(const ukku::runtime::Access& input) const {
        return !unavailable && input.operation_id == owner.id && input.api_key == owner.api_key &&
               input.scope == "exports:create" && input.consumer_id == owner.consumer &&
               input.origin == owner.origin && input.client_ip == owner.address;
    }

    std::string issue(const ukku::runtime::Access& input) {
        ++issues;
        if (!valid(input)) throw std::runtime_error("Issue failed.");
        return empty ? "" : "once";
    }

    void redeem(const ukku::runtime::Access& input, const std::string& token) {
        ++redemptions;
        if (expired || issues != 1 || !valid(input) || token != "once") {
            throw std::runtime_error("Redemption failed.");
        }
    }
};

struct Fixture {
    Exports app;
    FakeApprovals fake;

    Fixture() {
        SavedExport item{owner.id, owner.user, owner.consumer, "A100", owner.api_key,
                         owner.origin, owner.address};
        expect(app.save(item));
        expect(!app.save(item));
        item.id = "two";
        item.sku = "B200";
        expect(app.save(item));
    }
};

void ownership_checks() {
    Fixture f;
    auto denied = [&](std::string Request::*field, const std::string& value) {
        auto other = owner;
        other.*field = value;
        expect(f.app.authorize(f.fake, other).status == 403);
        expect(f.app.submit(f.fake, other, "once").status == 403);
    };
    denied(&Request::id, "missing");
    denied(&Request::user, "other");
    denied(&Request::consumer, "");
    denied(&Request::consumer, "other");
    denied(&Request::api_key, "");
    denied(&Request::api_key, "other");
    denied(&Request::origin, "");
    denied(&Request::origin, "https://other.example");
    denied(&Request::address, "192.0.2.2");
    expect(f.fake.issues == 0 && f.fake.redemptions == 0);
}

void failed_checks() {
    for (bool unavailable : {false, true}) {
        Fixture issue;
        issue.fake.unavailable = unavailable;
        issue.fake.empty = !unavailable;
        auto rejected = issue.app.authorize(issue.fake, owner);
        expect(rejected.status == 403 && rejected.token.empty());

        Fixture redeem;
        auto approval = redeem.app.authorize(redeem.fake, owner);
        redeem.fake.expired = !unavailable;
        redeem.fake.unavailable = unavailable;
        expect(redeem.app.submit(redeem.fake, owner, approval.token).status == 403);
        expect(!redeem.app.queued_sku(owner.id));
    }
}

void single_job() {
    Fixture f;
    auto approval = f.app.authorize(f.fake, owner);
    expect(approval.status == 200 && approval.cache_control == "no-store");
    expect(!f.app.queued_sku(owner.id));
    auto other = owner;
    other.id = "two";
    expect(f.app.authorize(f.fake, other).status == 429 && f.fake.issues == 1);
    expect(f.app.submit(f.fake, owner, "").status == 400 && f.fake.redemptions == 0);
    expect(f.app.submit(f.fake, other, approval.token).status == 403);
    expect(!f.app.queued_sku(other.id));

    auto submit = [&] { return f.app.submit(f.fake, owner, approval.token).status; };
    auto first = std::async(std::launch::async, submit);
    auto a = submit(), b = first.get();
    expect((a == 202 && b == 409) || (a == 409 && b == 202));
    expect(f.app.queued_sku(owner.id) == "A100");
    expect(submit() == 409 && f.fake.redemptions == 2);
}
} // namespace

void export_checks() {
    ownership_checks();
    failed_checks();
    single_job();
}
