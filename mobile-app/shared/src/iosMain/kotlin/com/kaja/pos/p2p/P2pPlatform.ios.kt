package com.kaja.pos.p2p

import kotlinx.coroutines.*
import com.kaja.pos.models.*

// Implementación iOS stub (mDNS/Ktor server require config nativa adicional)
class IosP2pDiscovery : P2pDiscovery {
    private val discovered = mutableListOf<P2PDevice>()
    override fun startDiscovery(callback: (P2PDevice) -> Unit) {}
    override fun stopDiscovery() {}
    override fun getDiscoveredDevices(): List<P2PDevice> = discovered.toList()
}

class IosP2pCommunication(private val scope: CoroutineScope) : P2pCommunication {
    override suspend fun sendEvent(device: P2PDevice, event: SyncEvent): SyncResult =
        SyncResult(event.id, "rejected", "P2P no disponible en iOS (stub)")
    override suspend fun startServer(port: Int, onEventReceived: (SyncEvent) -> Unit) {}
    override suspend fun stopServer() {}
}

actual fun createP2pDiscovery(): P2pDiscovery = IosP2pDiscovery()
actual fun createP2pCommunication(coroutineScope: CoroutineScope): P2pCommunication =
    IosP2pCommunication(coroutineScope)
