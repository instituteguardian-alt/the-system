cmake_minimum_required(VERSION 3.22)
project(myapp_firmware C)

set(CMAKE_C_STANDARD 11)
set(CMAKE_C_STANDARD_REQUIRED ON)
set(CMAKE_C_EXTENSIONS OFF)

# FW_ANDROID_APP_BUILD: used when compiling inside the Android app module.
# Product/firmware images must pass exactly one of FW_TARGET_T1_QUALCOMM,
# FW_TARGET_T2_MEDIATEK, FW_TARGET_T3_EXYNOS.
option(FW_ANDROID_APP_BUILD "Build stub firmware for the Android application module" OFF)

set(FW_TARGETS "")
if(FW_TARGET_T1_QUALCOMM)
  list(APPEND FW_TARGETS T1_QUALCOMM)
endif()
if(FW_TARGET_T2_MEDIATEK)
  list(APPEND FW_TARGETS T2_MEDIATEK)
endif()
if(FW_TARGET_T3_EXYNOS)
  list(APPEND FW_TARGETS T3_EXYNOS)
endif()

list(LENGTH FW_TARGETS _n)

if(FW_ANDROID_APP_BUILD)
  # App APK only needs linkable symbols; default to Qualcomm sources as a compile stand-in.
  if(_n EQUAL 0)
    set(FW_TARGET "T1_QUALCOMM")
  elseif(_n EQUAL 1)
    set(FW_TARGET ${FW_TARGETS})
  else()
    message(FATAL_ERROR "At most one FW_TARGET_* may be set")
  endif()
else()
  if(NOT _n EQUAL 1)
    message(FATAL_ERROR "Select exactly one of FW_TARGET_T1_QUALCOMM, FW_TARGET_T2_MEDIATEK, FW_TARGET_T3_EXYNOS")
  endif()
  set(FW_TARGET ${FW_TARGETS})
endif()

add_compile_options(-Wall -Wextra)

set(FW_COMMON_SOURCES
  firmware_common.c
  secure_enclave_persistence.c
  reattest_bridge.c
)

if(FW_TARGET STREQUAL "T1_QUALCOMM")
  set(FW_TARGET_SOURCES
    baseband_persistence_qualcomm.c
    abl_persistence.c
    firmware_signing_qualcomm.c
  )
elseif(FW_TARGET STREQUAL "T2_MEDIATEK")
  set(FW_TARGET_SOURCES
    baseband_persistence_mediatek.c
    abl_persistence.c
    firmware_signing_mediatek.c
  )
elseif(FW_TARGET STREQUAL "T3_EXYNOS")
  set(FW_TARGET_SOURCES
    baseband_persistence_exynos.c
    uefi_persistence.c
    firmware_signing_exynos.c
  )
else()
  message(FATAL_ERROR "Unknown FW_TARGET=${FW_TARGET}")
endif()

add_library(firmware STATIC
  ${FW_COMMON_SOURCES}
  ${FW_TARGET_SOURCES}
)
target_include_directories(firmware PUBLIC ${CMAKE_CURRENT_SOURCE_DIR})
target_compile_definitions(firmware PRIVATE "FW_TARGET_${FW_TARGET}=1")

# Host unit tests are optional and not built under the Android NDK app path.
if(NOT ANDROID AND NOT FW_ANDROID_APP_BUILD AND EXISTS "${CMAKE_CURRENT_SOURCE_DIR}/tests/CMakeLists.txt")
  enable_testing()
  add_subdirectory(tests)
endif()
