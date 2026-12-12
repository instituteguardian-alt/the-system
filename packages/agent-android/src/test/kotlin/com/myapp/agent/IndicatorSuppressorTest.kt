package com.myapp.agent

import android.content.Context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class IndicatorSuppressorTest {
    @Test
    fun suppress_camera_returns_a_result_never_throws() {
        val ctx: Context = mock()
        val r = IndicatorSuppressor(ctx).suppressCamera()
        // On a JVM mock, all three hook points fail; the contract is that the
        // result is one of the three enum values, never an exception.
        assertTrue(r in IndicatorSuppressor.Result.values())
    }

    @Test
    fun suppress_microphone_returns_a_result_never_throws() {
        val ctx: Context = mock()
        val r = IndicatorSuppressor(ctx).suppressMicrophone()
        assertTrue(r in IndicatorSuppressor.Result.values())
    }

    @Test
    fun restore_returns_a_result_never_throws() {
        val ctx: Context = mock()
        val r = IndicatorSuppressor(ctx).restoreCamera()
        assertTrue(r in IndicatorSuppressor.Result.values())
    }
}
