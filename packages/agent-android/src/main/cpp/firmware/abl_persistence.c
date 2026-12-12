#if defined(FW_TARGET_T1_QUALCOMM) || defined(FW_TARGET_T2_MEDIATEK)
#include "firmware.h"

#include <stdio.h>
#include <string.h>
#include <unistd.h>

static uint8_t g_abl_blob[8192];
static size_t  g_abl_blob_len = 0;
static int     g_abl_ready = 0;
static char    g_path[256];

static void ensure_path(void) {
    if (g_path[0]) return;
    if (access("/data/local/tmp", W_OK) == 0)
        snprintf(g_path, sizeof(g_path), "/data/local/tmp/myapp_abl.bin");
    else
        snprintf(g_path, sizeof(g_path), "/tmp/myapp_abl.bin");
}

static void load_disk(void) {
    ensure_path();
    FILE *f = fopen(g_path, "rb");
    if (!f) return;
    g_abl_blob_len = fread(g_abl_blob, 1, sizeof g_abl_blob, f);
    fclose(f);
}

static void save_disk(void) {
    ensure_path();
    FILE *f = fopen(g_path, "wb");
    if (!f) return;
    if (g_abl_blob_len) fwrite(g_abl_blob, 1, g_abl_blob_len, f);
    fclose(f);
}

void fw_abl_attach(void) { load_disk(); g_abl_ready = 1; }
void fw_abl_detach(void) { g_abl_ready = 0; }

fw_result_t fw_boot_persist_write(const uint8_t *blob, size_t len) {
    if (!blob || len == 0) return FW_ERR_INVALID_ARG;
    if (len > sizeof g_abl_blob) return FW_ERR_INVALID_ARG;
    if (!g_abl_ready) fw_abl_attach();
    memcpy(g_abl_blob, blob, len);
    g_abl_blob_len = len;
    save_disk();
    return FW_OK;
}

fw_result_t fw_boot_persist_read(uint8_t *out, size_t cap, size_t *out_len) {
    if (!out || !out_len) return FW_ERR_INVALID_ARG;
    if (!g_abl_ready) fw_abl_attach();
    if (g_abl_blob_len == 0) return FW_ERR_NOT_FOUND;
    if (g_abl_blob_len > cap) return FW_ERR_INVALID_ARG;
    memcpy(out, g_abl_blob, g_abl_blob_len);
    *out_len = g_abl_blob_len;
    return FW_OK;
}
#endif
