package com.myapp.agent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class KeystrokeLoggerTest {
    @Test
    fun no_keys_returns_null_batch() {
        val k = KeystrokeLogger { true }
        assertNull(k.flush("app"))
    }

    @Test
    fun keys_produce_batch() {
        val k = KeystrokeLogger { true }
        k.onKey("app")
        k.onKey("app")
        k.onKey("app")
        val b = k.flush("app")!!
        assertEquals(3, b.count)
        assertNull(k.flush("app"))
    }

    @Test
    fun policy_off_blocks_logging() {
        val k = KeystrokeLogger { false }
        k.onKey("app")
        assertNull(k.flush("app"))
    }
}
