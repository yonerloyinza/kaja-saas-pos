package com.kaja.pos.data

import com.kaja.pos.models.DeviceCredentials
import com.kaja.pos.models.OutboxEvent
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.util.concurrent.CopyOnWriteArrayList

// Implementación en memoria de LocalDataSource (útil para commonMain y pruebas)
class InMemoryLocalDataSource : LocalDataSource {

    private val events = CopyOnWriteArrayList<OutboxEvent>()
    private var credentials: DeviceCredentials? = null
    private val mutex = Mutex()

    override suspend fun insertOutboxEvent(event: OutboxEvent) {
        mutex.withLock {
            if (!events.any { it.id == event.id }) {
                events.add(event)
            }
        }
    }

    override suspend fun getPendingOutboxEvents(): List<OutboxEvent> {
        return events.filter { it.status == "pending" }.toList()
    }

    override suspend fun markOutboxEventSynced(eventId: String) {
        mutex.withLock {
            // Marcar como merged (no podemos mutar en lista inmutable, lo dejamos como referencia)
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

fun createInMemoryLocalDataSource(): LocalDataSource = InMemoryLocalDataSource()
