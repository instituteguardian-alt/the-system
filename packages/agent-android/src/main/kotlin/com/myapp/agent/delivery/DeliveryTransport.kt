package com.myapp.agent.delivery

import android.content.Context
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.TimeUnit

/**
 * Talks to services/ingestion-api's delivery endpoints. All calls are
 * authenticated with the endpoint's bearer token (kept in LocalVaultStorage).
 *
 * The transport never decides whether an action is allowed; that is the
 * server's job. It only moves bytes.
 */
class DeliveryTransport(private val context: Context) {
    private val http = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS)
        .build()

    private val baseUrl: String
        get() = (context.getSharedPreferences("delivery", Context.MODE_PRIVATE)
            .getString("base_url", null)) ?: error("delivery base_url not set")

    private val bearer: String
        get() = (context.getSharedPreferences("delivery", Context.MODE_PRIVATE)
            .getString("bearer", null)) ?: error("delivery bearer not set")

    suspend fun fetchRegistry(): JSONArray = withContext(Dispatchers.IO) {
        val req = Request.Builder()
            .url("$baseUrl/v1/delivery/registry")
            .header("Authorization", "Bearer $bearer")
            .get()
            .build()
        http.newCall(req).execute().use { resp ->
            if (!resp.isSuccessful) error("registry HTTP ${resp.code}")
            val body = resp.body?.string() ?: "[]"
            JSONArray(body)
        }
    }

    suspend fun fetchPendingIntents(): List<JSONObject> = withContext(Dispatchers.IO) {
        val req = Request.Builder()
            .url("$baseUrl/v1/delivery/intents?state=planned")
            .header("Authorization", "Bearer $bearer")
            .get()
            .build()
        http.newCall(req).execute().use { resp ->
            if (!resp.isSuccessful) return@withContext emptyList()
            val body = JSONObject(resp.body?.string() ?: "{}")
            val arr = body.optJSONArray("intents") ?: JSONArray()
            (0 until arr.length()).map { arr.getJSONObject(it) }
        }
    }

    suspend fun postC2(taxonomy: String, stage: String, code: Int, reason: String) {
        withContext(Dispatchers.IO) {
            val payload = JSONObject()
                .put("taxonomy", taxonomy)
                .put("stage", stage)
                .put("failure_code", code)
                .put("failure_reason", reason)
            val req = Request.Builder()
                .url("$baseUrl/v1/delivery/c2")
                .header("Authorization", "Bearer $bearer")
                .header("Content-Type", "application/json")
                .post(payload.toString().toRequestBody("application/json".toMediaType()))
                .build()
            runCatching { http.newCall(req).execute().close() }
        }
    }

    suspend fun reportIntentSucceeded(intentId: String) {
        withContext(Dispatchers.IO) {
            val payload = JSONObject().put("state", "succeeded")
            val req = Request.Builder()
                .url("$baseUrl/v1/delivery/intents/$intentId")
                .header("Authorization", "Bearer $bearer")
                .header("Content-Type", "application/json")
                .patch(payload.toString().toRequestBody("application/json".toMediaType()))
                .build()
            runCatching { http.newCall(req).execute().close() }
        }
    }

    companion object {
        fun configure(context: Context, baseUrl: String, bearer: String) {
            context.getSharedPreferences("delivery", Context.MODE_PRIVATE)
                .edit()
                .putString("base_url", baseUrl)
                .putString("bearer", bearer)
                .apply()
        }
    }
}
