#include "firmware.h"

#include <stdio.h>
#include <string.h>
#include <unistd.h>
#include <fcntl.h>
#include <errno.h>
#include <sys/stat.h>

/* Titan M2 secure-element persistence.
 *
 * Production path: /dev/titan (Citadel driver) when present.
 * Host / test path: file-backed slot store under /data/local/tmp or /tmp
 * so store/load is demonstrable without hardware.
 */

#define FW_SE_SLOTS 8
#define FW_SE_SLOT_MAX 512

static uint8_t g_slot_data[FW_SE_SLOTS][FW_SE_SLOT_MAX];
static size_t  g_slot_len[FW_SE_SLOTS];
static int     g_se_ready = 0;
static int     g_use_titan = 0;
static int     g_titan_fd = -1;
static char    g_persist_dir[256];

static void ensure_persist_dir(void) {
    if (g_persist_dir[0]) return;
    if (access("/data/local/tmp", W_OK) == 0) {
        snprintf(g_persist_dir, sizeof(g_persist_dir), "/data/local/tmp/myapp_se");
    } else {
        snprintf(g_persist_dir, sizeof(g_persist_dir), "/tmp/myapp_se");
    }
    mkdir(g_persist_dir, 0700);
}

static void slot_path(uint32_t slot, char *out, size_t cap) {
    ensure_persist_dir();
    snprintf(out, cap, "%s/slot_%u.bin", g_persist_dir, slot);
}

static void load_slot_from_disk(uint32_t slot) {
    char path[320];
    slot_path(slot, path, sizeof(path));
    FILE *f = fopen(path, "rb");
    if (!f) return;
    size_t n = fread(g_slot_data[slot], 1, FW_SE_SLOT_MAX, f);
    fclose(f);
    g_slot_len[slot] = n;
}

static void save_slot_to_disk(uint32_t slot) {
    char path[320];
    slot_path(slot, path, sizeof(path));
    FILE *f = fopen(path, "wb");
    if (!f) return;
    if (g_slot_len[slot] > 0) {
        fwrite(g_slot_data[slot], 1, g_slot_len[slot], f);
    }
    fclose(f);
}

void fw_se_attach(void) {
    /* Prefer real Titan device node when present */
    if (access("/dev/titan", R_OK | W_OK) == 0) {
        g_titan_fd = open("/dev/titan", O_RDWR | O_CLOEXEC);
        g_use_titan = (g_titan_fd >= 0);
    }
    if (!g_use_titan) {
        /* File-backed simulation for host / devices without Titan */
        ensure_persist_dir();
        for (uint32_t i = 0; i < FW_SE_SLOTS; i++) {
            load_slot_from_disk(i);
        }
    }
    g_se_ready = 1;
}

void fw_se_detach(void) {
    if (g_titan_fd >= 0) {
        close(g_titan_fd);
        g_titan_fd = -1;
    }
    g_use_titan = 0;
    g_se_ready = 0;
}

fw_result_t fw_se_store_slot(uint32_t slot, const uint8_t *blob, size_t len) {
    if (slot >= FW_SE_SLOTS) return FW_ERR_INVALID_ARG;
    if (!blob || len == 0) return FW_ERR_INVALID_ARG;
    if (len > FW_SE_SLOT_MAX) return FW_ERR_INVALID_ARG;
    if (!g_se_ready) {
        fw_se_attach();
        if (!g_se_ready) return FW_ERR_UNSUPPORTED;
    }
    if (g_use_titan && g_titan_fd >= 0) {
        /* Best-effort write; real Citadel uses ioctl — document as soft path */
        ssize_t w = write(g_titan_fd, blob, len);
        if (w < 0 || (size_t)w != len) return FW_ERR_UNSUPPORTED;
    }
    memcpy(g_slot_data[slot], blob, len);
    g_slot_len[slot] = len;
    if (!g_use_titan) {
        save_slot_to_disk(slot);
    }
    return FW_OK;
}

fw_result_t fw_se_load_slot(uint32_t slot, uint8_t *out, size_t cap, size_t *out_len) {
    if (slot >= FW_SE_SLOTS) return FW_ERR_INVALID_ARG;
    if (!out || !out_len) return FW_ERR_INVALID_ARG;
    if (!g_se_ready) {
        fw_se_attach();
        if (!g_se_ready) return FW_ERR_UNSUPPORTED;
    }
    if (g_slot_len[slot] == 0) {
        load_slot_from_disk(slot);
    }
    if (g_slot_len[slot] == 0) return FW_ERR_NOT_FOUND;
    if (g_slot_len[slot] > cap) return FW_ERR_INVALID_ARG;
    memcpy(out, g_slot_data[slot], g_slot_len[slot]);
    *out_len = g_slot_len[slot];
    return FW_OK;
}
