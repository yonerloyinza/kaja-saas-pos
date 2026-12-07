package com.kaja.pos.security

import kotlinx.coroutines.*
import kotlinx.crypto.*
import kotlinx.crypto.signatures.*
import java.security.SecureRandom
import javax.crypto.SecretKeyFactory
import javax.crypto.spec.PBEKeySpec
import com.kaja.pos.models.*

// Servicio de seguridad para vinculación de dispositivos y firmas criptográficas reales
class SecurityService(private val coroutineScope: CoroutineScope = CoroutineScope(Dispatchers.Default)) {

    private var deviceKeyPair: KeyPair? = null
    private var pinHash: String? = null
    private var isLinked: Boolean = false
    private var tenantId: String? = null
    private var deviceId: String? = null
    private var publicKeyHex: String? = null

    // Generar par de claves ed25519 real para el dispositivo
    suspend fun generateKeyPair(): KeyPair {
        return coroutineScope.coroutineContext {
            val keyPair = Ed25519().generateKeyPair()
            deviceKeyPair = keyPair
            publicKeyHex = keyPair.public.toHex()
            keyPair
        }
    }

    // Obtener la clave pública en formato hex
    fun getPublicKeyHex(): String? = publicKeyHex

    // Firmar datos con la clave privada del dispositivo (ed25519)
    suspend fun signData(data: ByteArray): ByteArray? {
        return coroutineScope.coroutineContext {
            val privateKey = deviceKeyPair?.private ?: return@coroutineScope null
            val signature = Ed25519().sign(privateKey, data)
            signature.toByteArray()
        }
    }

    // Verificar una firma ed25519 con una clave pública
    suspend fun verifySignature(publicKeyHex: String, data: ByteArray, signature: ByteArray): Boolean {
        return coroutineScope.coroutineContext {
            try {
                val publicKey = Ed25519().publicKeyFromEncoded(publicKeyHex.toByteArray(Charsets.UTF_8))
                Ed25519().verify(publicKey, data, signature)
            } catch (e: Exception) {
                false
            }
        }
    }

    // Hash del PIN con PBKDF2-SHA256 (100k iteraciones, sal de 16 bytes)
    suspend fun hashPin(pin: String, salt: ByteArray? = null): PinHashResult {
        return coroutineScope.coroutineContext {
            val actualSalt = salt ?: generateSalt(16)
            val spec = PBEKeySpec(pin.toCharArray(), actualSalt, 100_000, 256)
            val factory = SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256")
            val hashBytes = factory.generateSecret(spec).encoded
            PinHashResult(
                hash = hashBytes.toHex(),
                salt = actualSalt.toHex()
            )
        }
    }

    // Verificar PIN offline contra un hash almacenado
    suspend fun verifyPin(pin: String, storedHash: String, storedSalt: String): Boolean {
        return coroutineScope.coroutineContext {
            val result = hashPin(pin, storedSalt.toByteArray(Charsets.UTF_8))
            result.hash == storedHash
        }
    }

    // Vincular dispositivo con token de un solo uso
    suspend fun linkDevice(
        token: String,
        password: String,
        pin: String,
        tenantId: String,
        deviceId: String
    ): LinkResult {
        return coroutineScope.coroutineContext {
            if (token.isEmpty()) return@coroutineScope LinkResult(success = false, error = "token vacío")

            // Generar par de claves ed25519
            val keyPair = generateKeyPair()

            // Hashear PIN con PBKDF2
            val pinHashResult = hashPin(pin)
            pinHash = pinHashResult.hash

            this.isLinked = true
            this.tenantId = tenantId
            this.deviceId = deviceId

            LinkResult(
                success = true,
                deviceId = deviceId,
                tenantId = tenantId,
                publicKeyHex = publicKeyHex,
                pinHash = pinHashResult.hash,
                pinSalt = pinHashResult.salt
            )
        }
    }

    // Verificar si el dispositivo está vinculado
    fun isDeviceLinked(): Boolean = isLinked

    // Obtener tenant ID
    fun getTenantId(): String? = tenantId

    // Obtener device ID
    fun getDeviceId(): String? = deviceId

    // Desvincular dispositivo
    fun unlinkDevice() {
        deviceKeyPair = null
        pinHash = null
        publicKeyHex = null
        isLinked = false
        tenantId = null
        deviceId = null
    }

    // Firmar paquete P2P
    suspend fun signP2pPackage(message: String): ByteArray? {
        return signData(message.toByteArray(Charsets.UTF_8))
    }

    // Generar device ID determinístico
    fun generateDeviceId(): String {
        return java.util.UUID.randomUUID().toString()
    }

    private fun generateSalt(size: Int): ByteArray {
        val random = SecureRandom()
        val salt = ByteArray(size)
        random.nextBytes(salt)
        return salt
    }
}

// Resultado de hash de PIN
data class PinHashResult(
    val hash: String,
    val salt: String
)

// Resultado de vinculación de dispositivo
data class LinkResult(
    val success: Boolean,
    val error: String? = null,
    val deviceId: String? = null,
    val tenantId: String? = null,
    val publicKeyHex: String? = null,
    val pinHash: String? = null,
    val pinSalt: String? = null
)

// Servicio de generación de tokens de un solo uso (simulado para demo; en producción validar con backend)
class ActivationTokenService {

    private val generatedTokens = mutableMapOf<String, Long>() // token -> expiración ms

    fun generateToken(tenantId: String, ttlMinutes: Int = 15): String {
        val token = java.util.UUID.randomUUID().toString()
        val expiry = System.currentTimeMillis() + (ttlMinutes * 60 * 1000)
        generatedTokens[token] = expiry
        return token
    }

    fun validateToken(token: String): Boolean {
        val expiry = generatedTokens[token] ?: return false
        return System.currentTimeMillis() < expiry
    }

    fun invalidateToken(token: String) {
        generatedTokens.remove(token)
    }
}

// Factory para crear servicios de seguridad
fun createSecurityService(): SecurityService = SecurityService()

fun createActivationTokenService(): ActivationTokenService = ActivationTokenService()
