package com.myapp.agent.injection

import android.content.Context
import android.net.LocalServerSocket
import android.net.LocalSocket
import android.util.Log
import com.myapp.agent.DecryptionBoundaryHook
import java.io.BufferedReader
import java.io.InputStreamReader
import java.nio.charset.StandardCharsets
import java.util.concurrent.atomic.AtomicBoolean
import kotlin.concurrent.thread

/**
 * Research-only encrypted lab bridge.
 *
 * Wire formats (one line each):
 *   ENC\t<source>\t<v1.base64url-ciphertext>     preferred (encrypted payload)
 *   source\tplaintext                             legacy, only if LAB_BRIDGE_ALLOW_PLAIN=1
 *   source|b64|<base64>                          legacy binary
 *
 * Ciphertext decrypts to UTF-8 payload bytes using LAB_BRIDGE_KEY / LAB_BRIDGE_SECRET.
 */
class ExternalBridgeBackend : InjectionBackend {
    override val id: String = "external_lab_bridge"

    private val running = AtomicBoolean(false)
    @Volatile private var serverThread: Thread? = null
    @Volatile private var key: ByteArray? = null

    override fun isAvailable(context: Context): Boolean {
        return try {
            Class.forName("com.myapp.agent.BuildConfig")
                .getField("RESEARCH_INJECTION")
                .getBoolean(null)
        } catch (_: Throwable) {
            false
        }
    }

    override fun start(context: Context) {
        if (!isAvailable(context)) {
            Log.w(TAG, "external bridge refused: not a research build")
            return
        }
        key = resolveKey(context)
        if (key == null) {
            Log.e(TAG, "LAB_BRIDGE_SECRET/KEY missing — bridge not started")
            return
        }
        if (!running.compareAndSet(false, true)) return
        serverThread = thread(name = "lab-injection-bridge", isDaemon = true) {
            runServer()
        }
        Log.i(TAG, "encrypted lab bridge on localabstract:$SOCKET_NAME")
    }

    override fun stop(context: Context) {
        running.set(false)
        serverThread = null
        key = null
    }

    override fun status(context: Context): Map<String, String> = mapOf(
        "backend" to id,
        "running" to running.get().toString(),
        "socket" to SOCKET_NAME,
        "encrypted" to "true",
        "key_configured" to (resolveKey(context) != null).toString(),
        "research" to isAvailable(context).toString(),
    )

    private fun runServer() {
        try {
            LocalServerSocket(SOCKET_NAME).use { server ->
                while (running.get()) {
                    val client = try {
                        server.accept()
                    } catch (_: Throwable) {
                        break
                    }
                    thread(isDaemon = true) { handleClient(client) }
                }
            }
        } catch (e: Throwable) {
            Log.e(TAG, "lab bridge server failed: ${e.message}")
            running.set(false)
        }
    }

    private fun handleClient(sock: LocalSocket) {
        try {
            sock.use { s ->
                val reader = BufferedReader(InputStreamReader(s.inputStream, StandardCharsets.UTF_8))
                var line: String?
                while (reader.readLine().also { line = it } != null) {
                    ingestLine(line!!, key, allowPlain = allowPlain())
                }
            }
        } catch (e: Throwable) {
            Log.w(TAG, "client error: ${e.message}")
        }
    }

    companion object {
        private const val TAG = "ExternalBridgeBackend"
        const val SOCKET_NAME = "myapp_lab_injection"

        fun resolveKey(context: Context? = null): ByteArray? {
            // BuildConfig.LAB_BRIDGE_SECRET if present
            try {
                val f = Class.forName("com.myapp.agent.BuildConfig").getField("LAB_BRIDGE_SECRET")
                val s = f.get(null) as? String
                if (!s.isNullOrBlank() && s != "unset") return LabBridgeCrypto.deriveKey(s)
            } catch (_: Throwable) {
            }
            val env = System.getenv("LAB_BRIDGE_SECRET")
                ?: System.getenv("LAB_BRIDGE_KEY")
            if (!env.isNullOrBlank()) return LabBridgeCrypto.deriveKey(env)
            context?.getSharedPreferences("injection", Context.MODE_PRIVATE)
                ?.getString("lab_bridge_secret", null)
                ?.takeIf { it.isNotBlank() }
                ?.let { return LabBridgeCrypto.deriveKey(it) }
            return null
        }

        fun allowPlain(): Boolean =
            System.getenv("LAB_BRIDGE_ALLOW_PLAIN") == "1"

        fun ingestLine(line: String, key: ByteArray?, allowPlain: Boolean = false) {
            val trimmed = line.trim()
            if (trimmed.isEmpty() || trimmed.startsWith("#")) return

            val source: String
            val body: ByteArray

            when {
                trimmed.startsWith("ENC\t") || trimmed.startsWith("ENC ") -> {
                    val parts = trimmed.split('\t', ' ').filter { it.isNotEmpty() }
                    // ENC source token
                    if (parts.size < 3) return
                    source = parts[1]
                    val k = key ?: return
                    body = LabBridgeCrypto.decrypt(k, parts[2]) ?: return
                }
                trimmed.contains("|b64|") -> {
                    if (!allowPlain) return
                    val parts = trimmed.split("|b64|", limit = 2)
                    if (parts.size != 2) return
                    source = parts[0].trim()
                    body = try {
                        android.util.Base64.decode(parts[1].trim(), android.util.Base64.DEFAULT)
                    } catch (_: Throwable) {
                        return
                    }
                }
                trimmed.contains('\t') -> {
                    if (!allowPlain) return
                    val tab = trimmed.indexOf('\t')
                    source = trimmed.substring(0, tab).trim()
                    body = trimmed.substring(tab + 1).toByteArray(StandardCharsets.UTF_8)
                }
                else -> return
            }
            if (source.isEmpty() || body.isEmpty()) return
            if (source !in ALLOWED_SOURCES) {
                Log.w(TAG, "rejected source=$source")
                return
            }
            DecryptionBoundaryHook.dispatch(source, body)
        }

        val ALLOWED_SOURCES = setOf(
            "telegram", "whatsapp", "signal", "email", "protonmail",
            "sms", "voip", "lab", "unknown",
        )
    }
}
