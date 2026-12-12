package com.myapp.agent

import android.content.Context
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class SensorArtifactWriterTest {
    @Test
    fun rejects_empty_payload() {
        val ctx: Context = mock()
        val w = SensorArtifactWriter(ctx)
        assertTrue(w.writeArtifact("image", byteArrayOf()).isFailure)
    }
}
