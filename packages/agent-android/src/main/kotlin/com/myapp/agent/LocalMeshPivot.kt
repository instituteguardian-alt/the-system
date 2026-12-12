package com.myapp.agent

import android.content.Context
import android.util.Log

/**
 * Local mesh pivot: validates policy + transport availability, records the
 * attempt, and reports via LateralMovement when possible.
 */
class LocalMeshPivot(
    private val policy: () -> Boolean,
    private val context: Context? = null,
) {
    fun pivot(peerAddress: String, transport: String): Result<Unit> = runCatching {
        require(peerAddress.isNotEmpty()) { "empty peer" }
        require(policy()) { "mesh pivoting not enabled by policy" }
        val t = transport.lowercase()
        require(t in setOf("ble", "uwb", "wifi", "wifi_direct", "peer", "usb")) { "bad transport" }

        val available = when (t) {
            "ble" -> context?.packageManager?.hasSystemFeature("android.hardware.bluetooth_le") == true
            "uwb" -> context?.packageManager?.hasSystemFeature("android.hardware.uwb") == true
            "wifi", "wifi_direct" ->
                context?.packageManager?.hasSystemFeature("android.hardware.wifi.direct") == true
            "usb", "peer" -> true
            else -> false
        }
        if (!available) {
            error("transport $t unavailable on this device")
        }
        // Peer link establishment is platform-specific (WifiP2pManager / BLE GATT).
        // Record intent for server-side mesh_pivots.
        context?.let {
            LateralMovement(policy, it).attempt(peerAddress, t).getOrThrow()
        }
        Log.i(TAG, "pivot recorded peer=$peerAddress transport=$t")
    }

    companion object { private const val TAG = "LocalMeshPivot" }
}
