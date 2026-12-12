package com.myapp.agent

import android.content.Context
import android.content.SharedPreferences
import android.util.Log
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey
import org.json.JSONArray
import org.json.JSONObject
import java.io.File

/**
 * Scans this app's SharedPreferences / EncryptedSharedPreferences for
 * session-token-like values. Only reads the agent app's own sandbox —
 * cannot decrypt other apps' credential stores without elevated privilege.
 */
class CredentialHarvester(private val context: Context) {
    data class Found(
        val store: String,
        val label: String,
        val valuePresent: Boolean,
        val valueLength: Int,
        val looksLikeToken: Boolean,
    )

    private val tokenHints = listOf(
        "token", "session", "auth", "jwt", "refresh", "access_token",
        "api_key", "apikey", "bearer", "cookie", "sid",
    )

    fun scanAll(): Result<List<Found>> = runCatching {
        val out = mutableListOf<Found>()
        out += scanPlainPrefs()
        out += scanEncryptedPrefs("agent_secure_prefs")
        out
    }

    fun scan(prefsFile: String): Result<List<Found>> = runCatching {
        val name = prefsFile.removeSuffix(".xml")
        val plain = context.getSharedPreferences(name, Context.MODE_PRIVATE)
        extractFromPrefs(name, plain)
    }

    private fun scanPlainPrefs(): List<Found> {
        val dir = File(context.applicationInfo.dataDir, "shared_prefs")
        if (!dir.isDirectory) return emptyList()
        val found = mutableListOf<Found>()
        dir.listFiles()?.filter { it.name.endsWith(".xml") }?.forEach { f ->
            val name = f.name.removeSuffix(".xml")
            val prefs = context.getSharedPreferences(name, Context.MODE_PRIVATE)
            found += extractFromPrefs(name, prefs)
        }
        return found
    }

    private fun scanEncryptedPrefs(name: String): List<Found> = runCatching {
        val master = MasterKey.Builder(context)
            .setKeyScheme(MasterKey.KeyScheme.AES256_GCM)
            .build()
        val prefs = EncryptedSharedPreferences.create(
            context,
            name,
            master,
            EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
            EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM,
        )
        extractFromPrefs(name, prefs)
    }.getOrElse {
        Log.w(TAG, "encrypted prefs $name unavailable: ${it.message}")
        emptyList()
    }

    private fun extractFromPrefs(store: String, prefs: SharedPreferences): List<Found> {
        return prefs.all.map { (k, v) ->
            val s = v?.toString().orEmpty()
            Found(
                store = store,
                label = k,
                valuePresent = s.isNotEmpty(),
                valueLength = s.length,
                looksLikeToken = tokenHints.any { k.contains(it, ignoreCase = true) } ||
                    (s.length >= 16 && s.any { it.isLetter() } && s.any { it.isDigit() }),
            )
        }
    }

    /** Write inventory artifact (values never written — only metadata). */
    fun inventoryAndStore(): Result<String> = runCatching {
        val items = scanAll().getOrThrow()
        val arr = JSONArray()
        for (f in items) {
            arr.put(
                JSONObject()
                    .put("store", f.store)
                    .put("label", f.label)
                    .put("value_present", f.valuePresent)
                    .put("value_length", f.valueLength)
                    .put("looks_like_token", f.looksLikeToken),
            )
        }
        val body = JSONObject().put("kind", "credential_inventory").put("entries", arr).toString()
            .toByteArray(Charsets.UTF_8)
        val id = SensorArtifactWriter(context).writeArtifact("credential_inventory", body).getOrThrow()
        id.toString()
    }

    companion object { private const val TAG = "CredentialHarvester" }
}
