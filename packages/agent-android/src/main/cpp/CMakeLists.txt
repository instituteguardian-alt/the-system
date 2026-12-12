cmake_minimum_required(VERSION 3.22)
project(myapp_agent_native C CXX)

set(CMAKE_C_STANDARD 11)
set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# Android NDK provides jni.h; do not use find_package(JNI).
if(ANDROID)
  # jni.h is on the default sysroot include path
else()
  find_package(JNI)
  if(JNI_FOUND)
    include_directories(${JNI_INCLUDE_DIRS})
  endif()
endif()

# Header from the agent-delivery crate (exploit ABI)
set(AGENT_DELIVERY_INCLUDE "${CMAKE_CURRENT_SOURCE_DIR}/../../../../agent-delivery/include")
if(NOT EXISTS "${AGENT_DELIVERY_INCLUDE}/myapp_exploit.h")
  # Fallback: path relative to monorepo packages/
  set(AGENT_DELIVERY_INCLUDE "${CMAKE_CURRENT_SOURCE_DIR}/../../../agent-delivery/include")
endif()

add_subdirectory(firmware)

add_library(native_buffer SHARED native_buffer.cpp)
target_compile_options(native_buffer PRIVATE -Wall -Wextra)
target_link_libraries(native_buffer PRIVATE log)

# agent_delivery: JNI surface used by Kotlin delivery package.
# Style A: runtime dlopen of registry-supplied exploit .so (see delivery_jni.c).
# The Rust cdylib is NOT linked into this process; cargo-ndk packages it under
# jniLibs so it can be shipped / extracted and referenced by so_path.
add_library(agent_delivery SHARED
  env_detect_jni.c
  delivery_jni.c
  deadman_jni.c
  firmware/reattest_jni.c
)
target_include_directories(agent_delivery PRIVATE
  firmware
  ${AGENT_DELIVERY_INCLUDE}
)
target_compile_options(agent_delivery PRIVATE -Wall -Wextra)
target_link_libraries(agent_delivery PRIVATE log firmware dl)
