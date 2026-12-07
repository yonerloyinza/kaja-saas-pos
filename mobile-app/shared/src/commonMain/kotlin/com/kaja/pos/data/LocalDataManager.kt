package com.kaja.pos.data

import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import com.kaja.pos.models.OutboxEvent
import com.kaja.pos.models.DeviceCredentials

// Fuente de datos local para el outbox de sincronización offline-first
expect interface LocalDataSource {
    suspend fun insertOutboxEvent(event: OutboxEvent)
    suspend fun getPendingOutboxEvents(): List<OutboxEvent>
    suspend fun markOutboxEventSynced(eventId: String)
    suspend fun deleteOutboxEvent(eventId: String)
    suspend fun getOutboxCount(): Int
    suspend fun saveDeviceCredentials(creds: DeviceCredentials)
    suspend fun getDeviceCredentials(): DeviceCredentials?
    suspend fun clearAllOutbox()
}

// Factory expect para crear el data source por plataforma
expect fun createLocalDataSource(): LocalDataSource

// Gestor de datos local (offline-first outbox log)
class LocalDataManager(private val dataSource: LocalDataSource) {

    suspend fun addPendingEvent(event: OutboxEvent) {
        dataSource.insertOutboxEvent(event)
    }

    suspend fun getPendingEvents(): List<OutboxEvent> {
        return dataSource.getPendingOutboxEvents()
    }

    suspend fun markEventSynced(eventId: String) {
        dataSource.markOutboxEventSynced(eventId)
    }

    suspend fun removeEvent(eventId: String) {
        dataSource.deleteOutboxEvent(eventId)
    }

    suspend fun pendingCount(): Int {
        return dataSource.getOutboxCount()
    }

    suspend fun saveCredentials(creds: DeviceCredentials) {
        dataSource.saveDeviceCredentials(creds)
    }

    suspend fun getCredentials(): DeviceCredentials? {
        return dataSource.getDeviceCredentials()
    }

    suspend fun clearSynced() {
        dataSource.clearAllOutbox()
    }
}

// Factory
fun createLocalDataManager(dataSource: LocalDataSource): LocalDataManager =
    LocalDataManager(dataSource)
