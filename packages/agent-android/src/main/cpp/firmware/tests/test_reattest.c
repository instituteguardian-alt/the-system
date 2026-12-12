#include "firmware.h"

#include <string.h>

void fw_test_assert(int, const char *);
void fw_test_assert_result(fw_result_t, fw_result_t, const char *);

void test_reattest(void) {
    fw_attestation_t att;
    fw_test_assert_result(fw_reattest_collect(&att), FW_OK, "collect");
    fw_test_assert(att.attested_at_unix > 0, "attested_at set");
    fw_test_assert(att.se_version && strcmp(att.se_version, "titan-m2") == 0, "se version");

    char out[256];
    size_t out_len = 0;
    fw_test_assert_result(fw_reattest_serialize(&att, out, sizeof out, &out_len), FW_OK, "serialize");
    fw_test_assert(out_len > 0, "serialize len");
    fw_test_assert(strstr(out, "\"target\":\"T") != NULL, "target in json");
    fw_test_assert(strstr(out, "\"se\":\"titan-m2\"") != NULL, "se in json");

    /* Too small buffer. */
    char tiny[4];
    fw_test_assert_result(fw_reattest_serialize(&att, tiny, sizeof tiny, &out_len), FW_ERR_INVALID_ARG, "serialize tiny");

    /* Null. */
    fw_test_assert_result(fw_reattest_collect(NULL), FW_ERR_INVALID_ARG, "collect null");
}
