package com.kaja.pos.domain

import kotlinx.coroutines.*
import com.kaja.pos.models.*
import com.kaja.pos.network.*
import com.kaja.pos.p2p.*
import com.kaja.pos.security.*

// Caso de uso: Vincular dispositivo
class BindDeviceUseCase(
    private val securityService: SecurityService,
    private val activationService: ActivationTokenService,
    private val apiClient: KtorClient
) {
    suspend fun execute(
        token: String,
        password: String,
        pin: String,
        tenantId: String,
        deviceId: String
    ): Boolean {
        // Validar token con el backend (simulado)
        if (!activationService.validateToken(token)) {
            return false
        }

        return securityService.linkDevice(token, password, pin, tenantId, deviceId)
    }
}

// Caso de uso: Registrar venta
class CreateSaleUseCase(
    private val apiClient: KtorClient,
    private val syncManager: P2pSyncManager
) {
    suspend fun execute(sale: Sale): String {
        // Intentar enviar al backend
        try {
            val result: Sale = apiClient.post("/api/v1/sales", sale)
            return result.id
        } catch (e: Exception) {
            // Si falla, guardar localmente para sincronizar P2P
            val syncEvent = SyncEvent(
                id = java.util.UUID.randomUUID().toString(),
                tenantId = sale.branchId,
                branchId = sale.branchId,
                deviceId = "device-current",
                eventType = "sale",
                hlcTimestamp = System.currentTimeMillis(),
                payload = encodeToString(sale),
                signature = "", // Se firmará antes de enviar
                status = "pending"
            )
            syncManager.addPendingEvent(syncEvent)
            return syncEvent.id
        }
    }
}

// Caso de uso: Cerrar turno (arqueo ciego)
class CloseShiftUseCase(
    private val apiClient: KtorClient,
    private val syncManager: P2pSyncManager
) {
    suspend fun execute(shift: Shift): String {
        try {
            val result: Shift = apiClient.post("/api/v1/shifts/:id/close", shift)
            return result.id
        } catch (e: Exception) {
            val syncEvent = SyncEvent(
                id = java.util.UUID.randomUUID().toString(),
                tenantId = shift.branchId,
                branchId = shift.branchId,
                deviceId = "device-current",
                eventType = "close_shift",
                hlcTimestamp = System.currentTimeMillis(),
                payload = encodeToString(shift),
                signature = "",
                status = "pending"
            )
            syncManager.addPendingEvent(syncEvent)
            return syncEvent.id
        }
    }
}

// Caso de uso: Sincronizar con dispositivos P2P
class SyncWithDevicesUseCase(
    private val syncManager: P2pSyncManager
) {
    suspend fun execute(): Map<String, List<com.kaja.pos.models.SyncResult>> {
        return syncManager.syncAllDevices()
    }
}

// Caso de uso: Obtener siguiente HLC
class GetNextHlcUseCase(
    private val syncManager: P2pSyncManager,
    private val deviceId: String
) {
    suspend fun execute(): Long {
        return syncManager.getNextHlc(deviceId)
    }
}

// Factory para crear casos de uso
fun createUseCases(
    apiClient: KtorClient,
    syncManager: P2pSyncManager,
    securityService: SecurityService,
    activationService: ActivationTokenService
): UseCases {
    return UseCases(
        bindDevice = BindDeviceUseCase(securityService, activationService, apiClient),
        createSale = CreateSaleUseCase(apiClient, syncManager),
        closeShift = CloseShiftUseCase(apiClient, syncManager),
        syncWithDevices = SyncWithDevicesUseCase(syncManager),
        getNextHlc = GetNextHlcUseCase(syncManager, securityService.getDeviceId() ?: "")
    )
}

data class UseCases(
    val bindDevice: BindDeviceUseCase,
    val createSale: CreateSaleUseCase,
    val closeShift: CloseShiftUseCase,
    val syncWithDevices: SyncWithDevicesUseCase,
    val getNextHlc: GetNextHlcUseCase
)