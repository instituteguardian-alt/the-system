#include "firmware.h"

#include <string.h>

void fw_test_assert(int, const char *);
void fw_test_assert_result(fw_result_t, fw_result_t, const char *);

void test_persistence(void) {
    uint8_t buf[16];
    size_t out_len = 0;

    /* Bootloader persistence. */
    const uint8_t boot_payload[4] = {1, 2, 3, 4};
    fw_test_assert_result(fw_boot_persist_write(boot_payload, 4), FW_OK, "boot write");
    fw_test_assert_result(fw_boot_persist_read(buf, sizeof buf, &out_len), FW_OK, "boot read");
    fw_test_assert(out_len == 4, "boot len");
    fw_test_assert(memcmp(buf, boot_payload, 4) == 0, "boot data");

    /* Baseband persistence. */
    const uint8_t bb_payload[6] = {9, 8, 7, 6, 5, 4};
    fw_test_assert_result(fw_baseband_persist_write(bb_payload, 6), FW_OK, "bb write");
    fw_test_assert_result(fw_baseband_persist_read(buf, sizeof buf, &out_len), FW_OK, "bb read");
    fw_test_assert(out_len == 6, "bb len");
    fw_test_assert(memcmp(buf, bb_payload, 6) == 0, "bb data");

    /* Secure element slot. */
    const uint8_t se_payload[3] = {0xAA, 0xBB, 0xCC};
    fw_test_assert_result(fw_se_store_slot(0, se_payload, 3), FW_OK, "se store");
    fw_test_assert_result(fw_se_load_slot(0, buf, sizeof buf, &out_len), FW_OK, "se load");
    fw_test_assert(out_len == 3, "se len");
    fw_test_assert(memcmp(buf, se_payload, 3) == 0, "se data");

    /* Bounds. */
    fw_test_assert_result(fw_se_store_slot(9999, se_payload, 3), FW_ERR_INVALID_ARG, "se slot oob");
    fw_test_assert_result(fw_boot_persist_write(NULL, 4), FW_ERR_INVALID_ARG, "boot null");
    fw_test_assert_result(fw_boot_persist_write(boot_payload, 0), FW_ERR_INVALID_ARG, "boot zero");
}
