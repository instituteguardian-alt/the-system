package com.myapp.agent

import android.content.Context
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class LocationFusionTest {
    @Test
    fun fails_closed_without_permission() {
        val ctx: Context = mock()
        val f = LocationFusion(ctx)
        assertTrue(f.latest().isFailure)
    }
}
