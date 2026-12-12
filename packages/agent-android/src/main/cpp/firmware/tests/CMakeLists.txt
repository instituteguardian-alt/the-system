add_compile_definitions(FW_TESTING=1)

add_executable(firmware_tests
  test_main.c
  test_persistence.c
  test_signing.c
  test_reattest.c
)

target_link_libraries(firmware_tests PRIVATE firmware)
add_test(NAME firmware_tests COMMAND firmware_tests)
