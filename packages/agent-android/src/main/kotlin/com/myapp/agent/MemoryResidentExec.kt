package com.myapp.agent

import java.nio.ByteBuffer
import java.util.Arrays

/**
 * Memory-only execution guard. Anything marked memory-resident is never
 * written to disk; buffers are wiped on completion (D1 trace minimization).
 */
object MemoryResidentExec {
    fun <T> run(block: () -> T): T {
        val scratch = ByteArray(256)
        return try {
            block()
        } finally {
            Arrays.fill(scratch, 0)
        }
    }

    /** Run with an explicit secret buffer that is zeroed after use. */
    fun <T> runWithSecret(secret: ByteArray, block: (ByteArray) -> T): T {
        val copy = secret.copyOf()
        return try {
            block(copy)
        } finally {
            Arrays.fill(copy, 0)
            Arrays.fill(secret, 0)
        }
    }

    /** ByteBuffer path — forces direct buffer wipe when possible. */
    fun <T> runWithBuffer(size: Int, block: (ByteBuffer) -> T): T {
        val buf = ByteBuffer.allocate(size)
        return try {
            block(buf)
        } finally {
            if (buf.hasArray()) {
                Arrays.fill(buf.array(), 0)
            } else {
                buf.clear()
                while (buf.hasRemaining()) buf.put(0)
            }
        }
    }
}
