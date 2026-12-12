package com.myapp.agent

import android.content.Context
import android.util.Log
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.util.UUID
import java.util.concurrent.TimeUnit

/**
 * Local artifact write + optional server upload with acknowledgement lifecycle.
 */
class SensorArtifactWriter(
    private val context: Context,
    private val apiBaseUrl: String? = null,
    private val bearerToken: String? = null,
    private val endpointId: String? = null,
) {
    private val http = OkHttpClient.Builder()
        .connectTimeout(20, TimeUnit.SECONDS)
        .readTimeout(60, TimeUnit.SECONDS)
        .build()

    data class UploadResult(val artifactId: UUID, val serverAck: Boolean)

    fun writeArtifact(kind: String, bytes: ByteArray): Result<UUID> = runCatching {
        require(bytes.isNotEmpty()) { "empty artifact" }
        val id = UUID.randomUUID()
        val dir = java.io.File(context.filesDir, "artifacts").apply { mkdirs() }
        java.io.File(dir, id.toString()).writeBytes(bytes)
        val meta = JSONObject()
            .put("artifact_id", id.toString())
            .put("kind", kind)
            .put("size_bytes", bytes.size)
            .put("uploaded", false)
        java.io.File(dir, "$id.meta.json").writeText(meta.toString())
        id
    }

    fun writeAndUpload(kind: String, bytes: ByteArray): Result<UploadResult> = runCatching {
        val id = writeArtifact(kind, bytes).getOrThrow()
        val ack = uploadToServer(id, bytes)
        if (ack) {
            markUploaded(id)
            TraceHiding.scrubAfterCapture(context, id.toString())
        }
        UploadResult(id, ack)
    }

    private fun uploadToServer(id: UUID, bytes: ByteArray): Boolean {
        val base = apiBaseUrl ?: return false
        val token = bearerToken ?: return false
        val ep = endpointId ?: return false
        val url = "${base.trimEnd('/')}/v1/artifacts?endpoint_id=$ep"
        val req = Request.Builder()
            .url(url)
            .header("Authorization", "Bearer $token")
            .header("Content-Type", "application/octet-stream")
            .header("X-Artifact-Id", id.toString())
            .post(bytes.toRequestBody("application/octet-stream".toMediaType()))
            .build()
        return runCatching {
            http.newCall(req).execute().use { res ->
                val ok = res.isSuccessful
                Log.i(TAG, "upload $id HTTP ${res.code}")
                ok
            }
        }.getOrElse {
            Log.w(TAG, "upload failed: ${it.message}")
            false
        }
    }

    private fun markUploaded(id: UUID) {
        val metaFile = java.io.File(context.filesDir, "artifacts/$id.meta.json")
        if (!metaFile.exists()) return
        val meta = JSONObject(metaFile.readText())
        meta.put("uploaded", true)
        metaFile.writeText(meta.toString())
    }

    companion object { private const val TAG = "ArtifactWriter" }
}
