#include "harness.h"

#include <string.h>

/*
 * Pointer-likelihood scan. Walks a caller-supplied memory region in 8-byte
 * steps and records addresses that look like plausible pointers into a
 * common Android user-space range (0x7f0000000000 .. 0x7fffffffffff for
 * arm64, or 0xb0000000 .. 0xc0000000 for 32-bit). The research team uses
 * this to find leak candidates on a target build; it does not itself leak.
 */
static int looks_like_arm64_ptr(uint64_t v) {
    return v >= 0x0000007f00000000ULL && v <= 0x0000007fffffffffULL;
}
static int looks_like_arm32_ptr(uint64_t v) {
    return v >= 0x00000000b0000000ULL && v <= 0x00000000c0000000ULL;
}

har_result har_leak_scan(uintptr_t region_start, size_t region_size,
                         leak_candidate *out, size_t cap, size_t *out_len) {
    if (!out || !out_len || region_size < 8) {
        return HAR_ERR_INVALID_ARG;
    }
    *out_len = 0;
    const uint8_t *p = (const uint8_t *)region_start;
    for (size_t off = 0; off + 8 <= region_size && *out_len < cap; off += 8) {
        uint64_t v;
        memcpy(&v, p + off, 8);
        if (looks_like_arm64_ptr(v) || looks_like_arm32_ptr(v)) {
            leak_candidate *c = &out[*out_len];
            c->address = region_start + off;
            c->size = 8;
            size_t n = region_size - off;
            if (n > sizeof(c->bytes)) n = sizeof(c->bytes);
            memcpy(c->bytes, p + off, n);
            c->bytes_len = n;
            (*out_len)++;
        }
    }
    return HAR_OK;
}
