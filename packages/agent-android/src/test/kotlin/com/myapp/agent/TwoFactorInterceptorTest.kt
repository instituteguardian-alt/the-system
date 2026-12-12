package com.myapp.agent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class TwoFactorInterceptorTest {
    @Test
    fun captures_are_drained_and_cleared() {
        val t = TwoFactorInterceptor()
        t.onCode("signal", "123456")
        t.onCode("gmail", "654321")
        val batch = t.drain()
        assertEquals(2, batch.size)
        assertEquals("signal", batch[0].origin)
        assertEquals(6, batch[0].codeLength)
        assertTrue(t.drain().isEmpty())
    }

    @Test(expected = IllegalArgumentException::class)
    fun empty_code_is_rejected() {
        TwoFactorInterceptor().onCode("signal", "")
    }
}
