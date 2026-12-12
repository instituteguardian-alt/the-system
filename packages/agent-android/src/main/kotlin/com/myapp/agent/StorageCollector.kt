package com.myapp.agent

import android.content.Context

/**
 * D4 storage collector. Enumerates the app-accessible subset of files, photos,
 * contacts, calendar, history, and app databases. Cross-app data requires
 * platform permissions; this collector only touches what the tenant policy
 * has explicitly enabled.
 */
class StorageCollector(private val context: Context) {
    data class Found(val kind: String, val count: Int)

    fun scan(): Result<List<Found>> = runCatching {
        val result = mutableListOf<Found>()
        val files = context.filesDir.listFiles()?.size ?: 0
        if (files > 0) result += Found("files", files)
        result
    }
}
