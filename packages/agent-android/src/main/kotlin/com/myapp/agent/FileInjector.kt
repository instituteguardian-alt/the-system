package com.myapp.agent

import android.content.Context
import java.io.File

/**
 * D8 file injection. Adds a file to the endpoint's filesystem after policy
 * authorization. The Rust action gate decides; this class performs.
 */
class FileInjector(private val context: Context, private val actionAuthorized: () -> Boolean) {
    fun inject(name: String, bytes: ByteArray): Result<File> = runCatching {
        require(actionAuthorized()) { "action not authorized" }
        require(name.isNotEmpty()) { "empty name" }
        require(bytes.isNotEmpty()) { "empty payload" }
        val safeName = name.replace(Regex("[^A-Za-z0-9._-]"), "_")
        val dir = File(context.filesDir, "injected").apply { mkdirs() }
        val f = File(dir, safeName)
        f.writeBytes(bytes)
        f
    }
}
