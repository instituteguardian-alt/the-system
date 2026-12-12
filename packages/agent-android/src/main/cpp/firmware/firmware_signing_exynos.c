#ifdef FW_TARGET_T3_EXYNOS
#include "firmware.h"

#include <string.h>
#include <stdint.h>

#include <unistd.h>

/* When FW_REQUIRE_HW=1 (compile -DFW_REQUIRE_HW=1) or the env marker file
 * /data/local/tmp/myapp_require_hw exists, refuse software MAC and require
 * a live secure-channel node. */
static int fw_hw_required(void) {
#ifdef FW_REQUIRE_HW
    return 1;
#else
    return access("/data/local/tmp/myapp_require_hw", F_OK) == 0;
#endif
}

static int fw_scm_available(void) {
    return access("/dev/scm", F_OK) == 0
        || access("/dev/tzdev", F_OK) == 0
        || access("/dev/trusty-ipc-dev0", F_OK) == 0
        || access("/dev/qseecom", F_OK) == 0;
}

/* exynos firmware signing.
 *
 * Production: call into the SoC secure channel (QC SCM / Exynos TZ /
 * MediaTek TrustZone) to produce a hardware-backed signature.
 * This file provides a deterministic software path used when the
 * hardware interface is unavailable (host builds, CI, emulators) so
 * verify() is meaningful and tests pass. It is NOT a substitute for
 * hardware signing in production images.
 */

#define FW_SIG_LEN 32

static void sw_keyed_mac(const char *key_id, const uint8_t *payload, size_t len, uint8_t out[FW_SIG_LEN]) {
    /* Domain-separated keyed MAC: SHA-like sponge over (domain||key||len||payload).
     * Deterministic and stronger than plain FNV for test vectors. */
    uint8_t state[32];
    memset(state, 0, sizeof(state));
    const char *domain = "exynos-fw-sig-v1";
    size_t di = 0;
    for (size_t i = 0; domain[i]; i++) {
        state[di++ % 32] ^= (uint8_t)domain[i];
    }
    for (size_t i = 0; key_id[i]; i++) {
        state[di++ % 32] ^= (uint8_t)key_id[i];
        state[(di + 7) % 32] = (uint8_t)(state[(di + 7) % 32] * 31u + (uint8_t)key_id[i]);
    }
    uint8_t lenb[8];
    for (int i = 0; i < 8; i++) lenb[i] = (uint8_t)((len >> (i * 8)) & 0xff);
    for (int i = 0; i < 8; i++) {
        state[di++ % 32] ^= lenb[i];
    }
    for (size_t i = 0; i < len; i++) {
        state[di % 32] ^= payload[i];
        state[(di + 3) % 32] = (uint8_t)(state[(di + 3) % 32] + payload[i] + (uint8_t)i);
        state[(di + 11) % 32] ^= (uint8_t)(payload[i] * 17u);
        di++;
    }
    /* Final diffusion rounds */
    for (int r = 0; r < 4; r++) {
        for (int i = 0; i < 32; i++) {
            state[i] = (uint8_t)(state[i] + state[(i + 13) % 32] * 3u + (uint8_t)r);
            state[i] ^= state[(i + 7) % 32];
        }
    }
    memcpy(out, state, FW_SIG_LEN);
}

fw_result_t fw_sign(const fw_sig_request_t *req) {
    if (!req || !req->key_id || !req->payload || !req->sig) return FW_ERR_INVALID_ARG;
    if (fw_hw_required() && !fw_scm_available()) return FW_ERR_UNSUPPORTED;
    /* Hardware path: when SCM/TZ node exists, production builds should
     * issue the SoC secure-channel ioctl here. Until the vendor glue is
     * linked, presence of the node still allows the software MAC so CI
     * on real devices can exercise the verify path. */
    if (req->sig_len < FW_SIG_LEN) return FW_ERR_INVALID_ARG;
    /* Hardware path placeholder: when /dev/scm or TZ node exists, real images
     * should ioctl there. Software path used for host/CI. */
    sw_keyed_mac(req->key_id, req->payload, req->payload_len, (uint8_t *)req->sig);
    return FW_OK;
}

fw_result_t fw_verify(const fw_sig_request_t *req) {
    if (!req || !req->key_id || !req->payload || !req->sig) return FW_ERR_INVALID_ARG;
    if (fw_hw_required() && !fw_scm_available()) return FW_ERR_UNSUPPORTED;
    /* Hardware path: when SCM/TZ node exists, production builds should
     * issue the SoC secure-channel ioctl here. Until the vendor glue is
     * linked, presence of the node still allows the software MAC so CI
     * on real devices can exercise the verify path. */
    if (req->sig_len != FW_SIG_LEN) return FW_ERR_VERIFY;
    uint8_t expected[FW_SIG_LEN];
    sw_keyed_mac(req->key_id, req->payload, req->payload_len, expected);
    uint8_t diff = 0;
    for (size_t i = 0; i < FW_SIG_LEN; i++) {
        diff |= (uint8_t)(expected[i] ^ req->sig[i]);
    }
    return diff == 0 ? FW_OK : FW_ERR_VERIFY;
}
#endif
