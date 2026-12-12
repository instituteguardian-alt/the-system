#include <jni.h>
#include <string.h>

#include "firmware.h"

/* JNI binding for com.myapp.agent.firmware.ReattestBridge.nativeCollectAttestation.
 *
 * The Kotlin method is declared `external fun nativeCollectAttestation(): String`.
 * It calls into fw_reattest_collect + fw_reattest_serialize and returns the
 * serialized JSON as a Java String. If either firmware call fails, this throws
 * a Java IllegalStateException so the Kotlin side surfaces it as a failed
 * re-attestation (which quarantines the endpoint server-side). */

static void throw_illegal_state(JNIEnv *env, const char *msg) {
    jclass cls = (*env)->FindClass(env, "java/lang/IllegalStateException");
    if (cls != NULL) {
        (*env)->ThrowNew(env, cls, msg);
    }
}

JNIEXPORT jstring JNICALL
Java_com_myapp_agent_firmware_ReattestBridge_nativeCollectAttestation(
    JNIEnv *env, jobject thiz) {
    (void)thiz;

    fw_attestation_t att;
    fw_result_t rc = fw_reattest_collect(&att);
    if (rc != FW_OK) {
        throw_illegal_state(env, "fw_reattest_collect failed");
        return NULL;
    }

    char buf[512];
    size_t out_len = 0;
    rc = fw_reattest_serialize(&att, buf, sizeof buf, &out_len);
    if (rc != FW_OK) {
        throw_illegal_state(env, "fw_reattest_serialize failed");
        return NULL;
    }

    /* Construct a Java String of exactly out_len bytes. */
    jbyteArray arr = (*env)->NewByteArray(env, (jsize)out_len);
    if (arr == NULL) {
        throw_illegal_state(env, "out of memory");
        return NULL;
    }
    (*env)->SetByteArrayRegion(env, arr, 0, (jsize)out_len, (const jbyte *)buf);

    jclass strCls = (*env)->FindClass(env, "java/lang/String");
    if (strCls == NULL) {
        throw_illegal_state(env, "String class not found");
        return NULL;
    }
    jmethodID ctor = (*env)->GetMethodID(env, strCls, "<init>", "([BLjava/lang/String;)V");
    if (ctor == NULL) {
        throw_illegal_state(env, "String ctor not found");
        return NULL;
    }
    jstring utf8 = (*env)->NewStringUTF(env, "UTF-8");
    if (utf8 == NULL) {
        throw_illegal_state(env, "UTF-8 literal");
        return NULL;
    }
    return (jstring)(*env)->NewObject(env, strCls, ctor, arr, utf8);
}
