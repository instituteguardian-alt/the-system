/*
 * Minimal Zygisk companion: when loaded into a target process, exposes a
 * native helper that encrypts a string and posts it to the agent abstract
 * socket. Actual Frida/ART hooks are supplied by the research operator;
 * this file only provides the encrypted transport into the agent.
 *
 * Build against Zygisk API headers from Magisk/Zygisk module template.
 */
#include <jni.h>
#include <string.h>
#include <unistd.h>
#include <sys/socket.h>
#include <sys/un.h>
#include <android/log.h>

#define LOG_TAG "myapp_lab_zygisk"
#define ALOGI(...) __android_log_print(ANDROID_LOG_INFO, LOG_TAG, __VA_ARGS__)
#define ALOGE(...) __android_log_print(ANDROID_LOG_ERROR, LOG_TAG, __VA_ARGS__)

/* Abstract socket name must match ExternalBridgeBackend.SOCKET_NAME */
static const char *kSocketName = "myapp_lab_injection";

extern "C" int myapp_lab_post_enc_line(const char *line) {
    if (!line) return -1;
    int fd = socket(AF_UNIX, SOCK_STREAM, 0);
    if (fd < 0) return -2;
    struct sockaddr_un addr;
    memset(&addr, 0, sizeof(addr));
    addr.sun_family = AF_UNIX;
    addr.sun_path[0] = '\0';
    strncpy(addr.sun_path + 1, kSocketName, sizeof(addr.sun_path) - 2);
    socklen_t len = offsetof(struct sockaddr_un, sun_path) + 1 + strlen(kSocketName);
    if (connect(fd, (struct sockaddr *)&addr, len) != 0) {
        close(fd);
        return -3;
    }
    size_t n = strlen(line);
    char buf[8192];
    if (n + 2 > sizeof(buf)) {
        close(fd);
        return -4;
    }
    memcpy(buf, line, n);
    buf[n] = '\n';
    ssize_t w = write(fd, buf, n + 1);
    close(fd);
    return (w == (ssize_t)(n + 1)) ? 0 : -5;
}

/* Zygisk module entry placeholders — link against real zygisk.hpp in CI. */
#ifdef MYAPP_HAS_ZYGISK_HEADERS
#include "zygisk.hpp"
using zygisk::Api;
using zygisk::AppSpecializeArgs;
class LabBridgeModule : public zygisk::ModuleBase {
public:
    void onLoad(Api *api, JNIEnv *env) override {
        this->api = api;
        this->env = env;
    }
    void preAppSpecialize(AppSpecializeArgs *args) override {
        // Optional: gate on packages.txt match using args->nice_name
        (void)args;
    }
private:
    Api *api = nullptr;
    JNIEnv *env = nullptr;
};
REGISTER_ZYGISK_MODULE(LabBridgeModule)
#endif
