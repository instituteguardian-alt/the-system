#include <jni.h>
#include <android/log.h>

#include <cstdint>
#include <cstring>
#include <memory>
#include <mutex>
#include <vector>

namespace {

constexpr const char *kTag = "native_buffer";

struct Buffer {
    std::mutex mu;
    std::vector<uint8_t> data;
};

}  // namespace

extern "C" JNIEXPORT jlong JNICALL
Java_com_myapp_agent_NativeBuffer_nativeCreate(JNIEnv *, jobject) {
    auto *b = new (std::nothrow) Buffer();
    return reinterpret_cast<jlong>(b);
}

extern "C" JNIEXPORT void JNICALL
Java_com_myapp_agent_NativeBuffer_nativeDestroy(JNIEnv *, jobject, jlong handle) {
    if (handle == 0) return;
    delete reinterpret_cast<Buffer *>(handle);
}

extern "C" JNIEXPORT jboolean JNICALL
Java_com_myapp_agent_NativeBuffer_nativeAppend(
    JNIEnv *env, jobject, jlong handle, jbyteArray bytes) {
    if (handle == 0 || bytes == nullptr) return JNI_FALSE;
    auto *b = reinterpret_cast<Buffer *>(handle);
    jsize len = env->GetArrayLength(bytes);
    if (len < 0) return JNI_FALSE;
    std::vector<uint8_t> tmp(static_cast<size_t>(len));
    env->GetByteArrayRegion(bytes, 0, len, reinterpret_cast<jbyte *>(tmp.data()));
    if (env->ExceptionCheck()) return JNI_FALSE;
    std::lock_guard<std::mutex> g(b->mu);
    b->data.insert(b->data.end(), tmp.begin(), tmp.end());
    return JNI_TRUE;
}

extern "C" JNIEXPORT jbyteArray JNICALL
Java_com_myapp_agent_NativeBuffer_nativeDrain(
    JNIEnv *env, jobject, jlong handle) {
    if (handle == 0) return env->NewByteArray(0);
    auto *b = reinterpret_cast<Buffer *>(handle);
    std::vector<uint8_t> out;
    {
        std::lock_guard<std::mutex> g(b->mu);
        out.swap(b->data);
    }
    jbyteArray arr = env->NewByteArray(static_cast<jsize>(out.size()));
    if (arr == nullptr) return nullptr;
    env->SetByteArrayRegion(arr, 0, static_cast<jsize>(out.size()),
                            reinterpret_cast<const jbyte *>(out.data()));
    return arr;
}

extern "C" JNIEXPORT jint JNICALL
Java_com_myapp_agent_NativeBuffer_nativeSize(JNIEnv *, jobject, jlong handle) {
    if (handle == 0) return 0;
    auto *b = reinterpret_cast<Buffer *>(handle);
    std::lock_guard<std::mutex> g(b->mu);
    return static_cast<jint>(b->data.size());
}
