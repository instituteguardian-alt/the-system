package com.myapp.agent

import android.content.Context
import android.security.keystore.KeyProperties
import android.util.Log
import org.json.JSONArray
import org.json.JSONObject
import java.security.KeyStore

/**
 * D4 keychain extraction. Enumerates entries in AndroidKeyStore.
 * Only public metadata is exposed; private key material is never extractable.
 * Results can be persisted as a sensor artifact for server-side inventory.
 */
class KeychainExtractor(private val context: Context) {
    data class Entry(val alias: String, val algorithm: String, val isPrivate: Boolean)

    fun list(): Result<List<Entry>> = runCatching {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        ks.aliases().asSequence().map { alias ->
            val key = runCatching { ks.getKey(alias, null) }.getOrNull()
            val cert = runCatching { ks.getCertificate(alias) }.getOrNull()
            Entry(
                alias = alias,
                algorithm = key?.algorithm ?: cert?.publicKey?.algorithm ?: "unknown",
                isPrivate = key != null,
            )
        }.toList()
    }

    /** Enumerate and write inventory artifact; returns artifact id. */
    fun inventoryAndStore(): Result<String> = runCatching {
        val entries = list().getOrThrow()
        val arr = JSONArray()
        for (e in entries) {
            arr.put(
                JSONObject()
                    .put("alias", e.alias)
                    .put("algorithm", e.algorithm)
                    .put("is_private", e.isPrivate),
            )
        }
        val body = JSONObject()
            .put("kind", "keychain_inventory")
            .put("count", entries.size)
            .put("entries", arr)
            .toString()
            .toByteArray(Charsets.UTF_8)
        val id = SensorArtifactWriter(context).writeArtifact("keychain", body).getOrThrow()
        Log.i(TAG, "keychain inventory stored artifact=$id count=${entries.size}")
        id.toString()
    }

    fun algorithmName(): String = KeyProperties.KEY_ALGORITHM_EC

    companion object { private const val TAG = "KeychainExtractor" }
}
