#include <ukku/runtime.hpp>

#include <cstdlib>
#include <filesystem>
#include <iostream>

using namespace ukku::runtime;

namespace {

void require(bool condition, const char* message) {
    if (!condition) throw std::runtime_error(message);
}

void test_validation() {
    detail::Verified reply{};
    reply.body = R"({"valid":true,"reason":"valid","key_kind":"publishable","consumer_id":"shop",
        "key_id":"cf87e858-92f9-42e5-b1dd-816e9f4b075a"})";
    ValidationInput input{};
    input.consumer_id = "shop";
    auto reject = [&] {
        try { detail::validation_decision(reply, input); }
        catch (const AuthenticationError&) { return; }
        throw std::runtime_error("accepted a decision for a different route or consumer");
    };
    reject();
    input.key_kind = "publishable";
    require(detail::validation_decision(reply, input).key_kind == "publishable", "missing key kind");
    input.consumer_id = "other";
    reject();
    const auto token = "ua_" + std::string(43, 'a');
    reply.body = detail::Json{{"valid", false}, {"reason", "authorization_issued"}, {"authorization_token", token}}.dump();
    reject();
    input.issue_authorization_seconds = 60;
    const auto issued = detail::validation_decision(reply, input);
    require(!issued.valid && issued.authorization_token == token, "invalid authorization result");
}

void test_signature() {
    namespace wire = ukku::runtime::detail;
    const auto signer = wire::make_signer({EVP_PKEY_Q_keygen(nullptr, nullptr, "ED25519"), EVP_PKEY_free});
    wire::OutHeaders headers{{wire::lineage_header, "11592f59-02a6-42f3-a70a-04ad8ff5d920"},
                             {wire::license_header, "e64e1f31-57b1-42b9-b20c-4bdedf721512"},
                             {wire::version_header, std::string(contract::api_version)}};
    const auto build = [](const Bytes&) { return std::string(R"({"api_key":"fixture","scope":"reports:read"})"); };
    const auto request = wire::sign_request("https://validator.example/validate", headers, true,
                                           signer, "fixture", build);
    const auto retry = wire::sign_request("https://validator.example/validate", headers, true,
                                         signer, "fixture", build);
    require(request.binding.nonce != retry.binding.nonce, "retry reused the nonce");
    require(request.binding.fields.back().first == "\"ukku-version\"", "contract version was not covered");
    const auto serialized = request.headers.at("Signature-Input").substr(5);
    const auto encoded = request.headers.at("Signature");
    const auto signature = wire::unbase64(encoded.substr(6, encoded.size() - 7), false, 64);
    wire::verify(signer.public_key, wire::signing_base(request.binding.fields, serialized), signature);
    try {
        wire::verify(signer.public_key, wire::signing_base(retry.binding.fields, serialized) + "\n", signature);
        throw std::runtime_error("altered signature base was accepted");
    } catch (const AuthenticationError&) {
    }
}

void test_configuration() {
    auto json = detail::decode(R"({"product_id":"p","key":"limit","source":"license_override",
        "value_type":"int","secret":false,"masked":false,"value":9223372036854775807})");
    const auto entry = detail::configuration_entry(json, "p");
    require(entry.value_type == ConfigurationValueType::Int && entry.source == ConfigurationSource::LicenseOverride,
            "configuration enum mismatch");
    require(entry.value && entry.value->get<std::int64_t>() == INT64_MAX, "lost configuration precision");
    json["value"] = nullptr;
    require(detail::configuration_entry(json, "p").value->is_null(), "lost null");
    json.erase("value");
    require(!detail::configuration_entry(json, "p").value, "lost absence");
    json["value_type"] = "unknown";
    try {
        detail::configuration_entry(json, "p");
        throw std::runtime_error("unknown value type accepted");
    } catch (const AuthenticationError&) {
    }
}

void test_state() {
    namespace fs = std::filesystem;
    namespace wire = ukku::runtime::detail;
    const auto root = fs::temp_directory_path() / ("ukku-cpp-test-" + wire::base64(wire::nonce(), true));
    fs::create_directory(root);
    struct Cleanup {
        fs::path path;
        ~Cleanup() { std::error_code ignored; fs::remove_all(path, ignored); }
    } cleanup{root};
    const auto path = root / "lease.json";
    FileStateStore store(path);
    require(!store.load(), "missing lease file was treated as a saved lease");
    const auto start = wire::now();
    const Lease lease{"b264cc29-ed05-43e8-967a-d2111062fe40", "replica-a",
                      "bab28e20-5d1a-4257-9702-0e51dfb78a5a", "bda55035-e4e0-458e-8c11-b36755440ec6",
                      start, start + std::chrono::seconds(60)};
    store.save(LeaseState{lease, "fixture", start + std::chrono::seconds(50)});
    const auto recovered = FileStateStore(path).load();
    require(recovered && recovered->lease.id == lease.id && recovered->lease.expires_at == lease.expires_at,
            "lease recovery lost binding data");
#ifndef _WIN32
    require((fs::status(path).permissions() & (fs::perms::group_all | fs::perms::others_all)) == fs::perms::none,
            "saved lease was accessible to other users");
#endif
    store.save(std::nullopt);
    require(!store.load(), "cleared state recovered a lease");
}

template<class Error, class Fn>
void rejects(Fn run, const char* message) {
    try { run(); }
    catch (const Error&) { return; }
    throw std::runtime_error(message);
}

void test_access() {
    Access input{"key", "scope", "https://shop.example", "127.0.0.1", "shop", "export-1"};
    const auto request = detail::request(input, "publishable");
    require(request.key_kind == "publishable" && request.consumer_id == "shop" &&
            request.client_ip == input.client_ip && request.operation_id == "export-1", "lost operation context");
    AccessDecision denied{};
    denied.reason = "ip_rate_limited";
    require(!denied.allowed() && denied.category() == Category::RateLimit, "rate denial category");
    rejects<AccessDenied>([&] { detail::require_allowed(denied); }, "accepted denied operation");
    rejects<AccessDenied>([&] { detail::approval(denied); }, "accepted denied approval");
    denied.reason = "authorization_issued";
    denied.authorization_token = "ua_" + std::string(43, 'a');
    require(detail::approval(denied).token == denied.authorization_token, "lost authorization token");
    rejects<AccessDenied>([&] { detail::require_allowed(denied); }, "issuance granted access");
    require(denial_category("usage_limit_exceeded") == Category::UsageLimit &&
            denial_category("instance_limit_exceeded") == Category::Instance &&
            denial_category("license_expired") == Category::License, "wrong denial category");
    Settings settings;
    ConfigurationEntry entry;
    entry.key = "limit";
    entry.value = INT64_MAX;
    settings.raw.entries.push_back(entry);
    require(settings.get("limit")->get<std::int64_t>() == INT64_MAX, "lost setting precision");
    settings.raw.entries[0].masked = true;
    require(!settings.get("limit") && !settings.get("missing"), "exposed masked setting");
}

void test_start() {
    namespace fs = std::filesystem;
    namespace wire = ukku::runtime::detail;
    const auto root = fs::temp_directory_path() / ("ukku-start-" + wire::base64(wire::nonce(), true));
    fs::create_directory(root);
    struct Cleanup {
        fs::path path;
        ~Cleanup() { std::error_code ignored; fs::remove_all(path, ignored); }
    } cleanup{root};
    const auto credentials = root / "ukku.json";
    const auto enrollment = root / "enrollment.pem";
    wire::create_key(enrollment);
    const auto signer = load_signer(enrollment);
    const auto id = "e64e1f31-57b1-42b9-b20c-4bdedf721512";
    const wire::Json jwks{{"keys", wire::Json::array({{
        {"kid", "response"}, {"kty", "OKP"}, {"crv", "Ed25519"}, {"alg", "Ed25519"},
        {"use", "sig"}, {"x", wire::base64(wire::nonce(), true)}
    }})}};
    auto write_credentials = [&](std::string mode) {
        const wire::Json payload{{"id", id}, {"mode", mode}, {"license_lineage_id", id},
            {"deployment_authentication", {{"key_id", id}, {"thumbprint", wire::thumbprint(wire::jwk(signer))}}}};
        const wire::Json license{{"version", "ukku-signed-envelope/v1"}, {"algorithm", "Ed25519"},
            {"payload", wire::base64(wire::as_bytes(payload.dump()), true)}, {"signature", wire::base64(Bytes(64), true)}};
        const wire::Json document{{"version", "ukku-credentials/v1"}, {"license", license}, {"response_jwks", jwks},
            {"enrollment_private_key", wire::read_file(enrollment, 16384)}};
        wire::write_private(credentials, document.dump(), true);
        wire::write_private(root / "license.json", license.dump(), true);
    };
    const auto empty = [](const char*) -> const char* { return nullptr; };
    const auto raw = jwks.dump();
    const auto trust = [&](std::string_view name) { return name == "UKKU_RUNTIME_RESPONSE_JWKS" ? raw.c_str() : nullptr; };
    const auto state = root / "state";
    const auto key_file = state / "stock-1" / "instance.pem";
    StartOptions options{.credentials = credentials, .instance_id = "stock-1", .state_dir = state,
                         .validator_url = "https://api.ukku.io"};
    write_credentials("unsupported");
    rejects<std::invalid_argument>([&] { wire::prepare(options, trust); }, "unknown license mode");
    write_credentials("online");
    auto invalid = options;
    invalid.instance_id = "../escape";
    rejects<std::invalid_argument>([&] { wire::prepare(invalid, empty); }, "unsafe instance ID");
    auto outpost = options;
    outpost.validator_url = "https://outpost.example";
    rejects<AuthenticationError>([&] { wire::prepare(outpost, empty); }, "hosted keys escaped to Outpost");
    rejects<AuthenticationError>([&] { wire::prepare(options, [](std::string_view name) { return name == "UKKU_RUNTIME_RESPONSE_JWKS" ? "" : nullptr; }); },
                                 "empty explicit trust ignored");
    require(!fs::exists(state), "invalid configuration created state");

    auto initial = wire::prepare(options, empty);
    auto previous = initial.config.instance_signer.public_key;
    wire::create_key(key_file);
    require(previous == load_signer(key_file).public_key, "concurrent key creation replaced identity");
#ifndef _WIN32
    require((fs::status(key_file).permissions() & (fs::perms::group_all | fs::perms::others_all)) == fs::perms::none,
            "private key accessible to other users");
#endif
    const auto now = wire::now();
    const Lease lease{id, "stock-1", id, id, now, now + std::chrono::seconds(600)};
    const auto thumbprint = wire::thumbprint(wire::jwk(initial.config.instance_signer));
    initial.config.state->save(LeaseState{lease, thumbprint, now + std::chrono::seconds(500)});
    {
        auto client = start(options);
        require(client.status().active && client.status().instance_id == "stock-1" &&
                client.status().expires_at == lease.expires_at, "failed to recover lease");
        rejects<std::invalid_argument>([&] { (void)client.check({"", "scope"}); }, "accepted empty key");
        rejects<std::invalid_argument>([&] { (void)client.issue_authorization({"key", "scope"}); }, "missing operation ID");
        rejects<std::invalid_argument>([&] { client.redeem_authorization({"key", "scope"}, ""); }, "missing token");
        rejects<std::invalid_argument>([&] {
            client.redeem_authorization({.api_key = "key", .scope = "scope", .operation_id = "job"}, "bad");
        }, "malformed token");
        client.close(false);
        client.close();
        require(!client.status().active, "client remained active after close");
        rejects<StateError>([&] { client.raw().ensure_lease(); }, "closed client could re-enroll");
    }
    {
        options.retain_lease = true;
        auto client = start(options);
        require(client.status().active, "restart lost its lease");
    }
    write_credentials("outpost");
    rejects<std::invalid_argument>([&] { wire::prepare(options, trust); }, "offline license used hosted origin");
    write_credentials("online");
    outpost.enrollment_key = enrollment;
    outpost.license_file = root / "license.json";
    rejects<std::invalid_argument>([&] { wire::prepare(outpost, trust); }, "conflicting credentials");
    outpost.credentials.clear();
    require(wire::prepare(outpost, trust).config.instance_signer.public_key == previous, "separate files changed identity");
    fs::remove(key_file);
    rejects<StateError>([&] { wire::prepare(outpost, trust); }, "replaced missing instance key");
    require(!fs::exists(key_file), "created key despite saved lease");
}

struct VectorKeys {
    Bytes public_key;
    Bytes get(std::string_view id) const {
        require(id == "response", "wrong response key identity");
        return public_key;
    }
};

void test_conformance(const std::filesystem::path& path) {
    namespace wire = ukku::runtime::detail;
    const auto fixture = wire::decode(wire::read_file(path, 64 << 10));
    const auto& site = fixture.at("outpost");
    const auto& envelope = site.at("license");
    wire::Json claims;
    wire::parse_identity(envelope, &claims);
    auto resolve = [&](std::string url, const char* approval = nullptr) {
        return wire::outpost_origin(envelope, claims, &site, url, nullptr, approval);
    };
    require(resolve("") == "https://outpost.example", "default Outpost origin");
    require(resolve("https://backup.example:8443") == "https://backup.example:8443", "approved alternate");
    const auto approval = wire::text(site, "approval");
    require(resolve("https://new.example", approval.c_str()) == "https://new.example", "signed approval");
    rejects<AuthenticationError>([&] { resolve("https://new.example"); }, "unapproved origin");
    rejects<AuthenticationError>([&] { resolve("https://other.example", approval.c_str()); }, "misapplied approval");
    const auto& vector = fixture.at("runtime");
    require(fixture.at("version").get<std::string>() == contract::api_version, "contract version differs");
    const auto hex = vector.at("seed_hex").get<std::string>();
    Bytes seed;
    for (std::size_t offset = 0; offset < hex.size(); offset += 2)
        seed.push_back(static_cast<std::uint8_t>(std::stoi(hex.substr(offset, 2), nullptr, 16)));
    const auto signer = wire::make_signer({EVP_PKEY_new_raw_private_key_ex(nullptr, "ED25519", nullptr, seed.data(), seed.size()), EVP_PKEY_free});
    const auto signature = [&](const std::string& base) {
        return "sig1=:" + wire::base64(wire::proof(signer, wire::as_bytes(base))) + ':';
    };
    require(signature(vector.at("request_signature_base").get<std::string>()) == vector.at("request_headers").at("signature").get<std::string>(), "request signature differs");
    VectorKeys keys{wire::unbase64(vector.at("public_key").get<std::string>(), true, 32)};
    wire::Binding binding{vector.at("request_fields").get<wire::Fields>(), vector.at("nonce").get<std::string>()};
    wire::Reply reply{vector.at("response_status").get<int>(), {}, vector.at("response_body").get<std::string>()};
    for (auto item = vector.at("response_headers").begin(); item != vector.at("response_headers").end(); ++item)
        reply.headers[item.key()] = {item.value().get<std::string>()};
    const auto now = wire::system_clock::time_point(std::chrono::seconds(vector.at("clock").get<std::int64_t>()));
    wire::VerificationKeys pins(R"({"keys":[{"kid":"response","kty":"OKP","crv":"Ed25519","alg":"Ed25519","use":"sig","x":"11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo"}]})");
    try {
        (void)wire::authenticate(reply, binding, pins, now);
        throw std::runtime_error("untrusted response accepted");
    } catch (const AuthenticationError&) {}
    require(wire::authenticate(reply, binding, keys, now).retry_after == std::chrono::seconds(vector.at("retry_seconds").get<long long>()), "signed response differs");
    for (const auto& test : vector.at("retry_vectors")) {
        auto edited = reply;
        auto base = vector.at("response_signature_base").get<std::string>();
        const auto header = test.at("header").get<std::string>();
        const std::string original = "\"retry-after\": 3\n";
        base.replace(base.find(original), original.size(), "\"retry-after\": " + header + "\n");
        edited.headers["retry-after"] = {header};
        edited.headers["signature"] = {signature(base)};
        const auto result = wire::authenticate(edited, binding, keys, now).retry_after;
        if (test.at("seconds").is_null()) require(!result, "invalid retry timing accepted");
        else require(result == std::chrono::seconds(test.at("seconds").get<long long>()), "retry timing differs");
    }
    const auto rejects = [&](wire::Reply edited, wire::system_clock::time_point time) {
        try {
            (void)wire::authenticate(edited, binding, keys, time);
            throw std::runtime_error("invalid shared response accepted");
        } catch (const AuthenticationError&) {}
    };
    rejects(reply, now + std::chrono::seconds(60));
    rejects(reply, now - std::chrono::seconds(31));
    auto edited = reply;
    edited.headers["retry-after"] = {"4"};
    rejects(edited, now);
    edited = reply;
    edited.status = 200;
    rejects(edited, now);
    const auto numbers = wire::decode(fixture.at("numeric").at("json").get<std::string>());
    require(std::to_string(numbers.at("limit").get<std::int64_t>()) == fixture.at("numeric").at("integer").get<std::string>(), "shared integer precision lost");
}

void test_transport_timeout() {
    const auto* origin = std::getenv("UKKU_TEST_HTTP_ORIGIN");
    if (!origin) return;
    Config config;
    config.validator_url = origin;
    config.timeout = std::chrono::milliseconds(50);
    detail::Transport transport(config);
    try {
        (void)transport.send("GET", "/stall", {}, {}, 1024);
        throw std::runtime_error("stalled loopback request succeeded");
    } catch (const TransportError& error) {
        require(error.code == CURLE_OPERATION_TIMEDOUT, "wrong timeout transport error");
    }
}

} // namespace

int main(int argc, char** argv) {
    try {
        test_validation();
        test_signature();
        test_state();
        test_configuration();
        test_access();
        test_start();
        require(argc == 2, "conformance fixture path required");
        test_conformance(argv[1]);
        test_transport_timeout();
        const auto config = detail::decode(R"({"ceiling":9223372036854775807})");
        require(config.at("ceiling").get<std::int64_t>() == INT64_MAX, "configuration lost 64-bit precision");
    } catch (const std::exception& error) {
        std::cerr << error.what() << '\n';
        return 1;
    }
}
