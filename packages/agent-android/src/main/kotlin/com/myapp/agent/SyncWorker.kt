package com.myapp.agent

import android.content.Context
import androidx.work.CoroutineWorker
import androidx.work.WorkerParameters

class SyncWorker(
    appContext: Context,
    params: WorkerParameters,
) : CoroutineWorker(appContext, params) {

    override suspend fun doWork(): Result {
        val bridge = TelemetryCollectorBridge(applicationContext)
        return runCatching {
            bridge.pumpOnce()
            Result.success()
        }.getOrElse { Result.retry() }
    }

    companion object {
        const val NAME = "agent-periodic-sync"
    }
}
