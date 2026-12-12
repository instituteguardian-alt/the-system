#include <jni.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <fcntl.h>
#include <errno.h>

/*
 * Real Android-side environment probes for EnvDetectProbes.
 * Mirrors the signals that Rust DefaultProbes checks, using Android paths
 * and properties accessible from the agent process.
 */

static int file_exists(const char *path) {
    return access(path, F_OK) == 0;
}

static int read_file_contains(const char *path, const char *needle) {
    FILE *f = fopen(path, "r");
    if (!f) return 0;
    char buf[512];
    int found = 0;
    while (fgets(buf, sizeof(buf), f)) {
        if (strstr(buf, needle)) { found = 1; break; }
    }
    fclose(f);
    return found;
}

static int tracer_pid_nonzero(void) {
    FILE *f = fopen("/proc/self/status", "r");
    if (!f) return 0;
    char buf[256];
    int nonzero = 0;
    while (fgets(buf, sizeof(buf), f)) {
        if (strncmp(buf, "TracerPid:", 10) == 0) {
            int pid = 0;
            if (sscanf(buf + 10, "%d", &pid) == 1 && pid != 0) {
                nonzero = 1;
            }
            break;
        }
    }
    fclose(f);
    return nonzero;
}

static int prop_equals(const char *key, const char *want) {
    /* Read from /system/build.prop or getprop-style files when available */
    char line[256];
    FILE *f = fopen("/system/build.prop", "r");
    if (!f) f = fopen("/default.prop", "r");
    if (!f) return 0;
    size_t klen = strlen(key);
    int match = 0;
    while (fgets(line, sizeof(line), f)) {
        if (strncmp(line, key, klen) == 0 && line[klen] == '=') {
            char *val = line + klen + 1;
            /* strip newline */
            size_t n = strlen(val);
            while (n > 0 && (val[n-1] == '\n' || val[n-1] == '\r')) val[--n] = 0;
            if (strcmp(val, want) == 0) match = 1;
            break;
        }
    }
    fclose(f);
    return match;
}

static int proxy_env_set(void) {
    return getenv("http_proxy") || getenv("HTTP_PROXY") ||
           getenv("https_proxy") || getenv("HTTPS_PROXY");
}

JNIEXPORT jboolean JNICALL
Java_com_myapp_agent_delivery_EnvDetectProbes_nativeDebuggerAttached(JNIEnv *env, jobject thiz) {
    (void)env; (void)thiz;
    if (tracer_pid_nonzero()) return JNI_TRUE;
    /* JDWP / Frida common sockets */
    if (file_exists("/data/local/tmp/frida-server")) return JNI_TRUE;
    return JNI_FALSE;
}

JNIEXPORT jboolean JNICALL
Java_com_myapp_agent_delivery_EnvDetectProbes_nativeProxyConfigured(JNIEnv *env, jobject thiz) {
    (void)env; (void)thiz;
    if (proxy_env_set()) return JNI_TRUE;
    /* System proxy settings often mirrored under settings secure; best-effort */
    if (file_exists("/data/misc/ethernet/ipconfig.txt")) {
        if (read_file_contains("/data/misc/ethernet/ipconfig.txt", "proxy")) return JNI_TRUE;
    }
    return JNI_FALSE;
}

JNIEXPORT jboolean JNICALL
Java_com_myapp_agent_delivery_EnvDetectProbes_nativeRooted(JNIEnv *env, jobject thiz) {
    (void)env; (void)thiz;
    static const char *su_paths[] = {
        "/system/xbin/su", "/system/bin/su", "/sbin/su",
        "/system/app/Superuser.apk", "/system/app/SuperSU.apk",
        "/data/local/xbin/su", "/data/local/bin/su",
        "/su/bin/su", NULL
    };
    for (int i = 0; su_paths[i]; i++) {
        if (file_exists(su_paths[i])) return JNI_TRUE;
    }
    if (file_exists("/system/xbin/busybox") && file_exists("/system/bin/failsafe/su")) {
        return JNI_TRUE;
    }
    return JNI_FALSE;
}

JNIEXPORT jboolean JNICALL
Java_com_myapp_agent_delivery_EnvDetectProbes_nativeEmulator(JNIEnv *env, jobject thiz) {
    (void)env; (void)thiz;
    if (file_exists("/dev/goldfish") || file_exists("/dev/vboxguest") ||
        file_exists("/dev/qemu_pipe") || file_exists("/sys/qemu_trace")) {
        return JNI_TRUE;
    }
    if (prop_equals("ro.kernel.qemu", "1")) return JNI_TRUE;
    if (prop_equals("ro.hardware", "goldfish")) return JNI_TRUE;
    if (prop_equals("ro.hardware", "ranchu")) return JNI_TRUE;
    if (getenv("ANDROID_EMULATOR") != NULL) return JNI_TRUE;
    return JNI_FALSE;
}

JNIEXPORT jboolean JNICALL
Java_com_myapp_agent_delivery_EnvDetectProbes_nativeAnalysisSandbox(JNIEnv *env, jobject thiz) {
    (void)env; (void)thiz;
    /* Missing binder is a strong sandbox signal on Android */
    if (!file_exists("/dev/binder") && !file_exists("/dev/binderfs/binder")) {
        return JNI_TRUE;
    }
    /* Common analysis package markers */
    static const char *markers[] = {
        "/data/local/tmp/re.frida.server",
        "/data/local/tmp/frida",
        "/system/bin/qemu-props",
        NULL
    };
    for (int i = 0; markers[i]; i++) {
        if (file_exists(markers[i])) return JNI_TRUE;
    }
    return JNI_FALSE;
}
