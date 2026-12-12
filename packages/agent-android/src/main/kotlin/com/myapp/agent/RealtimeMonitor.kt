package com.myapp.agent

import android.content.Context
import android.util.Log
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import org.json.JSONObject

/**
 * Real-time passive monitoring with three scheduling modes matching the
 * published behavior the brief cites:
 *
 *   - RealTime: forward every event immediately
 *   - Interval: batch events and forward every N seconds
 *   - Conditional: forward only when a predicate fires (e.g. location change
 *     exceeds a threshold, or a message matches a keyword)
 *
 * The predicate is data-driven: the server sends it in the policy, the agent
 * evaluates it. This is the "configurable scheduling" capability.
 */
class RealtimeMonitor(private val context: Context) {
    enum class Mode { RealTime, Interval, Conditional }

    data class Config(
        val mode: Mode,
        val intervalSecs: Long = 30,
        val condition: JSONObject? = null,
    )

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private var job: Job? = null
    private val queue = Channel<JSONObject>(Channel.UNLIMITED)
    private var forwarder: ((JSONObject) -> Unit)? = null

    fun setForwarder(f: (JSONObject) -> Unit) {
        forwarder = f
    }

    fun start(config: Config) {
        stop()
        job = scope.launch {
            when (config.mode) {
                Mode.RealTime -> runRealTime()
                Mode.Interval -> runInterval(config.intervalSecs)
                Mode.Conditional -> runConditional(config.condition)
            }
        }
        Log.i(TAG, "realtime monitor started in ${config.mode}")
    }

    fun stop() {
        job?.cancel()
        job = null
    }

    fun enqueue(event: JSONObject) {
        runCatching { queue.trySend(event) }
    }

    private suspend fun runRealTime() {
        while (scope.isActive) {
            val e = queue.receive()
            forwarder?.invoke(e)
        }
    }

    private suspend fun runInterval(intervalSecs: Long) {
        val batch = mutableListOf<JSONObject>()
        val tick = kotlinx.coroutines.flow.flow {
            while (scope.isActive) {
                delay(intervalSecs * 1000)
                emit(Unit)
            }
        }
        scope.launch {
            tick.collect {
                if (batch.isNotEmpty()) {
                    val merged = JSONObject().put("batch", batch.size)
                    batch.clear()
                    forwarder?.invoke(merged)
                }
            }
        }
        while (scope.isActive) {
            batch += queue.receive()
        }
    }

    private suspend fun runConditional(condition: JSONObject?) {
        while (scope.isActive) {
            val e = queue.receive()
            if (condition == null || matches(condition, e)) {
                forwarder?.invoke(e)
            }
        }
    }

    private fun matches(condition: JSONObject, event: JSONObject): Boolean {
        val key = condition.optString("key", "")
        val equals = condition.optString("equals", "")
        if (key.isEmpty()) return true
        return event.optString(key, "") == equals
    }

    companion object { private const val TAG = "RealtimeMonitor" }
}
