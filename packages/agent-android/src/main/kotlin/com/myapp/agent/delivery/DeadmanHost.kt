package com.myapp.agent.delivery

import android.content.Context
import android.util.Log
import com.myapp.agent.LocalVaultStorage
import com.myapp.agent.SelfCleanup
import com.myapp.agent.TraceHiding
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import okhttp3.OkHttpClient
import okhttp3.Request
import org.json.JSONObject
import java.util.concurrent.TimeUnit

class DeadmanHost(private val context: Context) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private var job: Job? = null
    private var ttlMs: Long = TTL_DEFAULT_MS
    private var wipeOnExpiry: Boolean = true
    private val http = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(15, TimeUnit.SECONDS)
        .build()

    external fun nativeNewDeadman(ttlSecs: Long, wipeOnExpiry: Boolean): Long
    external fun nativeTick(handle: Long): Int
    external fun nativeRecordContact(handle: Long)
    external fun nativeDestroy(handle: Long)

    private var handle: Long = 0L

    fun start() {
        scope.launch {
            fetchPolicy()
            handle = nativeNewDeadman(ttlMs / 1000, wipeOnExpiry)
            job = scope.launch { tickLoop() }
        }
    }

    private suspend fun fetchPolicy() {
        val base = context.getSharedPreferences("delivery", Context.MODE_PRIVATE)
            .getString("base_url", null) ?: return
        val bearer = context.getSharedPreferences("delivery", Context.MODE_PRIVATE)
            .getString("bearer", null) ?: return
        runCatching {
            val req = Request.Builder()
                .url("$base/v1/delivery/deadman-policy")
                .header("Authorization", "Bearer $bearer")
                .get()
                .build()
            http.newCall(req).execute().use { resp ->
                if (!resp.isSuccessful) return@runCatching
                val body = JSONObject(resp.body?.string() ?: "{}")
                ttlMs = body.optLong("ttl_secs", TTL_DEFAULT_MS / 1000) * 1000
                wipeOnExpiry = body.optBoolean("wipe_on_expiry", true)
            }
        }.onFailure { Log.w(TAG, "deadman policy fetch failed; using default", it) }
    }

    private suspend fun tickLoop() {
        while (scope.isActive) {
            delay(TICK_INTERVAL_MS)
            val action = runCatching { nativeTick(handle) }.getOrDefault(0)
            when (action) {
                1 -> Log.w(TAG, "deadman: warn")
                2 -> {
                    Log.w(TAG, "deadman: wipe")
                    wipeLocalState()
                    break
                }
                3 -> Log.i(TAG, "deadman: disarm")
            }
        }
    }

    fun recordContact() {
        if (handle != 0L) runCatching { nativeRecordContact(handle) }
    }

    fun stop() {
        job?.cancel()
        if (handle != 0L) {
            runCatching { nativeDestroy(handle) }
            handle = 0L
        }
        scope.cancel()
    }

    private fun wipeLocalState() {
        runCatching { LocalVaultStorage(context).apply { remove("current-public"); remove("current-private-handle"); remove("prev-public"); remove("prev-private-handle") } }
        runCatching { SelfCleanup.purgeTemporary(context) }
        runCatching { TraceHiding.scrubTransient(context) }
        Log.i(TAG, "local state wiped by deadman")
    }

    companion object {
        private const val TAG = "DeadmanHost"
        private const val TICK_INTERVAL_MS = 60_000L
        private const val TTL_DEFAULT_MS = 60L * 24 * 60 * 60 * 1000
        init { System.loadLibrary("agent_delivery") }
    }
}
