from pathlib import Path

from conan import ConanFile
from conan.tools.build import check_min_cppstd
from conan.tools.files import copy


class UkkuRuntime(ConanFile):
    name = "ukku-runtime"
    version = "0.1.0"
    license = "MIT"
    package_type = "header-library"
    settings = "os", "arch", "compiler", "build_type"
    exports_sources = "include/*", "LICENSE", "README.md", "examples/*"
    no_copy_source = True

    def requirements(self):
        for reference in ("libcurl/8.24.0", "openssl/4.1.1", "nlohmann_json/3.12.0"):
            self.requires(reference, transitive_headers=True, transitive_libs=True)

    def validate(self):
        check_min_cppstd(self, 20)

    def package_id(self):
        self.info.clear()

    def package(self):
        source = Path(self.source_folder)
        package = Path(self.package_folder)
        copy(self, "*.hpp", src=str(source / "include"), dst=str(package / "include"))
        copy(self, "LICENSE", src=str(source), dst=str(package / "licenses"))
        copy(self, "README.md", src=str(source), dst=str(package))
        copy(self, "*.cpp", src=str(source / "examples"), dst=str(package / "examples"))

    def package_info(self):
        self.cpp_info.set_property("cmake_file_name", "ukkuRuntime")
        self.cpp_info.set_property("cmake_target_name", "ukku::runtime")
        self.cpp_info.bindirs = []
        self.cpp_info.libdirs = []
        if self.settings.os == "Windows":
            self.cpp_info.system_libs = ["ws2_32"]
        elif self.settings.os in ("Linux", "FreeBSD"):
            self.cpp_info.system_libs = ["pthread"]
