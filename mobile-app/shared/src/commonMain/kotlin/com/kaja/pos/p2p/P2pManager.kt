package com.kaja.pos.p2p

import kotlinx.coroutines.*
import com.kaja.pos.models.*

// --- Expect interfaces para descubrimiento y comunicación P2P por plataforma ---

expect interface P2pDiscovery {
    fun startDiscovery(callback: (P2PDevice) -> Unit)
    fun stopDiscovery()
    fun getDiscoveredDevices(): List<P2PDevice>
}

expect interface P2pCommunication {
    suspend fun sendEvent(device: P2PDevice, event: SyncEvent): SyncResult
    suspend fun startServer(port: Int, onEventReceived: (SyncEvent) -> Unit)
    suspend fun stopServer()
}

expect fun createP2pDiscovery(): P2pDiscovery
expect fun createP2pCommunication(coroutineScope: CoroutineScope): P2pCommunication

// --- Gestor de sincronización P2P (común a todas las plataformas) ---

class P2pSyncManager(
    private val discovery: P2pDiscovery,
    private val communication: P2pCommunication,
    private val coroutineScope: CoroutineScope
) {

    private val pendingEvents = mutableListOf<SyncEvent>()
    private var isSyncing = false

    fun addPendingEvent(event: SyncEvent) {
        if (!pendingEvents.any { it.id == event.id }) {
            pendingEvents.add(event)
        }
    }

    suspend fun syncWithDevice(device: P2PDevice): List<SyncResult> {
        val results = mutableListOf<SyncResult>()
        val eventsToSync = pendingEvents.toList()

        for (event in eventsToSync) {
            try {
                val result = communication.sendEvent(device, event)
                results.add(result)
                if (result.status == "merged" || result.status == "validated") {
                    pendingEvents.remove(event)
                }
            } catch (e: Exception) {
                results.add(SyncResult(
                    eventId = event.id,
                    status = "rejected",
                    message = "Error de sincronización: ${e.message}"
                ))
            }
        }

        return results
    }

    suspend fun syncAllDevices(): Map<String, List<SyncResult>> {
        val results = mutableMapOf<String, List<SyncResult>>()
        val devices = discovery.getDiscoveredDevices().filter { it.isOnline }

        for (device in devices) {
            results[device.deviceId] = syncWithDevice(device)
        }

        return results
    }

    fun getPendingCount(): Int = pendingEvents.size

    fun startListening() {
        coroutineScope.launch {
            // El servidor P2P ya debe estar iniciado; aquí solo mantenemos vivo el scope
        }
    }

    fun stopListening() {
        // No-op
    }
}

// Factory para crear el gestor P2P (usa implementaciones de plataforma)
fun createP2pManager(coroutineScope: CoroutineScope): P2pSyncManager {
    val discovery = createP2pDiscovery()
    val communication = createP2pCommunication(coroutineScope)
    return P2pSyncManager(discovery, communication, coroutineScope)
}
