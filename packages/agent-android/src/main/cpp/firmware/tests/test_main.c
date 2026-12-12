#include "firmware.h"

#include <stdio.h>
#include <string.h>

static int g_failures = 0;
static int g_tests = 0;

void fw_test_assert(int cond, const char *what) {
    g_tests++;
    if (!cond) {
        g_failures++;
        fprintf(stderr, "FAIL: %s\n", what);
    }
}

void fw_test_assert_result(fw_result_t got, fw_result_t want, const char *what) {
    g_tests++;
    if (got != want) {
        g_failures++;
        fprintf(stderr, "FAIL: %s: got %s want %s\n",
                what, fw_result_str(got), fw_result_str(want));
    }
}

void test_persistence(void);
void test_signing(void);
void test_reattest(void);

int main(void) {
    test_persistence();
    test_signing();
    test_reattest();
    if (g_failures) {
        fprintf(stderr, "%d/%d failed\n", g_failures, g_tests);
        return 1;
    }
    printf("ok: %d tests\n", g_tests);
    return 0;
}
