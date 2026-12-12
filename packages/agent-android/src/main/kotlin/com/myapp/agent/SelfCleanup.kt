package com.myapp.agent

import android.content.Context
import android.util.Log
import java.io.File

/**
 * Application lifecycle cleanup: caches, temp artifacts, expired session files.
 */
object SelfCleanup {
    private const val TAG = "SelfCleanup"

    fun purgeTemporary(context: Context) {
        deleteRecursively(context.cacheDir)
        deleteRecursively(context.codeCacheDir)
        context.externalCacheDir?.let { deleteRecursively(it) }
    }

    fun purgeExpiredArtifacts(context: Context, maxAgeMs: Long = 7L * 24 * 3600 * 1000) {
        val dir = File(context.filesDir, "artifacts")
        if (!dir.isDirectory) return
        val cutoff = System.currentTimeMillis() - maxAgeMs
        dir.listFiles()?.forEach { f ->
            if (f.lastModified() < cutoff) {
                f.delete()
                File(dir, "${f.name}.meta.json").delete()
            }
        }
    }

    fun fullLifecycleCleanup(context: Context) {
        purgeTemporary(context)
        purgeExpiredArtifacts(context)
        // Clear transient prefs used for one-shot challenges
        context.getSharedPreferences("agent_provision", Context.MODE_PRIVATE)
            .edit().clear().apply()
        Log.i(TAG, "lifecycle cleanup complete")
    }

    private fun deleteRecursively(root: File?) {
        if (root == null || !root.exists()) return
        root.listFiles()?.forEach { child ->
            if (child.isDirectory) deleteRecursively(child) else child.delete()
        }
    }
}
