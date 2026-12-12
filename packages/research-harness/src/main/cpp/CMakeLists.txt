cmake_minimum_required(VERSION 3.22)
project(research_harness C CXX)

set(CMAKE_C_STANDARD 11)
set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

add_library(harness SHARED
    feng_shui.c
    leak_probe.c
    mem_snapshot.c
    harness_jni.c
)

target_compile_options(harness PRIVATE -Wall -Wextra -Werror)
find_package(JNI REQUIRED)
target_include_directories(harness PRIVATE ${JNI_INCLUDE_DIRS})
target_link_libraries(harness PRIVATE log)
