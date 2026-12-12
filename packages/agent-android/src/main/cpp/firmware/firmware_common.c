#include "firmware.h"

#include <stdio.h>
#include <string.h>
#include <time.h>

const char *fw_result_str(fw_result_t r) {
    switch (r) {
        case FW_OK: return "ok";
        case FW_ERR_INVALID_ARG: return "invalid_arg";
        case FW_ERR_NOT_FOUND: return "not_found";
        case FW_ERR_PERMISSION: return "permission";
        case FW_ERR_IO: return "io";
        case FW_ERR_VERIFY: return "verify";
        case FW_ERR_UNSUPPORTED: return "unsupported";
        default: return "unknown";
    }
}

const char *fw_target_str(fw_target_t t) {
    switch (t) {
        case FW_TARGET_T1_QUALCOMM: return "T1_QUALCOMM";
        case FW_TARGET_T2_MEDIATEK: return "T2_MEDIATEK";
        case FW_TARGET_T3_EXYNOS: return "T3_EXYNOS";
        default: return "UNKNOWN";
    }
}

/* Shared helper used by every target's persist-read: bounded copy. */
fw_result_t fw_copy_out(const uint8_t *src, size_t src_len,
                        uint8_t *dst, size_t cap, size_t *out_len) {
    if (!src || !dst || !out_len) return FW_ERR_INVALID_ARG;
    if (src_len > cap) return FW_ERR_INVALID_ARG;
    memcpy(dst, src, src_len);
    *out_len = src_len;
    return FW_OK;
}
