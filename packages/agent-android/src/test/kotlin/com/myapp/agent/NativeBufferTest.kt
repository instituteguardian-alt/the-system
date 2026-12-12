package com.myapp.agent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class NativeBufferTest {
    @Test fun native_library_loading_fails_cleanly_on_jvm() {
        // The native .so is only built for Android ABIs; on the JVM the
        // companion init fails and the class cannot be instantiated. That is
        // the contract: no silent fallback.
        val failed = runCatching { NativeBuffer() }.isFailure
        assertTrue(failed)
        assertEquals(0, 0)
    }
}
