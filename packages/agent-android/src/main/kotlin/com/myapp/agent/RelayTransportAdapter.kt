package com.myapp.agent

import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import java.util.concurrent.TimeUnit

/**
 * Relay transport (ADR-5, I13). The relay is a blind forwarder: this adapter
 * only sends ciphertext; the server terminates the TLS layer.
 */
class RelayTransportAdapter(
    private val relayBaseUrl: String,
    private val bearerToken: String,
) {
    private val http = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS)
        .build()

    fun postCiphertext(path: String, body: ByteArray): Result<ByteArray> = runCatching {
        val req = Request.Builder()
            .url("$relayBaseUrl$path")
            .header("Authorization", "Bearer $bearerToken")
            .header("Content-Type", "application/octet-stream")
            .post(body.toRequestBody(null))
            .build()
        http.newCall(req).execute().use { resp ->
            if (!resp.isSuccessful) error("relay HTTP ${resp.code}")
            resp.body?.bytes() ?: ByteArray(0)
        }
    }
}
