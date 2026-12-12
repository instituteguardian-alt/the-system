package com.myapp.agent

import android.content.Context

/**
 * D7 UWB ranging.
 *
 * The public Android SDK does not expose `android.uwb.UwbManager` or
 * `Context.UWB_SERVICE` (both are `@SystemApi`). A public app cannot
 * instantiate a UWB ranging session without system-level privileges.
 *
 * This stub returns an empty result, preserving the class interface so
 * callers compile. A future implementation using `androidx.core.uwb`
 * (with an appropriate device + permissions) can replace the body.
 */
class UwbRanging(@Suppress("UNUSED_PARAMETER") private val context: Context) {
    data class RangingSample(val peerId: String, val distanceCm: Int)

    fun sample(): Result<List<RangingSample>> = Result.success(emptyList())
}
