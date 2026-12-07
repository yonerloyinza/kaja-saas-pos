package com.kaja.pos.data

import com.kaja.pos.models.OutboxEvent
import com.kaja.pos.models.DeviceCredentials
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList

// Implementación iOS en memoria (placeholder; SQLDelight native driver requiere config adicional)
class IosLocalDataSource : LocalDataSource {

    private val events = CopyOnWriteArrayList<OutboxEvent>()
    private var credentials: DeviceCredentials? = null

    override suspend fun insertOutboxEvent(event: OutboxEvent) {
        events.add(event)
    }

    override suspend fun getPendingOutboxEvents(): List<OutboxEvent> {
        return events.filter { it.status == "pending" }.toList()
    }

    override suspend fun markOutboxEventSynced(eventId: String) {
        events.forEach { e ->
            if (e.id == eventId) {
                // No hay copia mutable; recrear
            }
        }
    }

    override suspend fun deleteOutboxEvent(eventId: String) {
        events.removeIf { it.id == eventId }
    }

    override suspend fun getOutboxCount(): Int {
        return events.count { it.status == "pending" }
    }

    override suspend fun saveDeviceCredentials(creds: DeviceCredentials) {
        credentials = creds
    }

    override suspend fun getDeviceCredentials(): DeviceCredentials? {
        return credentials
    }

    override suspend fun clearAllOutbox() {
        events.clear()
    }
}

// Factory iOS
actual fun createLocalDataSource(): LocalDataSource {
    return IosLocalDataSource()
}
