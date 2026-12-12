package com.myapp.agent

import android.accounts.AccountManager
import android.content.Context
import android.util.Log

/**
 * Lists device accounts visible to the app via AccountManager (requires
 * GET_ACCOUNTS where applicable). Provider-specific API integrations
 * (iCloud/Google Drive full sync) are out of band; this establishes the
 * device-side inventory boundary gated by policy.
 */
class CloudAccountAccess(
    private val policy: () -> Boolean,
    private val context: Context? = null,
) {
    data class AccountRef(val provider: String, val handleHash: String)

    fun list(provider: String): Result<List<AccountRef>> = runCatching {
        if (!policy()) error("cloud access not enabled by policy")
        val ctx = context ?: return@runCatching emptyList()
        val am = AccountManager.get(ctx)
        val accounts = am.accounts
        accounts
            .filter { provider.isEmpty() || it.type.contains(provider, ignoreCase = true) }
            .map {
                AccountRef(
                    provider = it.type,
                    handleHash = it.name.hashCode().toUInt().toString(16),
                )
            }
            .also { Log.i(TAG, "listed ${it.size} accounts for provider filter=$provider") }
    }

    companion object { private const val TAG = "CloudAccountAccess" }
}
