#include <jni.h>
#include <stdint.h>
#include <stdlib.h>
#include <time.h>

typedef struct {
    int64_t ttl_secs;
    int wipe_on_expiry;
    int64_t last_contact_unix;
    int64_t armed_at_unix;
    int state; /* 0=armed, 1=contacted, 2=expired, 3=wiped */
} deadman_t;

static int64_t now_unix(void) {
    return (int64_t)time(NULL);
}

JNIEXPORT jlong JNICALL
Java_com_myapp_agent_delivery_DeadmanHost_nativeNewDeadman(
    JNIEnv *env, jobject thiz, jlong ttl_secs, jboolean wipe_on_expiry) {
    (void)env; (void)thiz;
    deadman_t *d = (deadman_t *)calloc(1, sizeof(deadman_t));
    if (!d) return 0;
    d->ttl_secs = ttl_secs > 0 ? ttl_secs : 86400;
    d->wipe_on_expiry = wipe_on_expiry ? 1 : 0;
    d->last_contact_unix = now_unix();
    d->armed_at_unix = d->last_contact_unix;
    d->state = 0;
    return (jlong)(intptr_t)d;
}

JNIEXPORT jint JNICALL
Java_com_myapp_agent_delivery_DeadmanHost_nativeTick(JNIEnv *env, jobject thiz, jlong handle) {
    (void)env; (void)thiz;
    deadman_t *d = (deadman_t *)(intptr_t)handle;
    if (!d) return -1;
    if (d->state == 2 || d->state == 3) return d->state;
    int64_t elapsed = now_unix() - d->last_contact_unix;
    if (elapsed >= d->ttl_secs) {
        d->state = 2; /* expired */
        if (d->wipe_on_expiry) {
            d->state = 3; /* wiped */
        }
    }
    return d->state;
}

JNIEXPORT void JNICALL
Java_com_myapp_agent_delivery_DeadmanHost_nativeRecordContact(JNIEnv *env, jobject thiz, jlong handle) {
    (void)env; (void)thiz;
    deadman_t *d = (deadman_t *)(intptr_t)handle;
    if (!d) return;
    d->last_contact_unix = now_unix();
    if (d->state == 0 || d->state == 1) {
        d->state = 1; /* contacted */
    }
}

JNIEXPORT void JNICALL
Java_com_myapp_agent_delivery_DeadmanHost_nativeDestroy(JNIEnv *env, jobject thiz, jlong handle) {
    (void)env; (void)thiz;
    free((void *)(intptr_t)handle);
}
