package com.myapp.agent

/**
 * JNI bridge over the native byte buffer. Owns a heap handle; call close()
 * to release. Not thread-safe across create/close; append/drain are locked
 * natively.
 */
class NativeBuffer : AutoCloseable {
    private var handle: Long = nativeCreate()

    fun append(bytes: ByteArray): Boolean {
        check(handle != 0L) { "buffer closed" }
        return nativeAppend(handle, bytes)
    }

    fun drain(): ByteArray {
        check(handle != 0L) { "buffer closed" }
        return nativeDrain(handle)
    }

    fun size(): Int {
        check(handle != 0L) { "buffer closed" }
        return nativeSize(handle)
    }

    override fun close() {
        if (handle != 0L) {
            nativeDestroy(handle)
            handle = 0L
        }
    }

    private external fun nativeCreate(): Long
    private external fun nativeDestroy(handle: Long)
    private external fun nativeAppend(handle: Long, bytes: ByteArray): Boolean
    private external fun nativeDrain(handle: Long): ByteArray
    private external fun nativeSize(handle: Long): Int

    companion object {
        init { System.loadLibrary("native_buffer") }
    }
}
