package com.kaja.pos.security

import kotlinx.coroutines.*
import java.security.*
import java.util.*

// Servicio de seguridad para vinculación de dispositivos y firmas
class SecurityService(private val coroutineScope: CoroutineScope = CoroutineScope(Dispatchers.Default)) {

    private var deviceKeyPair: KeyPair? = null
    private var pinHash: String? = null
    private var isLinked: Boolean = false
    private var tenantId: String? = null
    private var deviceId: String? = null

    // Generar par de claves ed25519 para el dispositivo
    suspend fun generateKeyPair(): KeyPair {
        return coroutineScope.coroutineContext {
            val keyPairGenerator = KeyPairGenerator.getInstance("Ed25519")
            keyPairGenerator.initialize(256)
            val pair = keyPairGenerator.generateKeyPair()
            deviceKeyPair = pair
            pair
        }
    }

    // Obtener la clave pública en formato hex
    fun getPublicKeyHex(): String? {
        return deviceKeyPair?.public?.encoded?.let { bytes ->
            bytes.joinToString("") { "%02x".format(it) }
        }
    }

    // Firmar datos con la clave privada del dispositivo
    suspend fun signData(data: ByteArray): ByteArray? {
        return coroutineScope.coroutineContext {
            val privateKey = deviceKeyPair?.private ?: return@coroutineScope null
            val signature = Signature.getInstance("Ed25519")
            signature.initSign(privateKey)
            signature.update(data)
            signature.sign()
        }
    }

    // Vincular dispositivo con token de un solo uso
    suspend fun linkDevice(
        token: String,
        password: String,
        pin: String,
        tenantId: String,
        deviceId: String
    ): Boolean {
        return coroutineScope.coroutineContext {
            // Validar token (en producción: verificar con el backend)
            if (token.isEmpty()) return@coroutineScope false

            // Generar par de claves
            val keyPair = generateKeyPair()

            // Hashear PIN (en producción: usar PBKDF2 o Argon2)
            pinHash = hashPin(pin)

            this.isLinked = true
            this.tenantId = tenantId
            this.deviceId = deviceId

            true
        }
    }

    // Verificar PIN offline
    suspend fun verifyPin(pin: String): Boolean {
        return coroutineScope.coroutineContext {
            if (pinHash == null) return@coroutineScope false
            hashPin(pin) == pinHash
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
        isLinked = false
        tenantId = null
        deviceId = null
    }

    private fun hashPin(pin: String): String {
        // Simplificado para demo; en producción usar PBKDF2 con sal
        return pin.hashCode().toString()
    }

    // Firmar paquete P2P
    suspend fun signP2pPackage(message: String): ByteArray? {
        return signData(message.toByteArray())
    }
}

// Servicio de generación de tokens de un solo uso (simulado para demo)
class ActivationTokenService {

    private val generatedTokens = mutableMapOf<String, Long>() // token -> expiración

    fun generateToken(tenantId: String, ttlMinutes: Int = 15): String {
        val token = UUID.randomUUID().toString()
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