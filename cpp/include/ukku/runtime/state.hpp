#pragma once

#include <cerrno>

#include <ukku/runtime/detail/wire.hpp>

#ifdef _WIN32
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <winsock2.h>
#include <windows.h>
#else
#include <fcntl.h>
#include <unistd.h>
#endif

namespace ukku::runtime {

namespace detail {

// Write and sync the private file before publishing its name. Instance keys must never be replaced.
inline void write_private(const std::filesystem::path& path, std::string_view data, bool replace) {
    const auto temp = path.parent_path() / (".ukku-state-" + base64(nonce(), true));
#ifdef _WIN32
    auto file = CreateFileW(temp.c_str(), GENERIC_WRITE, 0, nullptr, CREATE_NEW, FILE_ATTRIBUTE_NORMAL, nullptr);
    if (file == INVALID_HANDLE_VALUE) throw StateError("unable to create ukku runtime state file");
    DWORD written{};
    const bool durable = WriteFile(file, data.data(), static_cast<DWORD>(data.size()), &written, nullptr) &&
                         written == data.size() && FlushFileBuffers(file);
    const bool closed = CloseHandle(file);
    const DWORD flags = MOVEFILE_WRITE_THROUGH | (replace ? MOVEFILE_REPLACE_EXISTING : 0);
    if (!durable || !closed || !MoveFileExW(temp.c_str(), path.c_str(), flags)) {
        const auto code = GetLastError();
        DeleteFileW(temp.c_str());
        if (!replace && durable && closed && (code == ERROR_ALREADY_EXISTS || code == ERROR_FILE_EXISTS)) return;
        throw StateError("unable to persist ukku runtime state file");
    }
#else
    int fd = ::open(temp.c_str(), O_WRONLY | O_CREAT | O_EXCL | O_CLOEXEC, 0600);
    if (fd < 0) throw StateError("unable to create ukku runtime state file");
    try {
        while (!data.empty()) {
            const auto written = ::write(fd, data.data(), data.size());
            if (written < 0 && errno == EINTR) continue;
            if (written <= 0) throw StateError("unable to write ukku runtime state file");
            data.remove_prefix(static_cast<std::size_t>(written));
        }
        if (::fsync(fd) != 0) throw StateError("unable to sync ukku runtime state file");
        if (::close(std::exchange(fd, -1)) != 0) throw StateError("unable to close ukku runtime state file");
        if (replace) {
            std::filesystem::rename(temp, path);
        } else {
            if (::link(temp.c_str(), path.c_str()) != 0 && errno != EEXIST)
                throw StateError("unable to publish ukku runtime key");
            std::filesystem::remove(temp);
        }
        fd = ::open(path.parent_path().c_str(), O_RDONLY | O_DIRECTORY | O_CLOEXEC);
        if (fd < 0 || ::fsync(fd) != 0) throw StateError("unable to sync ukku runtime state directory");
        if (::close(std::exchange(fd, -1)) != 0) throw StateError("unable to close ukku runtime state directory");
    } catch (...) {
        if (fd >= 0) ::close(fd);
        std::error_code ignored;
        std::filesystem::remove(temp, ignored);
        throw;
    }
#endif
}

} // namespace detail

class FileStateStore final : public StateStore {
public:
    explicit FileStateStore(std::filesystem::path path)
        : path_(std::filesystem::absolute(path)) {}

    std::optional<LeaseState> load() override {
        if (!std::filesystem::exists(path_)) return std::nullopt;
        const auto value = detail::decode(detail::read_file(path_, 16 << 10));
        const auto& version = detail::field(value, "version");
        if (!version.is_number_integer() || version != 1) throw StateError("unsupported ukku runtime state format");
        const auto& state = detail::field(value, "state");
        if (state.is_null()) return std::nullopt;
        return LeaseState{detail::lease_from(detail::field(state, "lease")),
                          detail::text(state, "instance_thumbprint"),
                          detail::timestamp(detail::text(state, "renew_at"))};
    }

    void save(const std::optional<LeaseState>& value) override {
        detail::Json state = nullptr;
        if (value) {
            state = {{"lease", detail::lease_json(value->lease)}, {"instance_thumbprint", value->instance_thumbprint},
                     {"renew_at", detail::format_time(value->renew_at)}};
        }
        const auto data = detail::Json{{"version", 1}, {"state", std::move(state)}}.dump();
        detail::write_private(path_, data, true);
    }

private:
    std::filesystem::path path_;
};

} // namespace ukku::runtime
