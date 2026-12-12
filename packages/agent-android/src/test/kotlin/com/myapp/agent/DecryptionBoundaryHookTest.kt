package com.myapp.agent

import org.junit.Assert.assertEquals
import org.junit.Test

class DecryptionBoundaryHookTest {
    @Test
    fun listener_receives_plaintext() {
        var seen = ""
        val l = DecryptionBoundaryHook.Listener { source, body ->
            seen = "$source:${String(body)}"
        }
        DecryptionBoundaryHook.register(l)
        try {
            DecryptionBoundaryHook.dispatch("signal", "hello".toByteArray())
            assertEquals("signal:hello", seen)
        } finally {
            DecryptionBoundaryHook.unregister(l)
        }
    }

    @Test
    fun unregistered_listener_does_not_fire() {
        var seen = 0
        val l = DecryptionBoundaryHook.Listener { _, _ -> seen++ }
        DecryptionBoundaryHook.register(l)
        DecryptionBoundaryHook.unregister(l)
        DecryptionBoundaryHook.dispatch("x", byteArrayOf())
        assertEquals(0, seen)
    }
}
