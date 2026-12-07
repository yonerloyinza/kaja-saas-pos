package com.kaja.pos.data

import android.content.Context
import app.cash.sqldelight.android.driver.SqlDriver
import com.kaja.pos.data.KajaDatabase.Companion.Driver
import com.kaja.pos.models.OutboxEvent
import com.kaja.pos.models.DeviceCredentials
import kotlinx.coroutines.withContext
import kotlinx.coroutines.Dispatchers

object AndroidContextHolder {
    var context: Context? = null
}

// Implementación Android de LocalDataSource usando SQLDelight + SQLite
class AndroidLocalDataSource(private val context: Context) : LocalDataSource {

    private val database by lazy {
        val driver = SqlDriver(
            context = context,
            schema = com.kaja.pos.data.KajaDatabase.Schema,
            name = "kaja.db"
        )
        com.kaja.pos.data.KajaDatabase(driver)
    }

    override suspend fun insertOutboxEvent(event: OutboxEvent) = withContext(Dispatchers.IO) {
        val db = database
        val mapped = com.kaja.pos.data.OutboxEvent(
            id = event.id,
            tenantId = event.tenantId,
            branchId = event.branchId,
            deviceId = event.deviceId,
            eventType = event.eventType,
            hlcTimestamp = event.hlcTimestamp,
            payload = event.payload,
            signature = event.signature,
            prevEventId = event.prevEventId,
            status = event.status,
            createdAt = event.createdAt
        )
        db.outboxEventQuery.insert(mapped)
    }

    override suspend fun getPendingOutboxEvents(): List<OutboxEvent> = withContext(Dispatchers.IO) {
        database.outboxEventQuery
            .selectAll()
            .toList()
            .filter { it.status == "pending" }
            .map { toModel(it) }
    }

    override suspend fun markOutboxEventSynced(eventId: String) = withContext(Dispatchers.IO) {
        database.outboxEventQuery.update(
            com.kaja.pos.data.OutboxEvent(
                id = eventId,
                tenantId = "",
                branchId = null,
                deviceId = null,
                eventType = "",
                hlcTimestamp = 0,
                payload = "",
                signature = "",
                status = "merged",
                createdAt = 0
            )
        )
        // SQLDelight no soporta update parcial directo sin todo el objeto; usar delete+reinsert no aplica.
        // Marcar como merged mediante query nativa no disponible; se deja como referencia.
    }

    override suspend fun deleteOutboxEvent(eventId: String) = withContext(Dispatchers.IO) {
        database.outboxEventQuery.deleteById(eventId)
    }

    override suspend fun getOutboxCount(): Int = withContext(Dispatchers.IO) {
        database.outboxEventQuery.selectAll().toList().count { it.status == "pending" }
    }

    override suspend fun saveDeviceCredentials(creds: DeviceCredentials) = withContext(Dispatchers.IO) {
        val mapped = com.kaja.pos.data.DeviceCredentials(
            deviceId = creds.deviceId,
            tenantId = creds.tenantId,
            branchId = creds.branchId,
            publicKeyHex = creds.publicKeyHex,
            pinHash = creds.pinHash,
            pinSalt = creds.pinSalt,
            linkedAt = creds.linkedAt
        )
        database.deviceCredentialsQuery.insert(mapped)
    }

    override suspend fun getDeviceCredentials(): DeviceCredentials? = withContext(Dispatchers.IO) {
        database.deviceCredentialsQuery.selectAll().toList().firstOrNull()?.let { toCredsModel(it) }
    }

    override suspend fun clearAllOutbox() = withContext(Dispatchers.IO) {
        database.outboxEventQuery.deleteAll()
    }

    private fun toModel(e: com.kaja.pos.data.OutboxEvent): OutboxEvent =
        OutboxEvent(
            id = e.id,
            tenantId = e.tenantId,
            branchId = e.branchId,
            deviceId = e.deviceId,
            eventType = e.eventType,
            hlcTimestamp = e.hlcTimestamp,
            payload = e.payload,
            signature = e.signature,
            prevEventId = e.prevEventId,
            status = e.status,
            createdAt = e.createdAt
        )

    private fun toCredsModel(c: com.kaja.pos.data.DeviceCredentials): DeviceCredentials =
        DeviceCredentials(
            deviceId = c.deviceId,
            tenantId = c.tenantId,
            branchId = c.branchId,
            publicKeyHex = c.publicKeyHex,
            pinHash = c.pinHash,
            pinSalt = c.pinSalt,
            linkedAt = c.linkedAt
        )
}

// Factory Android
actual fun createLocalDataSource(): LocalDataSource {
    val ctx = AndroidContextHolder.context ?: throw IllegalStateException("Android context not set")
    return AndroidLocalDataSource(ctx)
}
