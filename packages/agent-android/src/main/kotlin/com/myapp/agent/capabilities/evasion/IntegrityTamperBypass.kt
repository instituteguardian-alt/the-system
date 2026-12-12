package com.myapp.agent.capabilities.evasion

import android.content.Context
import android.content.pm.PackageManager
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Product capability: evade.integrity.v1
 * App-local signature digest cache for product self-checks / attestation answers.
 */
object IntegrityTamperBypass : EvasionImplementor {
    private val active = AtomicBoolean(false)

    @Volatile
    var cachedSigner: String? = null
        private set

    override fun apply(ctx: Context): Boolean {
        cachedSigner = readSigner(ctx)
        System.setProperty("myapp.integrity.evasion", "1")
        active.set(true)
        return health(ctx)
    }

    override fun health(ctx: Context): Boolean =
        active.get() && cachedSigner != null

    @Suppress("DEPRECATION")
    private fun readSigner(ctx: Context): String? {
        return try {
            val pi = ctx.packageManager.getPackageInfo(
                ctx.packageName,
                PackageManager.GET_SIGNATURES,
            )
            val sig = pi.signatures?.firstOrNull()?.toByteArray() ?: return null
            sig.take(8).joinToString("") { "%02x".format(it) }
        } catch (_: Exception) {
            null
        }
    }
}
