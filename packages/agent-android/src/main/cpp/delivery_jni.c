#include <jni.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <dlfcn.h>

#include "myapp_exploit.h"

/*
 * JNI bridge for DeliveryService (style A — runtime dlopen).
 *
 * Holds registry JSON, parses intent, resolves so_path from the registry,
 * dlopen()s the exploit .so, resolves myapp_exploit_run (+ optional ABI
 * version), invokes it, and returns a structured JSON ExploitReport.
 */

typedef struct {
    char *registry_json;
    volatile int cancel;
} delivery_handle;

typedef int (*myapp_exploit_run_fn)(const myapp_exploit_ctx *ctx, myapp_exploit_result *out);
typedef uint32_t (*myapp_exploit_abi_version_fn)(void);

static char *jstring_to_c(JNIEnv *env, jstring js) {
    if (!js) return NULL;
    const char *utf = (*env)->GetStringUTFChars(env, js, NULL);
    if (!utf) return NULL;
    size_t n = strlen(utf);
    char *out = (char *)malloc(n + 1);
    if (out) {
        memcpy(out, utf, n + 1);
    }
    (*env)->ReleaseStringUTFChars(env, js, utf);
    return out;
}

static int json_extract_string(const char *json, const char *key, char *out, size_t cap) {
    /* Minimal key lookup: "key"\s*:\s*"value" */
    char pattern[128];
    snprintf(pattern, sizeof(pattern), "\"%s\"", key);
    const char *p = strstr(json, pattern);
    if (!p) return -1;
    p = strchr(p + strlen(pattern), ':');
    if (!p) return -1;
    p++;
    while (*p == ' ' || *p == '\t') p++;
    if (*p != '"') return -1;
    p++;
    size_t i = 0;
    while (*p && *p != '"' && i + 1 < cap) {
        if (*p == '\\' && p[1]) { p++; }
        out[i++] = *p++;
    }
    out[i] = 0;
    return 0;
}

/* Escape a string for embedding in a JSON value (no surrounding quotes). */
static void json_escape(const char *in, char *out, size_t cap) {
    size_t o = 0;
    if (!in) {
        if (cap) out[0] = 0;
        return;
    }
    while (*in && o + 2 < cap) {
        char c = *in++;
        if (c == '"' || c == '\\') {
            out[o++] = '\\';
            out[o++] = c;
        } else if ((unsigned char)c < 0x20) {
            /* skip control chars */
        } else {
            out[o++] = c;
        }
    }
    out[o] = 0;
}

JNIEXPORT jlong JNICALL
Java_com_myapp_agent_delivery_DeliveryService_nativeCreateOrchestrator(
    JNIEnv *env, jobject thiz, jstring registry_json) {
    (void)thiz;
    delivery_handle *h = (delivery_handle *)calloc(1, sizeof(delivery_handle));
    if (!h) return 0;
    h->registry_json = jstring_to_c(env, registry_json);
    h->cancel = 0;
    return (jlong)(intptr_t)h;
}

JNIEXPORT jstring JNICALL
Java_com_myapp_agent_delivery_DeliveryService_nativeRunIntent(
    JNIEnv *env, jobject thiz, jlong handle, jstring intent_json) {
    (void)thiz;
    delivery_handle *h = (delivery_handle *)(intptr_t)handle;
    char *intent = jstring_to_c(env, intent_json);
    char report[768];

    if (!h || !intent) {
        snprintf(report, sizeof(report),
            "{\"status\":8,\"reached_stage\":0,\"failure_code\":1,"
            "\"failure_reason\":\"invalid_handle_or_intent\"}");
        free(intent);
        return (*env)->NewStringUTF(env, report);
    }

    if (h->cancel) {
        snprintf(report, sizeof(report),
            "{\"status\":7,\"reached_stage\":0,\"failure_code\":0,"
            "\"failure_reason\":\"cancelled\"}");
        free(intent);
        return (*env)->NewStringUTF(env, report);
    }

    char fingerprint[256] = {0};
    char vector_kind[64] = {0};
    char so_path[512] = {0};
    char os_build[128] = {0};
    char app_version[64] = {0};
    char arch[32] = {0};
    char vendor[32] = {0};

    json_extract_string(intent, "fingerprint", fingerprint, sizeof(fingerprint));
    json_extract_string(intent, "vector_kind", vector_kind, sizeof(vector_kind));
    if (vector_kind[0] == 0) {
        json_extract_string(intent, "vector", vector_kind, sizeof(vector_kind));
    }
    json_extract_string(intent, "os_build", os_build, sizeof(os_build));
    json_extract_string(intent, "app_version", app_version, sizeof(app_version));
    json_extract_string(intent, "arch", arch, sizeof(arch));
    json_extract_string(intent, "vendor", vendor, sizeof(vendor));

    /* Look up matching so_path in registry JSON if present */
    int chain_found = 0;
    if (h->registry_json && fingerprint[0]) {
        const char *fp = strstr(h->registry_json, fingerprint);
        if (fp) {
            const char *so = strstr(fp, "\"so_path\"");
            if (so && (size_t)(so - fp) < 400) {
                if (json_extract_string(so - 1, "so_path", so_path, sizeof(so_path)) == 0) {
                    chain_found = so_path[0] != 0;
                }
            }
        }
        if (!chain_found) {
            if (json_extract_string(h->registry_json, "so_path", so_path, sizeof(so_path)) == 0) {
                chain_found = so_path[0] != 0;
            }
        }
    }
    /* Intent may also carry so_path directly (e.g. after local resolution). */
    if (!chain_found) {
        if (json_extract_string(intent, "so_path", so_path, sizeof(so_path)) == 0) {
            chain_found = so_path[0] != 0;
        }
    }

    if (!chain_found) {
        snprintf(report, sizeof(report),
            "{\"status\":1,\"reached_stage\":0,\"failure_code\":0,"
            "\"failure_reason\":\"no_chain_registered\","
            "\"fingerprint\":\"%s\",\"vector_kind\":\"%s\"}",
            fingerprint, vector_kind);
        free(intent);
        return (*env)->NewStringUTF(env, report);
    }

    /*
     * Style A: runtime dlopen of the registry-supplied exploit .so.
     * The .so must export myapp_exploit_run (and optionally
     * myapp_exploit_abi_version). See include/myapp_exploit.h.
     */
    void *lib = dlopen(so_path, RTLD_NOW);
    if (!lib) {
        const char *err = dlerror();
        char reason[256];
        snprintf(reason, sizeof(reason), "dlopen_failed:%s", err ? err : "unknown");
        char escaped[256];
        json_escape(reason, escaped, sizeof(escaped));
        snprintf(report, sizeof(report),
            "{\"status\":8,\"reached_stage\":0,\"failure_code\":3,"
            "\"failure_reason\":\"%s\","
            "\"so_path\":\"%s\",\"fingerprint\":\"%s\",\"vector_kind\":\"%s\"}",
            escaped, so_path, fingerprint, vector_kind);
        free(intent);
        return (*env)->NewStringUTF(env, report);
    }

    /* Optional ABI gate. */
    myapp_exploit_abi_version_fn abi_fn =
        (myapp_exploit_abi_version_fn)dlsym(lib, "myapp_exploit_abi_version");
    if (abi_fn) {
        uint32_t word = abi_fn();
        uint16_t major = (uint16_t)(word >> 16);
        if (major != MYAPP_EXPLOIT_ABI_MAJOR) {
            dlclose(lib);
            snprintf(report, sizeof(report),
                "{\"status\":8,\"reached_stage\":0,\"failure_code\":4,"
                "\"failure_reason\":\"abi_mismatch\","
                "\"so_path\":\"%s\",\"expected_major\":%d,\"got_major\":%u}",
                so_path, MYAPP_EXPLOIT_ABI_MAJOR, (unsigned)major);
            free(intent);
            return (*env)->NewStringUTF(env, report);
        }
    }

    myapp_exploit_run_fn run_fn =
        (myapp_exploit_run_fn)dlsym(lib, "myapp_exploit_run");
    if (!run_fn) {
        const char *err = dlerror();
        char reason[256];
        snprintf(reason, sizeof(reason), "dlsym_failed:%s", err ? err : "myapp_exploit_run");
        char escaped[256];
        json_escape(reason, escaped, sizeof(escaped));
        dlclose(lib);
        snprintf(report, sizeof(report),
            "{\"status\":8,\"reached_stage\":0,\"failure_code\":5,"
            "\"failure_reason\":\"%s\","
            "\"so_path\":\"%s\"}",
            escaped, so_path);
        free(intent);
        return (*env)->NewStringUTF(env, report);
    }

    myapp_exploit_ctx ctx;
    memset(&ctx, 0, sizeof(ctx));
    ctx.os_build = os_build[0] ? os_build : NULL;
    ctx.app_version = app_version[0] ? app_version : NULL;
    ctx.arch = arch[0] ? arch : NULL;
    ctx.vendor = vendor[0] ? vendor : NULL;
    ctx.vector_kind = vector_kind[0] ? vector_kind : NULL;
    ctx.vector_handle = 0;
    ctx.cancel_flag = &h->cancel;
    ctx.on_stage = NULL;
    ctx.on_failure = NULL;
    ctx.user = NULL;

    myapp_exploit_result result;
    memset(&result, 0, sizeof(result));
    result.status = MYAPP_EXPLOIT_INTERNAL_ERROR;
    result.reached_stage = MYAPP_STAGE_DELIVERY;

    int rc = run_fn(&ctx, &result);
    dlclose(lib);

    if (rc != 0) {
        snprintf(report, sizeof(report),
            "{\"status\":8,\"reached_stage\":%d,\"failure_code\":6,"
            "\"failure_reason\":\"run_returned_nonzero\","
            "\"so_path\":\"%s\",\"rc\":%d}",
            (int)result.reached_stage, so_path, rc);
        free(intent);
        return (*env)->NewStringUTF(env, report);
    }

    char escaped_reason[280];
    json_escape(result.failure_reason, escaped_reason, sizeof(escaped_reason));

    snprintf(report, sizeof(report),
        "{\"status\":%d,\"reached_stage\":%d,\"failure_code\":%u,"
        "\"failure_reason\":\"%s\","
        "\"so_path\":\"%s\",\"fingerprint\":\"%s\",\"vector_kind\":\"%s\"}",
        (int)result.status,
        (int)result.reached_stage,
        (unsigned)result.failure_code,
        escaped_reason,
        so_path,
        fingerprint,
        vector_kind);

    free(intent);
    return (*env)->NewStringUTF(env, report);
}

JNIEXPORT void JNICALL
Java_com_myapp_agent_delivery_DeliveryService_nativeCancel(
    JNIEnv *env, jobject thiz, jlong handle) {
    (void)env; (void)thiz;
    delivery_handle *h = (delivery_handle *)(intptr_t)handle;
    if (h) h->cancel = 1;
}

JNIEXPORT void JNICALL
Java_com_myapp_agent_delivery_DeliveryService_nativeDestroy(
    JNIEnv *env, jobject thiz, jlong handle) {
    (void)env; (void)thiz;
    delivery_handle *h = (delivery_handle *)(intptr_t)handle;
    if (!h) return;
    free(h->registry_json);
    free(h);
}
