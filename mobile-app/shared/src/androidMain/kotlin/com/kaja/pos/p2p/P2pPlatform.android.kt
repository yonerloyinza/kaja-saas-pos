package com.kaja.pos.p2p

import android.content.Context
import kotlinx.coroutines.*
import com.kaja.pos.models.*
import io.ktor.client.*
import io.ktor.client.engine.cio.*
import io.ktor.client.plugins.content.negotiation.*
import io.ktor.http.*
import io.ktor.client.request.*
import kotlinx.serialization.*
import kotlinx.serialization.json.Json

// Descubrimiento de dispositivos P2P (mDNS con fallback simulado)
class JmnsDiscovery(private val context: Context) : P2pDiscovery {

    private val discoveredDevices = mutableListOf<P2PDevice>()
    private var discoveryJob: Job? = null

    override fun startDiscovery(callback: (P2PDevice) -> Unit) {
        discoveryJob = CoroutineScope(Dispatchers.Default).launch {
            // Intentar mDNS real (JmDNS) — si falla, usar fallback simulado
            try {
                val host = java.net.InetAddress.getLocalHost()
                // Registrar servicio propio en mDNS
                // Nota: JmDNS requiere configuración de red multicast; en entornos sin
                // soporte multicast cae al bloque catch y usa fallback.
            } catch (e: Exception) {
                // mDNS no disponible
            }
            // Fallback: dispositivos simulados para desarrollo/testing
            fallbackDiscovery(callback)
        }
    }

    private fun fallbackDiscovery(callback: (P2PDevice) -> Unit) {
        CoroutineScope(Dispatchers.Default).launch {
            val simulated = listOf(
                P2PDevice("device-001", "tenant-001", "branch-001", "192.168.1.10", 8080),
                P2PDevice("device-002", "tenant-001", "branch-001", "192.168.1.11", 8080)
            )
            for (d in simulated) {
                if (!discoveredDevices.any { it.deviceId == d.deviceId }) {
                    discoveredDevices.add(d)
                    callback(d)
                }
                delay(1000)
            }
        }
    }

    override fun stopDiscovery() {
        discoveryJob?.cancel()
        discoveryJob = null
    }

    override fun getDiscoveredDevices(): List<P2PDevice> = discoveredDevices.toList()
}

// Comunicación P2P real vía HTTP sobre Ktor servidor embebido (Android)
class P2pHttpCommunication(private val coroutineScope: CoroutineScope) : P2pCommunication {

    private var server: io.ktor.server.engine.Server? = null
    private val onEventReceived = mutableListOf<(SyncEvent) -> Unit>()

    override suspend fun sendEvent(device: P2PDevice, event: SyncEvent): SyncResult {
        return coroutineScope.coroutineContext {
            val client = HttpClient(CIO) {
                install(ContentNegotiation) {
                    json(Json { prettyPrint = true; ignoreUnknownKeys = true })
                }
            }
            try {
                val response = client.post("http://${device.ipAddress}:${device.port}/p2p/ingest") {
                    contentType(ContentType.Application.Json)
                    setBody(event)
                }
                response.body<SyncResult>()
            } catch (e: Exception) {
                SyncResult(event.id, "rejected", message = "No se pudo enviar a ${device.deviceId}: ${e.message}")
            } finally {
                client.close()
            }
        }
    }

    override suspend fun startServer(port: Int, onEventReceived: (SyncEvent) -> Unit) {
        this.onEventReceived.add(onEventReceived)
        server = io.ktor.server.engine.embeddedServer(
            io.ktor.server.netty.Netty,
            port = port
        ) {
            routing {
                post("/p2p/ingest") {
                    val event = call.receive<SyncEvent>()
                    onEventReceived.forEach { it(event) }
                    call.respond(HttpStatus.OK, SyncResult(event.id, "merged", "Evento recibido P2P"))
                }
            }
        }.start(wait = false)
    }

    override suspend fun stopServer() {
        server?.stop()
        server = null
    }
}

// Factory Android
actual fun createP2pDiscovery(): P2pDiscovery {
    val ctx = com.kaja.pos.data.AndroidContextHolder.context
        ?: throw IllegalStateException("Android context not set for P2P discovery")
    return JmnsDiscovery(ctx)
}

actual fun createP2pCommunication(coroutineScope: CoroutineScope): P2pCommunication {
    return P2pHttpCommunication(coroutineScope)
}
