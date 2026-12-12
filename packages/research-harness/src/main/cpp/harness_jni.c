#include <jni.h>
#include <string.h>
#include <stdlib.h>

#include "harness.h"

JNIEXPORT jlong JNICALL
Java_com_myapp_research_HarnessActivity_nativeFengShui(
    JNIEnv *env, jobject thiz, jlong size, jlong alignment, jlong count, jint tag) {
    (void)env; (void)thiz;
    feng_shui_spec spec = {
        .size = (size_t)size,
        .alignment = (size_t)alignment,
        .count = (size_t)count,
        .tag = (uint8_t)tag,
    };
    feng_shui_result r = {0};
    if (har_feng_shui_run(&spec, &r) != HAR_OK) {
        return 0;
    }
    /* Return a pointer to a small heap struct holding the result. The Kotlin
     * side calls nativeFengShuiFree to release it. */
    feng_shui_result *heap = (feng_shui_result *)malloc(sizeof(feng_shui_result));
    if (!heap) {
        har_feng_shui_free(&r);
        return 0;
    }
    *heap = r;
    return (jlong)(intptr_t)heap;
}

JNIEXPORT jstring JNICALL
Java_com_myapp_research_HarnessActivity_nativeFengShuiReport(
    JNIEnv *env, jobject thiz, jlong handle) {
    (void)thiz;
    feng_shui_result *r = (feng_shui_result *)(intptr_t)handle;
    if (!r || !r->slots) {
        return (*env)->NewStringUTF(env, "[]");
    }
    /* Build "[0x...,0x...,...]" manually to avoid pulling a JSON lib into JNI. */
    size_t buf_len = r->count * 24 + 4;
    char *buf = (char *)malloc(buf_len);
    if (!buf) {
        return (*env)->NewStringUTF(env, "[]");
    }
    size_t off = 0;
    off += snprintf(buf + off, buf_len - off, "[");
    for (size_t i = 0; i < r->count; i++) {
        off += snprintf(buf + off, buf_len - off, "%s0x%lx",
                        i ? "," : "", (unsigned long)(uintptr_t)r->slots[i]);
        if (off + 32 >= buf_len) break;
    }
    snprintf(buf + off, buf_len - off, "]");
    jstring out = (*env)->NewStringUTF(env, buf);
    free(buf);
    return out;
}

JNIEXPORT void JNICALL
Java_com_myapp_research_HarnessActivity_nativeFengShuiFree(
    JNIEnv *env, jobject thiz, jlong handle) {
    (void)env; (void)thiz;
    feng_shui_result *r = (feng_shui_result *)(intptr_t)handle;
    if (!r) return;
    har_feng_shui_free(r);
    free(r);
}

JNIEXPORT jstring JNICALL
Java_com_myapp_research_HarnessActivity_nativeMemSnapshot(
    JNIEnv *env, jobject thiz) {
    (void)thiz;
    mem_region regions[512];
    size_t n = 0;
    if (har_mem_snapshot(regions, 512, &n) != HAR_OK) {
        return (*env)->NewStringUTF(env, "[]");
    }
    size_t buf_len = n * 96 + 4;
    char *buf = (char *)malloc(buf_len);
    if (!buf) {
        return (*env)->NewStringUTF(env, "[]");
    }
    size_t off = 0;
    off += snprintf(buf + off, buf_len - off, "[");
    for (size_t i = 0; i < n; i++) {
        off += snprintf(buf + off, buf_len - off,
            "%s{\"base\":\"0x%lx\",\"size\":%zu,\"name\":\"%s\"}",
            i ? "," : "",
            (unsigned long)regions[i].base,
            regions[i].size,
            regions[i].name);
        if (off + 128 >= buf_len) break;
    }
    snprintf(buf + off, buf_len - off, "]");
    jstring out = (*env)->NewStringUTF(env, buf);
    free(buf);
    return out;
}
