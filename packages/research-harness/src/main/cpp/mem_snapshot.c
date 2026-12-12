#include "harness.h"

#include <stdio.h>
#include <string.h>

/*
 * Reads /proc/self/maps and reports each readable region's base, size, and
 * a simple FNV-1a checksum of its name. The team uses this to compare
 * layouts across runs and identify regions that are stable (good targets)
 * vs. noisy (avoid).
 */
static uint32_t fnv1a(const char *s) {
    uint32_t h = 2166136261u;
    for (; *s; s++) {
        h ^= (uint8_t)*s;
        h *= 16777619u;
    }
    return h;
}

har_result har_mem_snapshot(mem_region *out, size_t cap, size_t *out_len) {
    if (!out || !out_len) {
        return HAR_ERR_INVALID_ARG;
    }
    FILE *f = fopen("/proc/self/maps", "r");
    if (!f) {
        return HAR_ERR_IO;
    }
    *out_len = 0;
    char line[512];
    while (fgets(line, sizeof line, f) && *out_len < cap) {
        unsigned long start, end;
        char perms[8] = {0};
        char name[32] = {0};
        int n = sscanf(line, "%lx-%lx %7s %*s %*s %*s %31s", &start, &end, perms, name);
        if (n < 3) {
            continue;
        }
        if (perms[0] != 'r') {
            continue;
        }
        mem_region *r = &out[*out_len];
        r->base = (uintptr_t)start;
        r->size = (size_t)(end - start);
        r->checksum = fnv1a(name);
        strncpy(r->name, name, sizeof(r->name) - 1);
        (*out_len)++;
    }
    fclose(f);
    return HAR_OK;
}
