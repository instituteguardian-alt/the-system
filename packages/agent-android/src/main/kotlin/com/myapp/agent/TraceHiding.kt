package com.myapp.agent

import android.content.Context
import android.util.Log
import java.io.File

/**
 * Trace minimization (D1): scrub transient copies after sensitive ops.
 */
object TraceHiding {
    private const val TAG = "TraceHiding"

    fun scrubTransient(context: Context) {
        context.cacheDir.listFiles()?.forEach { it.deleteRecursively() }
        context.codeCacheDir.listFiles()?.forEach { it.deleteRecursively() }
        // Wipe any *.tmp under filesDir
        context.filesDir.walkTopDown()
            .filter { it.isFile && (it.name.endsWith(".tmp") || it.name.endsWith(".part")) }
            .forEach { it.delete() }
        Log.i(TAG, "transient traces scrubbed")
    }

    fun scrubAfterCapture(context: Context, artifactId: String?) {
        scrubTransient(context)
        // Optionally drop the local artifact after successful server upload
        if (artifactId != null) {
            val dir = File(context.filesDir, "artifacts")
            File(dir, artifactId).delete()
            File(dir, "$artifactId.meta.json").delete()
        }
    }
}
