#include "firmware.h"

#include <string.h>

void fw_test_assert(int, const char *);
void fw_test_assert_result(fw_result_t, fw_result_t, const char *);

void test_signing(void) {
    const uint8_t payload[5] = {'h','e','l','l','o'};
    uint8_t sig[32];
    fw_sig_request_t req = {
        .key_id = "fw-key-1",
        .payload = payload,
        .payload_len = sizeof payload,
        .sig = sig,
        .sig_len = sizeof sig,
    };

    fw_test_assert_result(fw_sign(&req), FW_OK, "sign");
    fw_test_assert_result(fw_verify(&req), FW_OK, "verify");

    /* Tamper with payload. */
    uint8_t bad[5];
    memcpy(bad, payload, 5);
    bad[0] ^= 0xff;
    fw_sig_request_t req_bad = req;
    req_bad.payload = bad;
    fw_test_assert_result(fw_verify(&req_bad), FW_ERR_VERIFY, "verify tampered");

    /* Tamper with signature. */
    uint8_t sig_bad[32];
    memcpy(sig_bad, sig, 32);
    sig_bad[0] ^= 0xff;
    fw_sig_request_t req_sig = req;
    req_sig.sig = sig_bad;
    fw_test_assert_result(fw_verify(&req_sig), FW_ERR_VERIFY, "verify bad sig");

    /* Wrong sig length. */
    fw_sig_request_t req_len = req;
    req_len.sig_len = 5;
    fw_test_assert_result(fw_verify(&req_len), FW_ERR_VERIFY, "verify bad len");

    /* Null inputs. */
    fw_test_assert_result(fw_sign(NULL), FW_ERR_INVALID_ARG, "sign null");
}
