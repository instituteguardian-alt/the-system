package com.myapp.agent

import android.content.Context
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class CredentialHarvesterTest {
    @Test
    fun scan_returns_result_for_missing_file() {
        val ctx: Context = mock()
        val h = CredentialHarvester(ctx)
        val r = h.scan("does-not-exist.xml")
        // Either success with empty list, or failure — never throws.
        assertTrue(r.isSuccess || r.isFailure)
    }
}
