#ifndef MYAPP_FIRMWARE_H
#define MYAPP_FIRMWARE_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef enum {
    FW_OK = 0,
    FW_ERR_INVALID_ARG = 1,
    FW_ERR_NOT_FOUND = 2,
    FW_ERR_PERMISSION = 3,
    FW_ERR_IO = 4,
    FW_ERR_VERIFY = 5,
    FW_ERR_UNSUPPORTED = 6,
} fw_result_t;

typedef enum {
    FW_TARGET_UNKNOWN = 0,
    FW_TARGET_T1_QUALCOMM = 1,
    FW_TARGET_T2_MEDIATEK = 2,
    FW_TARGET_T3_EXYNOS = 3,
} fw_target_t;

const char *fw_result_str(fw_result_t r);
const char *fw_target_str(fw_target_t t);

typedef struct {
    const char *key_id;      /* opaque identifier, NUL-terminated */
    const uint8_t *payload;  /* data to sign/verify */
    size_t payload_len;
    const uint8_t *sig;      /* signature bytes (in/out depending on op) */
    size_t sig_len;
} fw_sig_request_t;

typedef struct {
    fw_target_t target;
    const char *baseband_version;
    const char *se_version;
    const char *bootloader_version;
    uint64_t attested_at_unix;
} fw_attestation_t;

/* --- bootloader persistence --- */
fw_result_t fw_boot_persist_write(const uint8_t *blob, size_t len);
fw_result_t fw_boot_persist_read(uint8_t *out, size_t cap, size_t *out_len);

/* --- baseband persistence --- */
fw_result_t fw_baseband_persist_write(const uint8_t *blob, size_t len);
fw_result_t fw_baseband_persist_read(uint8_t *out, size_t cap, size_t *out_len);

/* --- secure element --- */
fw_result_t fw_se_store_slot(uint32_t slot, const uint8_t *blob, size_t len);
fw_result_t fw_se_load_slot(uint32_t slot, uint8_t *out, size_t cap, size_t *out_len);

/* --- signing --- */
fw_result_t fw_sign(const fw_sig_request_t *req);
fw_result_t fw_verify(const fw_sig_request_t *req);

/* --- re-attestation --- */
fw_result_t fw_reattest_collect(fw_attestation_t *out);
fw_result_t fw_reattest_serialize(const fw_attestation_t *in, char *out, size_t cap, size_t *out_len);

#ifdef __cplusplus
}
#endif

#endif
