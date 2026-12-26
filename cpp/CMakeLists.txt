cmake_minimum_required(VERSION 4.5)
project(ukku_runtime VERSION 0.2.0 LANGUAGES CXX)

find_package(CURL 8.24.0 REQUIRED CONFIG)
find_package(OpenSSL 4.1.1 REQUIRED)
find_package(nlohmann_json 3.12.0 REQUIRED CONFIG)
find_package(Threads REQUIRED)

include(GNUInstallDirs)
include(CMakePackageConfigHelpers)

add_library(ukku_runtime INTERFACE)
add_library(ukku::runtime ALIAS ukku_runtime)
set_target_properties(ukku_runtime PROPERTIES EXPORT_NAME runtime)
target_compile_features(ukku_runtime INTERFACE cxx_std_20)
target_include_directories(ukku_runtime INTERFACE
    $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>
    $<INSTALL_INTERFACE:${CMAKE_INSTALL_INCLUDEDIR}>)
target_link_libraries(ukku_runtime INTERFACE
    CURL::libcurl OpenSSL::Crypto nlohmann_json::nlohmann_json Threads::Threads)
if(WIN32)
    target_link_libraries(ukku_runtime INTERFACE ws2_32)
endif()

install(FILES LICENSE DESTINATION ${CMAKE_INSTALL_DATADIR}/licenses/ukku_runtime)
install(DIRECTORY include/ DESTINATION ${CMAKE_INSTALL_INCLUDEDIR})
install(TARGETS ukku_runtime EXPORT ukkuRuntimeTargets)
install(EXPORT ukkuRuntimeTargets NAMESPACE ukku:: DESTINATION ${CMAKE_INSTALL_LIBDIR}/cmake/ukkuRuntime)
configure_package_config_file(cmake/ukkuRuntimeConfig.cmake.in
    ${CMAKE_CURRENT_BINARY_DIR}/ukkuRuntimeConfig.cmake
    INSTALL_DESTINATION ${CMAKE_INSTALL_LIBDIR}/cmake/ukkuRuntime)
write_basic_package_version_file(${CMAKE_CURRENT_BINARY_DIR}/ukkuRuntimeConfigVersion.cmake
    COMPATIBILITY SameMajorVersion ARCH_INDEPENDENT)
install(FILES ${CMAKE_CURRENT_BINARY_DIR}/ukkuRuntimeConfig.cmake
    ${CMAKE_CURRENT_BINARY_DIR}/ukkuRuntimeConfigVersion.cmake
    DESTINATION ${CMAKE_INSTALL_LIBDIR}/cmake/ukkuRuntime)

option(UKKU_BUILD_TESTS "Build the ukku runtime SDK tests" OFF)
if(UKKU_BUILD_TESTS)
    enable_testing()
    add_executable(ukku_runtime_example examples/authorize.cpp)
    target_link_libraries(ukku_runtime_example PRIVATE ukku::runtime)
    add_executable(ukku_runtime_test tests/runtime_test.cpp)
    target_link_libraries(ukku_runtime_test PRIVATE ukku::runtime)
    set(_ukku_fixture "${CMAKE_CURRENT_SOURCE_DIR}/../../internal/testvectors/conformance.json")
    if(EXISTS "${CMAKE_CURRENT_SOURCE_DIR}/tests/conformance.json")
        set(_ukku_fixture "${CMAKE_CURRENT_SOURCE_DIR}/tests/conformance.json")
    endif()
    set(UKKU_CONFORMANCE_FIXTURE "${_ukku_fixture}" CACHE FILEPATH "Shared SDK conformance vectors")
    add_test(NAME ukku_runtime_test COMMAND ukku_runtime_test "${UKKU_CONFORMANCE_FIXTURE}")
endif()
