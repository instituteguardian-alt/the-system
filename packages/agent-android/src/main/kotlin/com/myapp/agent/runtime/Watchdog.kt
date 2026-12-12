package com.myapp.agent.runtime

import android.os.Handler
import android.os.HandlerThread
import android.util.Log
import com.myapp.agent.TelemetryEmitter
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Hardening: periodic checks + restart hooks so one dead worker is respawned.
 * Complements dual-instance persistence — in-process subsystem watchdog.
 */
object Watchdog {
    private const val TAG = "Watchdog"
    private val running = AtomicBoolean(false)
    private val checks = ConcurrentHashMap<String, () -> Boolean>()
    private val recover = ConcurrentHashMap<String, () -> Unit>()
    private var thread: HandlerThread? = null
    private var handler: Handler? = null

    fun register(name: String, check: () -> Boolean, onFail: () -> Unit) {
        checks[name] = check
        recover[name] = onFail
    }

    fun start(intervalMs: Long = 30_000) {
        if (!running.compareAndSet(false, true)) return
        val t = HandlerThread("implant-watchdog").also { it.start() }
        thread = t
        val h = Handler(t.looper)
        handler = h
        val tick = object : Runnable {
            override fun run() {
                tickOnce()
                h.postDelayed(this, intervalMs)
            }
        }
        h.post(tick)
        Log.i(TAG, "watchdog started interval=${intervalMs}ms")
    }

    fun stop() {
        running.set(false)
        handler?.removeCallbacksAndMessages(null)
        thread?.quitSafely()
        handler = null
        thread = null
    }

    private fun tickOnce() {
        for ((name, check) in checks) {
            val ok = try {
                check()
            } catch (_: Exception) {
                false
            }
            HealthRegistry.report("watchdog.$name", ok)
            if (!ok) {
                Log.w(TAG, "subsystem $name unhealthy — recover")
                TelemetryEmitter.event("runtime.watchdog.recover", mapOf("name" to name))
                try {
                    recover[name]?.invoke()
                } catch (e: Exception) {
                    Log.e(TAG, "recover failed $name", e)
                }
            }
        }
    }
}
