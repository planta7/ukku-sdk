#include <ukku/runtime.hpp>

#include <filesystem>
#include <fstream>
#include <iostream>

using namespace ukku::runtime;

int authorize(RuntimeClient& client, const std::string& api_key,
              const std::string& required_scope) {
    try {
        const auto decision = client.validate({api_key, required_scope, {}, {}});
        if (!decision.valid) {
            return decision.reason == "rate_limited" ? 429 : 403;
        }
        // Execute the protected operation only after a verified acceptance.
        std::cout << "Access granted\n";
        return 200;
    } catch (const std::exception&) {
        return 503;
    }
}

int main(int argc, char** argv) {
    if (argc != 5) {
        std::cerr << "Usage: ukku_runtime_example VALIDATOR_URL BUNDLE_DIR CA_FILE REQUIRED_SCOPE\n";
        return 1;
    }
    try {
        const std::filesystem::path bundle = argv[2];
        const auto replica = bundle / "replica-a";
        Config config;
        config.validator_url = argv[1];
        config.tls.ca_file = argv[3];
        config.license_file = bundle / "license.json";
        config.enrollment_signer = load_signer(bundle / "enrollment.pem");
        config.instance_signer = load_signer(replica / "instance.pem");
        config.instance_id = "replica-a";
        config.state = std::make_shared<FileStateStore>(replica / "lease.json");
        std::string api_key;
        std::ifstream credential(bundle / "consumer.key");
        if (!std::getline(credential, api_key) || api_key.empty()) {
            std::cerr << "Consumer credential is unavailable\n";
            return 1;
        }
        RuntimeClient client(std::move(config));
        client.ensure_lease();
        const auto status = authorize(client, api_key, argv[4]);
        client.release();
        std::cout << "Authorization status: " << status << '\n';
        return status == 200 ? 0 : 1;
    } catch (const std::exception&) {
        std::cerr << "Authorization is unavailable\n";
        return 1;
    }
}
