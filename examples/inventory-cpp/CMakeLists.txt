cmake_minimum_required(VERSION 3.20)
project(inventory LANGUAGES CXX)

find_package(ukkuRuntime CONFIG REQUIRED)

add_executable(inventory main.cpp)
target_compile_features(inventory PRIVATE cxx_std_20)
target_link_libraries(inventory PRIVATE ukku::runtime)

include(CTest)
if(BUILD_TESTING)
    find_package(Threads REQUIRED)
    add_executable(inventory_tests tests.cpp exports_test.cpp)
    target_compile_features(inventory_tests PRIVATE cxx_std_20)
    target_link_libraries(inventory_tests PRIVATE ukku::runtime Threads::Threads)
    add_test(NAME inventory_checks COMMAND inventory_tests)
endif()
