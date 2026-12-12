#ifndef RESEARCH_HARNESS_H
#define RESEARCH_HARNESS_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef enum {
    HAR_OK = 0,
    HAR_ERR_INVALID_ARG = 1,
    HAR_ERR_ALLOC = 2,
    HAR_ERR_IO = 3,
    HAR_ERR_NOT_FOUND = 4,
} har_result;

typedef struct {
    size_t size;
    size_t alignment;
    size_t count;
    uint8_t tag;
} feng_shui_spec;

typedef struct {
    void **slots;
    size_t count;
} feng_shui_result;

har_result har_feng_shui_run(const feng_shui_spec *spec, feng_shui_result *out);
void har_feng_shui_free(feng_shui_result *r);

typedef struct {
    uintptr_t address;
    size_t    size;
    uint8_t   bytes[64];
    size_t    bytes_len;
} leak_candidate;

har_result har_leak_scan(uintptr_t region_start, size_t region_size,
                         leak_candidate *out, size_t cap, size_t *out_len);

typedef struct {
    uintptr_t base;
    size_t    size;
    uint32_t  checksum;
    char      name[32];
} mem_region;

har_result har_mem_snapshot(mem_region *out, size_t cap, size_t *out_len);

#ifdef __cplusplus
}
#endif

#endif
