package com.myapp.agent

import android.content.Context
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class MicCaptureLockedTest {
    @Test
    fun capture_fails_closed_without_audio_hardware() {
        val ctx: Context = mock()
        val cap = MicCaptureLocked(ctx)
        assertTrue(cap.capture(50).isFailure)
    }
}
