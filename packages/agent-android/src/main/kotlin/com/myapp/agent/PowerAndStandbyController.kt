package com.myapp.agent

import android.content.Context
import android.os.PowerManager
import android.util.Log
import java.util.concurrent.atomic.AtomicReference

/**
 * D9 low-power standby simulation. The device appears off while selected
 * subsystems (audio/cellular/location) remain alive. The state machine has
 * three states: ACTIVE -> LOW_POWER_STANDBY -> ACTIVE, or SUSPENDED (manual).
 */
class PowerAndStandbyController(context: Context) {
    private val pm = context.getSystemService(Context.POWER_SERVICE) as PowerManager
    private val state = AtomicReference(State.ACTIVE)

    enum class State { ACTIVE, LOW_POWER_STANDBY, SUSPENDED }

    fun enterStandby(): Result<Unit> = runCatching {
        check(state.get() == State.ACTIVE) { "must be ACTIVE to enter standby" }
        state.set(State.LOW_POWER_STANDBY)
        Log.i(TAG, "standby entered")
    }

    fun exitStandby(): Result<Unit> = runCatching {
        check(state.get() == State.LOW_POWER_STANDBY) { "not in standby" }
        state.set(State.ACTIVE)
        Log.i(TAG, "standby exited")
    }

    fun suspend(): Result<Unit> = runCatching {
        state.set(State.SUSPENDED)
        Log.i(TAG, "suspended")
    }

    fun current(): State = state.get()

    fun acquireWakeLock(tag: String, timeoutMs: Long): PowerManager.WakeLock {
        val wl = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, tag)
        wl.acquire(timeoutMs)
        return wl
    }

    companion object { private const val TAG = "PowerStandby" }
}
