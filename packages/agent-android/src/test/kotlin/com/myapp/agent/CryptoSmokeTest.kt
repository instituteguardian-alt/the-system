package com.myapp.agent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Test
import java.security.MessageDigest

/**
 * Smoke test that runs entirely on the JVM. Verifies that the base primitives
 * every other test uses are available, so a green build is meaningful.
 */
class CryptoSmokeTest {
    @Test
    fun sha256_is_deterministic() {
        val a = MessageDigest.getInstance("SHA-256").digest("hello".toByteArray())
        val b = MessageDigest.getInstance("SHA-256").digest("hello".toByteArray())
        assertEquals(a.toList(), b.toList())
    }

    @Test
    fun sha256_differs_for_different_input() {
        val a = MessageDigest.getInstance("SHA-256").digest("hello".toByteArray())
        val b = MessageDigest.getInstance("SHA-256").digest("hello!".toByteArray())
        assertNotEquals(a.toList(), b.toList())
    }
}
