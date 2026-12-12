package com.myapp.agent

import org.junit.Assert.assertTrue
import org.junit.Test

class CameraCaptureNoIndicatorTest {
    @Test fun camera_capture_is_typed_and_fails_closed_without_hardware() {
        // In a pure JVM test there is no camera, so the call must return a
        // failure (not throw) and never succeed silently.
        val ctx = android.test.mock.MockContext() as android.content.Context
        val cap = CameraCaptureNoIndicator(ctx)
        val r = cap.captureOnce()
        assertTrue(r.isFailure)
    }
}
