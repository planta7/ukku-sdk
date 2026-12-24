cmake_minimum_required(VERSION 4.5)
project(inventory LANGUAGES CXX)
set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

find_package(ukkuRuntime CONFIG REQUIRED)
add_executable(inventory main.cpp)
target_link_libraries(inventory PRIVATE ukku::runtime)

include(CTest)
if(BUILD_TESTING)
  add_executable(inventory_tests tests.cpp)
  add_test(NAME inventory_decisions COMMAND inventory_tests)

  add_executable(export_tests exports_test.cpp)
  target_link_libraries(export_tests PRIVATE ukku::runtime)
  add_test(NAME export_authorization COMMAND export_tests)
endif()
