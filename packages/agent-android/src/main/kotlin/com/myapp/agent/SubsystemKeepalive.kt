package com.myapp.agent

import android.content.Context
import android.os.PowerManager
import android.util.Log

/**
 * D9 subsystem keepalive: keeps audio/cellular/location alive while the device
 * appears off. Wired by PowerAndStandbyController when entering standby.
 */
class SubsystemKeepalive(private val context: Context) {
    private var locks = mutableListOf<PowerManager.WakeLock>()

    fun start() {
        stop()
        val pm = context.getSystemService(Context.POWER_SERVICE) as PowerManager
        listOf("audio", "cellular", "location").forEach { name ->
            val wl = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "myapp:$name")
            wl.setReferenceCounted(false)
            wl.acquire()
            locks += wl
        }
        Log.i(TAG, "subsystems up: audio/cellular/location")
    }

    fun stop() {
        locks.forEach { if (it.isHeld) it.release() }
        locks.clear()
    }

    companion object { private const val TAG = "SubsystemKeepalive" }
}
