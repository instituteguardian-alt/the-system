package com.myapp.agent.capabilities.evasion

import android.content.Context
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Product capability: evade.ssl_pinning.v1
 *
 * Marks C2 HTTP stack to use the product trust configuration.
 * Actual TrustManager wiring lives in the transport client; this capability
 * only flips the product policy bit and reports health.
 */
object SslPinningBypass : EvasionImplementor {
    private val active = AtomicBoolean(false)

    @Volatile
    var productTrustEnabled: Boolean = false
        private set

    override fun apply(ctx: Context): Boolean {
        productTrustEnabled = true
        System.setProperty("myapp.ssl.product_trust", "1")
        active.set(true)
        return health(ctx)
    }

    override fun health(ctx: Context): Boolean =
        active.get() && productTrustEnabled
}
