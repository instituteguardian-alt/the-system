#include "harness.h"

#include <stdlib.h>
#include <string.h>

/*
 * Heap-shaping experiment driver.
 *
 * The harness does not claim to know the target process's allocator. It
 * performs a sequence of allocations of user-controlled size/alignment/count
 * and reports the returned addresses, so the research team can observe the
 * allocator's behavior on the target build.
 *
 * The actual shaping strategy is chosen by the research team. This function
 * is the primitive; the strategy is data the team supplies.
 */
har_result har_feng_shui_run(const feng_shui_spec *spec, feng_shui_result *out) {
    if (!spec || !out) {
        return HAR_ERR_INVALID_ARG;
    }
    if (spec->size == 0 || spec->count == 0 || spec->alignment == 0) {
        return HAR_ERR_INVALID_ARG;
    }
    out->slots = (void **)calloc(spec->count, sizeof(void *));
    if (!out->slots) {
        return HAR_ERR_ALLOC;
    }
    out->count = 0;
    for (size_t i = 0; i < spec->count; i++) {
        size_t sz = spec->size;
        /* aligned_alloc requires size % alignment == 0 */
        if (sz % spec->alignment != 0) {
            sz += spec->alignment - (sz % spec->alignment);
        }
        void *p = aligned_alloc(spec->alignment, sz);
        if (!p) {
            har_feng_shui_free(out);
            return HAR_ERR_ALLOC;
        }
        memset(p, spec->tag, sz);
        out->slots[i] = p;
        out->count++;
    }
    return HAR_OK;
}

void har_feng_shui_free(feng_shui_result *r) {
    if (!r || !r->slots) {
        return;
    }
    for (size_t i = 0; i < r->count; i++) {
        free(r->slots[i]);
    }
    free(r->slots);
    r->slots = NULL;
    r->count = 0;
}
