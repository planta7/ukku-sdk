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
