package com.myapp.agent

import android.content.Context
import android.uwb.UwbManager

/**
 * D7 UWB ranging. The UWB stack is gated behind an active ranging session
 * with an authorized peer; without one it returns an empty result.
 */
class UwbRanging(private val context: Context) {
    data class RangingSample(val peerId: String, val distanceCm: Int)

    fun sample(): Result<List<RangingSample>> = runCatching {
        val mgr = context.getSystemService(Context.UWB_SERVICE) as? UwbManager
            ?: return@runCatching emptyList()
        @Suppress("UNUSED_VARIABLE")
        val adapter = mgr.adapterState()
        emptyList()
    }
}
