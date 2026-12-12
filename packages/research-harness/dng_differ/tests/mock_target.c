#include <stdio.h>
#include <string.h>

/*
 * Mock target parser for the differ's self-test.
 *
 * It mirrors the oracle's output for a well-formed sample: it reads the same
 * fields the oracle reads and emits the same JSON shape. On this sample the
 * differ should report no divergence.
 *
 * Real target wrappers (for libimagecodec, libheif, etc.) have the same
 * signature but call the real parser; the differ is target-agnostic.
 */

int target_parse(const unsigned char *buf, size_t len, char *out, size_t out_cap) {
    if (!buf || len < 8) {
        snprintf(out, out_cap, "{\"accepted\": false}");
        return 0;
    }
    int be = (buf[0] == 'M' && buf[1] == 'M');
    if (!((buf[0] == 'I' && buf[1] == 'I') || be)) {
        snprintf(out, out_cap, "{\"accepted\": false}");
        return 0;
    }
    unsigned magic = be ? ((buf[2] << 8) | buf[3]) : (buf[2] | (buf[3] << 8));
    if (magic != 42) {
        snprintf(out, out_cap, "{\"accepted\": false}");
        return 0;
    }
    unsigned ifd_off = be
        ? ((buf[4] << 24) | (buf[5] << 16) | (buf[6] << 8) | buf[7])
        : (buf[4] | (buf[5] << 8) | (buf[6] << 16) | (buf[7] << 24));
    if (ifd_off + 2 > len) {
        snprintf(out, out_cap, "{\"accepted\": false}");
        return 0;
    }
    unsigned count = be
        ? ((buf[ifd_off] << 8) | buf[ifd_off + 1])
        : (buf[ifd_off] | (buf[ifd_off + 1] << 8));

    unsigned width = 0, height = 0, has_w = 0, has_h = 0;
    for (unsigned i = 0; i < count; i++) {
        size_t ep = ifd_off + 2 + i * 12;
        if (ep + 12 > len) break;
        unsigned tag = be ? ((buf[ep] << 8) | buf[ep + 1]) : (buf[ep] | (buf[ep + 1] << 8));
        unsigned type = be ? ((buf[ep + 2] << 8) | buf[ep + 3]) : (buf[ep + 2] | (buf[ep + 3] << 8));
        unsigned cnt = be
            ? ((buf[ep + 4] << 24) | (buf[ep + 5] << 16) | (buf[ep + 6] << 8) | buf[ep + 7])
            : (buf[ep + 4] | (buf[ep + 5] << 8) | (buf[ep + 6] << 16) | (buf[ep + 7] << 24));
        unsigned vo = be
            ? ((buf[ep + 8] << 24) | (buf[ep + 9] << 16) | (buf[ep + 10] << 8) | buf[ep + 11])
            : (buf[ep + 8] | (buf[ep + 9] << 8) | (buf[ep + 10] << 16) | (buf[ep + 11] << 24));
        if (tag == 0x0100 && type == 3 && cnt >= 1) {
            width = be ? ((vo >> 16) & 0xFFFF) : (vo & 0xFFFF);
            has_w = 1;
        } else if (tag == 0x0101 && type == 3 && cnt >= 1) {
            height = be ? ((vo >> 16) & 0xFFFF) : (vo & 0xFFFF);
            has_h = 1;
        }
    }
    snprintf(out, out_cap,
        "{\"accepted\": true, \"dimensions\": {\"width\": %u, \"height\": %u}, "
        "\"ifd\": {\"entry_count\": %u}}",
        has_w ? width : 0, has_h ? height : 0, count);
    return 0;
}
