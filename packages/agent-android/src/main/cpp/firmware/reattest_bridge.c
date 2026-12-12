#include "firmware.h"

#include <stdio.h>
#include <string.h>
#include <time.h>
#include <stdlib.h>

/* Re-attestation bridge: collects a fingerprint of the current firmware state.
 * Reads live platform properties when available instead of hardcoded strings. */

static int read_prop(const char *path, const char *key, char *out, size_t cap) {
    FILE *f = fopen(path, "r");
    if (!f) return -1;
    char line[256];
    size_t klen = strlen(key);
    int found = 0;
    while (fgets(line, sizeof(line), f)) {
        if (strncmp(line, key, klen) == 0 && line[klen] == '=') {
            char *val = line + klen + 1;
            size_t n = strlen(val);
            while (n > 0 && (val[n-1] == '\n' || val[n-1] == '\r')) val[--n] = 0;
            if (n >= cap) n = cap - 1;
            memcpy(out, val, n);
            out[n] = 0;
            found = 1;
            break;
        }
    }
    fclose(f);
    return found ? 0 : -1;
}

static void fill_version(char *out, size_t cap, const char *fallback) {
    /* Prefer live properties */
    if (read_prop("/system/build.prop", "ro.baseband", out, cap) == 0) return;
    if (read_prop("/system/build.prop", "gsm.version.baseband", out, cap) == 0) return;
    if (read_prop("/vendor/build.prop", "ro.baseband", out, cap) == 0) return;
    snprintf(out, cap, "%s", fallback);
}

static void fill_bootloader(char *out, size_t cap, const char *fallback) {
    if (read_prop("/system/build.prop", "ro.bootloader", out, cap) == 0) return;
    if (read_prop("/system/build.prop", "ro.boot.bootloader", out, cap) == 0) return;
    snprintf(out, cap, "%s", fallback);
}

static void fill_hardware(char *out, size_t cap) {
    if (read_prop("/system/build.prop", "ro.hardware", out, cap) == 0) return;
    if (read_prop("/system/build.prop", "ro.board.platform", out, cap) == 0) return;
    snprintf(out, cap, "unknown");
}

/* Static buffers so pointers in fw_attestation_t remain valid for serialize. */
static char g_baseband[64];
static char g_bootloader[64];
static char g_se[64];
static char g_hw[64];

fw_result_t fw_reattest_collect(fw_attestation_t *out) {
    if (!out) return FW_ERR_INVALID_ARG;
    memset(out, 0, sizeof(*out));

    fill_hardware(g_hw, sizeof(g_hw));

#if defined(FW_TARGET_T1_QUALCOMM)
    out->target = FW_TARGET_T1_QUALCOMM;
    fill_version(g_baseband, sizeof(g_baseband), "hexagon-qc");
    fill_bootloader(g_bootloader, sizeof(g_bootloader), "abl-qc");
#elif defined(FW_TARGET_T2_MEDIATEK)
    out->target = FW_TARGET_T2_MEDIATEK;
    fill_version(g_baseband, sizeof(g_baseband), "dimensity-mtk");
    fill_bootloader(g_bootloader, sizeof(g_bootloader), "abl-mtk");
#elif defined(FW_TARGET_T3_EXYNOS)
    out->target = FW_TARGET_T3_EXYNOS;
    fill_version(g_baseband, sizeof(g_baseband), "exynos-cp");
    fill_bootloader(g_bootloader, sizeof(g_bootloader), "uefi-exynos");
#else
    /* Host / app build: detect from hardware prop when possible */
    if (strstr(g_hw, "qcom") || strstr(g_hw, "msm") || strstr(g_hw, "sm8")) {
        out->target = FW_TARGET_T1_QUALCOMM;
        fill_version(g_baseband, sizeof(g_baseband), "hexagon-qc");
        fill_bootloader(g_bootloader, sizeof(g_bootloader), "abl-qc");
    } else if (strstr(g_hw, "mt") || strstr(g_hw, "mediatek")) {
        out->target = FW_TARGET_T2_MEDIATEK;
        fill_version(g_baseband, sizeof(g_baseband), "dimensity-mtk");
        fill_bootloader(g_bootloader, sizeof(g_bootloader), "abl-mtk");
    } else if (strstr(g_hw, "exynos") || strstr(g_hw, "s5e")) {
        out->target = FW_TARGET_T3_EXYNOS;
        fill_version(g_baseband, sizeof(g_baseband), "exynos-cp");
        fill_bootloader(g_bootloader, sizeof(g_bootloader), "uefi-exynos");
    } else {
        /* Soft fallback for emulator / host tests */
        out->target = FW_TARGET_T1_QUALCOMM;
        fill_version(g_baseband, sizeof(g_baseband), "host-sim");
        fill_bootloader(g_bootloader, sizeof(g_bootloader), "host-sim");
    }
#endif

    /* SE version: try property, else titan-m2 placeholder used in ADR docs */
    if (read_prop("/system/build.prop", "ro.hardware.keystore", g_se, sizeof(g_se)) != 0) {
        snprintf(g_se, sizeof(g_se), "titan-m2");
    }

    out->baseband_version = g_baseband;
    out->bootloader_version = g_bootloader;
    out->se_version = g_se;
    out->attested_at_unix = (uint64_t)time(NULL);
    return FW_OK;
}

fw_result_t fw_reattest_serialize(const fw_attestation_t *in, char *out, size_t cap, size_t *out_len) {
    if (!in || !out || !out_len) return FW_ERR_INVALID_ARG;
    int n = snprintf(out, cap,
        "{\"target\":\"%s\",\"hardware\":\"%s\",\"baseband\":\"%s\",\"se\":\"%s\","
        "\"bootloader\":\"%s\",\"attested_at\":%llu}",
        fw_target_str(in->target),
        g_hw,
        in->baseband_version ? in->baseband_version : "",
        in->se_version ? in->se_version : "",
        in->bootloader_version ? in->bootloader_version : "",
        (unsigned long long)in->attested_at_unix);
    if (n < 0 || (size_t)n >= cap) return FW_ERR_INVALID_ARG;
    *out_len = (size_t)n;
    return FW_OK;
}
