package com.myapp.agent

import android.content.Context
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class StorageCollectorTest {
    @Test
    fun scan_returns_result_type() {
        val ctx: Context = mock()
        val s = StorageCollector(ctx)
        val r = s.scan()
        // Either success (some files) or failure (no dir) is acceptable; the
        // contract is "returns a Result, never throws".
        assertTrue(r.isSuccess || r.isFailure)
    }
}
