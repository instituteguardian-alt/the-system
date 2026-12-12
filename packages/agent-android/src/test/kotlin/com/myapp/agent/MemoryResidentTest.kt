package com.myapp.agent

import org.junit.Assert.assertEquals
import org.junit.Test

class MemoryResidentTest {
    @Test
    fun run_returns_result_of_block() {
        val r = MemoryResidentExec.run { 42 }
        assertEquals(42, r)
    }

    @Test
    fun run_propagates_exceptions() {
        val failed = runCatching {
            MemoryResidentExec.run<Unit> { error("boom") }
        }.isFailure
        assertEquals(true, failed)
    }
}
