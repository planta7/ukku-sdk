from conan import ConanFile
from conan.tools.cmake import CMake, CMakeDeps, CMakeToolchain, cmake_layout
from conan.tools.files import get


class CurlHTTP(ConanFile):
    name = "libcurl"
    version = "8.24.0"
    license = "curl"
    package_type = "library"
    settings = "os", "arch", "compiler", "build_type"
    options = {"shared": [True, False], "fPIC": [True, False]}
    default_options = {"shared": False, "fPIC": True}

    def config_options(self):
        if self.settings.os == "Windows":
            self.options.rm_safe("fPIC")

    def configure(self):
        if self.options.shared:
            self.options.rm_safe("fPIC")

    def requirements(self):
        self.requires("openssl/4.1.1", transitive_libs=True)

    def source(self):
        get(
            self,
            f"https://curl.se/download/curl-{self.version}.tar.xz",
            sha256="fc2186817a3966cc99567da5d7284bcd5ed0538d654a634f666ebeeeebe4b174",
            strip_root=True,
        )

    def layout(self):
        cmake_layout(self)

    def generate(self):
        CMakeDeps(self).generate()
        toolchain = CMakeToolchain(self)
        toolchain.variables.update({
            "BUILD_SHARED_LIBS": bool(self.options.shared),
            "BUILD_STATIC_LIBS": not self.options.shared,
            "BUILD_CURL_EXE": False,
            "BUILD_TESTING": False,
            "BUILD_LIBCURL_DOCS": False,
            "BUILD_MISC_DOCS": False,
            "CURL_USE_OPENSSL": True,
            "HTTP_ONLY": True,
            "CURL_DISABLE_LDAP": True,
            "CURL_USE_LIBPSL": False,
            "USE_LIBIDN2": False,
            "USE_NGHTTP2": False,
            "CURL_ZLIB": False,
            "CURL_BROTLI": False,
            "CURL_ZSTD": False,
        })
        toolchain.generate()

    def build(self):
        cmake = CMake(self)
        cmake.configure()
        cmake.build()

    def package(self):
        CMake(self).install()

    def package_info(self):
        self.cpp_info.set_property("cmake_file_name", "CURL")
        self.cpp_info.set_property("cmake_target_name", "CURL::libcurl")
        self.cpp_info.libs = ["libcurl" if self.settings.os == "Windows" else "curl"]
        if not self.options.shared:
            self.cpp_info.defines = ["CURL_STATICLIB"]
        if self.settings.os == "Windows":
            self.cpp_info.system_libs = ["ws2_32", "crypt32", "advapi32", "iphlpapi", "bcrypt", "normaliz"]
        elif self.settings.os == "Macos":
            self.cpp_info.frameworks = ["CoreFoundation", "SystemConfiguration"]
        elif self.settings.os in ("Linux", "FreeBSD"):
            self.cpp_info.system_libs = ["pthread"]
