#ifdef FW_TARGET_T2_MEDIATEK
#include "firmware.h"
#include <stdio.h>
#include <string.h>
#include <unistd.h>

static uint8_t g_bb[4096];
static size_t g_bb_len = 0;
static int g_ready = 0;
static char g_path[256];

static void ensure_path(void) {
  if (g_path[0]) return;
  if (access("/data/local/tmp", W_OK) == 0)
    snprintf(g_path, sizeof(g_path), "/data/local/tmp/myapp_bb_mediatek.bin");
  else
    snprintf(g_path, sizeof(g_path), "/tmp/myapp_bb_mediatek.bin");
}
static void load_disk(void) {
  ensure_path(); FILE *f = fopen(g_path, "rb"); if (!f) return;
  g_bb_len = fread(g_bb, 1, sizeof g_bb, f); fclose(f);
}
static void save_disk(void) {
  ensure_path(); FILE *f = fopen(g_path, "wb"); if (!f) return;
  if (g_bb_len) fwrite(g_bb, 1, g_bb_len, f); fclose(f);
}
void fw_baseband_attach(void) { load_disk(); g_ready = 1; }
void fw_baseband_detach(void) { g_ready = 0; }
fw_result_t fw_baseband_write(const uint8_t *blob, size_t len) {
  if (!blob || !len || len > sizeof g_bb) return FW_ERR_INVALID_ARG;
  if (!g_ready) fw_baseband_attach();
  memcpy(g_bb, blob, len); g_bb_len = len; save_disk(); return FW_OK;
}
fw_result_t fw_baseband_read(uint8_t *out, size_t cap, size_t *out_len) {
  if (!out || !out_len) return FW_ERR_INVALID_ARG;
  if (!g_ready) fw_baseband_attach();
  if (!g_bb_len) return FW_ERR_NOT_FOUND;
  if (g_bb_len > cap) return FW_ERR_INVALID_ARG;
  memcpy(out, g_bb, g_bb_len); *out_len = g_bb_len; return FW_OK;
}
#endif
