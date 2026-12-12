package com.myapp.agent

import android.content.Context
import android.os.Build
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import android.util.Log
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.Signature
import java.security.spec.ECGenParameterSpec
import java.util.concurrent.TimeUnit

/**
 * Android Key Attestation enrollment (ADR-1, I11).
 *
 * Generates a non-exportable EC key in Android Keystore with a server-supplied
 * challenge and returns the DER-encoded attestation cert chain. [enroll]
 * completes the full client→server verification path.
 */
class EnrollmentAttestation(
    private val context: Context,
    private val http: OkHttpClient = defaultClient(),
) {
    private val alias = "agent-attestation"

    fun createAttestationKey(challenge: ByteArray): Result<ByteArray> = runCatching {
        require(challenge.isNotEmpty()) { "empty challenge" }
        val kpg = KeyPairGenerator.getInstance(
            KeyProperties.KEY_ALGORITHM_EC, "AndroidKeyStore",
        )
        val spec = KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_SIGN)
            .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
            .setDigests(KeyProperties.DIGEST_SHA256)
            .setAttestationChallenge(challenge)
            .setUserAuthenticationRequired(false)
            .build()
        kpg.initialize(spec)
        kpg.generateKeyPair()

        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        val chain = ks.getCertificateChain(alias)
            ?: throw IllegalStateException("attestation chain missing")
        val out = StringBuilder()
        for (cert in chain) {
            out.append(Base64.encodeToString(cert.encoded, Base64.NO_WRAP))
            out.append('\n')
        }
        out.toString().toByteArray()
    }

    fun signWithAttestationKey(data: ByteArray): Result<ByteArray> = runCatching {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        val key = ks.getKey(alias, null) as java.security.PrivateKey
        val sig = Signature.getInstance("SHA256withECDSA")
        sig.initSign(key)
        sig.update(data)
        sig.sign()
    }

    fun deleteKey(): Result<Unit> = runCatching {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        ks.deleteEntry(alias)
        Log.i(TAG, "attestation key removed")
    }

    /**
     * Full enrollment against the ingestion API:
     * 1. POST /v1/enrollments/challenge → server nonce
     * 2. createAttestationKey(nonce)
     * 3. POST /v1/enrollments with chain + public key + challenge
     *
     * Server verification is performed by AndroidAttestationVerifier.
     */
    suspend fun enroll(
        baseUrl: String,
        tenantId: String,
    ): Result<EnrollmentResult> = withContext(Dispatchers.IO) {
        runCatching {
            require(baseUrl.isNotBlank() && tenantId.isNotBlank())

            val challengeB64 = requestChallenge(baseUrl, tenantId)
            val challenge = Base64.decode(challengeB64, Base64.DEFAULT)

            val chainBytes = createAttestationKey(challenge).getOrThrow()
            val attestation = chainBytes.toString(Charsets.UTF_8)

            val publicKeyB64 = leafPublicKeyB64().getOrElse {
                // Fallback: empty; server may derive from chain
                ""
            }

            val body = JSONObject()
                .put("tenant_id", tenantId)
                .put("attestation", attestation)
                .put("public_key_b64", publicKeyB64)
                .put("device_model", Build.MODEL ?: "unknown")
                .put("os_version", Build.VERSION.RELEASE ?: "unknown")
                .put("challenge_b64", challengeB64)
                .toString()

            val req = Request.Builder()
                .url("${baseUrl.trimEnd('/')}/v1/enrollments")
                .post(body.toRequestBody(JSON))
                .header("Content-Type", "application/json")
                .build()
            http.newCall(req).execute().use { res ->
                val respBody = res.body?.string().orEmpty()
                if (!res.isSuccessful) {
                    error("enrollment rejected: HTTP ${res.code} $respBody")
                }
                val json = JSONObject(respBody)
                EnrollmentResult(
                    endpointId = json.getString("endpoint_id"),
                    epoch = json.optLong("epoch", 1),
                    serverTime = json.optString("server_time", ""),
                )
            }
        }
    }

    private fun requestChallenge(baseUrl: String, tenantId: String): String {
        val body = JSONObject().put("tenant_id", tenantId).toString()
        val req = Request.Builder()
            .url("${baseUrl.trimEnd('/')}/v1/enrollments/challenge")
            .post(body.toRequestBody(JSON))
            .header("Content-Type", "application/json")
            .build()
        http.newCall(req).execute().use { res ->
            val respBody = res.body?.string().orEmpty()
            if (!res.isSuccessful) {
                error("challenge failed: HTTP ${res.code} $respBody")
            }
            return JSONObject(respBody).getString("challenge_b64")
        }
    }

    private fun leafPublicKeyB64(): Result<String> = runCatching {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        val cert = ks.getCertificate(alias)
            ?: throw IllegalStateException("no cert")
        Base64.encodeToString(cert.publicKey.encoded, Base64.NO_WRAP)
    }

    data class EnrollmentResult(
        val endpointId: String,
        val epoch: Long,
        val serverTime: String,
    )

    companion object {
        private const val TAG = "EnrollmentAttestation"
        private val JSON = "application/json; charset=utf-8".toMediaType()

        fun defaultClient(): OkHttpClient =
            OkHttpClient.Builder()
                .connectTimeout(15, TimeUnit.SECONDS)
                .readTimeout(30, TimeUnit.SECONDS)
                .build()
    }
}
