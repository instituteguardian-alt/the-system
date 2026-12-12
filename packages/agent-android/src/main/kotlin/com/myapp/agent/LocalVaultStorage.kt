package com.myapp.agent

import android.content.Context
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey

/**
 * Non-exportable on-device storage for the endpoint's signing key material
 * and any sensitive token. Uses Android Keystore-backed MasterKey (StrongBox
 * when available) so the key is never extractable.
 */
class LocalVaultStorage(context: Context) {
    private val prefs = run {
        val key = MasterKey.Builder(context)
            .setKeyScheme(MasterKey.KeyScheme.AES256_GCM)
            .setRequestStrongBoxBacked(true)
            .build()
        EncryptedSharedPreferences.create(
            context,
            "agent-vault",
            key,
            EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
            EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM,
        )
    }

    fun putSecret(key: String, value: String) { prefs.edit().putString(key, value).apply() }
    fun getSecret(key: String): String? = prefs.getString(key, null)
    fun remove(key: String) { prefs.edit().remove(key).apply() }
}
