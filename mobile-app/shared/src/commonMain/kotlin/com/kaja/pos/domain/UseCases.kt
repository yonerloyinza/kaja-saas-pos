package com.kaja.pos.domain

import kotlinx.coroutines.*
import com.kaja.pos.models.*
import com.kaja.pos.network.*
import com.kaja.pos.p2p.*
import com.kaja.pos.security.*
import com.kaja.pos.data.*

// Caso de uso: Vincular dispositivo (token único + PBKDF2 PIN + ed25519)
class BindDeviceUseCase(
    private val securityService: SecurityService,
    private val activationService: ActivationTokenService,
    private val apiClient: KtorClient,
    private val localData: LocalDataManager
) {
    suspend fun execute(
        token: String,
        password: String,
        pin: String,
        tenantId: String,
        deviceId: String
    ): LinkResult {
        if (!activationService.validateToken(token)) {
            return LinkResult(success = false, error = "token inválido o expirado")
        }

        val result = securityService.linkDevice(token, password, pin, tenantId, deviceId)
        if (!result.success) return result

        // Guardar credenciales localmente
        val creds = DeviceCredentials(
            deviceId = result.deviceId!!,
            tenantId = result.tenantId!!,
            branchId = null,
            publicKeyHex = result.publicKeyHex!!,
            pinHash = result.pinHash!!,
            pinSalt = result.pinSalt!!
        )
        localData.saveCredentials(creds)

        // Invalidar token
        activationService.invalidateToken(token)

        return result
    }
}

// Caso de uso: Login rápido por PIN
class LoginByPinUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(pin: String, tenantId: String, branchId: String?): Map<String, Any> {
        return apiClient.post<Map<String, Any>>("/auth/login-pin", mapOf(
            "pin" to pin,
            "tenant_id" to tenantId,
            "branch_id" to branchId
        ))
    }
}

// Caso de uso: Registrar venta (offline-first: outbox local + backend)
class CreateSaleUseCase(
    private val apiClient: KtorClient,
    private val syncManager: P2pSyncManager,
    private val localData: LocalDataManager,
    private val securityService: SecurityService,
    private val deviceId: String
) {
    suspend fun execute(sale: Sale): String {
        val eventId = java.util.UUID.randomUUID().toString()

        try {
            val result: Sale = apiClient.post("/api/v1/sales", sale)
            return result.id
        } catch (e: Exception) {
            val payload = encodeToString(sale)
            val signature = securityService.signData(payload.toByteArray(Charsets.UTF_8))
                ?: ByteArray(0)

            val outboxEvent = OutboxEvent(
                id = eventId,
                tenantId = sale.branchId,
                branchId = sale.branchId,
                deviceId = deviceId,
                eventType = "sale",
                hlcTimestamp = System.currentTimeMillis(),
                payload = payload,
                signature = signature.toHex(),
                status = "pending"
            )
            localData.addPendingEvent(outboxEvent)
            return eventId
        }
    }
}

// Caso de uso: Cerrar turno (arqueo ciego) con outbox local
class CloseShiftUseCase(
    private val apiClient: KtorClient,
    private val syncManager: P2pSyncManager,
    private val localData: LocalDataManager,
    private val securityService: SecurityService,
    private val deviceId: String
) {
    suspend fun execute(shift: Shift): String {
        val eventId = java.util.UUID.randomUUID().toString()

        try {
            val result: Shift = apiClient.post("/api/v1/shifts/:id/close", shift)
            return result.id
        } catch (e: Exception) {
            val payload = encodeToString(shift)
            val signature = securityService.signData(payload.toByteArray(Charsets.UTF_8))
                ?: ByteArray(0)

            val outboxEvent = OutboxEvent(
                id = eventId,
                tenantId = shift.branchId,
                branchId = shift.branchId,
                deviceId = deviceId,
                eventType = "close_shift",
                hlcTimestamp = System.currentTimeMillis(),
                payload = payload,
                signature = signature.toHex(),
                status = "pending"
            )
            localData.addPendingEvent(outboxEvent)
            return eventId
        }
    }
}

// Caso de uso: Listar recetas
class ListRecipesUseCase(
    private val apiClient: KtorClient,
    private val tenantId: String
) {
    suspend fun execute(): List<RecipeItem> {
        return apiClient.get("/api/v1/recipes?tenant_id=$tenantId")
    }
}

class CreateRecipeUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(item: RecipeItem): RecipeItem {
        return apiClient.post("/api/v1/recipes", item)
    }
}

// Caso de uso: Listar mesas
class ListTablesUseCase(
    private val apiClient: KtorClient,
    private val tenantId: String
) {
    suspend fun execute(): List<TableEntity> {
        return apiClient.get("/api/v1/tables?tenant_id=$tenantId")
    }
}

class CreateTableUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(table: TableEntity): TableEntity {
        return apiClient.post("/api/v1/tables", table)
    }
}

class UpdateTableUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(id: String, table: TableEntity): TableEntity {
        return apiClient.put("/api/v1/tables/$id", table)
    }
}

// Caso de uso: Listar órdenes
class ListOrdersUseCase(
    private val apiClient: KtorClient,
    private val tenantId: String
) {
    suspend fun execute(): List<OrderEntity> {
        return apiClient.get("/api/v1/orders?tenant_id=$tenantId")
    }
}

// Caso de uso: Crear orden
class CreateOrderUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(order: OrderEntity): OrderEntity {
        return apiClient.post("/api/v1/orders", order)
    }
}

// Caso de uso: Obtener orden por ID
class GetOrderUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(orderId: String): OrderEntity {
        return apiClient.get("/api/v1/orders/$orderId")
    }
}

// Caso de uso: Agregar ítem a orden
class AddOrderItemUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(orderId: String, item: OrderItemEntity): OrderItemEntity {
        return apiClient.post("/api/v1/orders/$orderId/items", item)
    }
}

// Caso de uso: Actualizar estado de ítem de orden (cocina)
class UpdateOrderItemStatusUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(itemId: String, status: String): OrderItemEntity {
        return apiClient.put("/api/v1/orders/items/$itemId/status", mapOf("status" to status))
    }
}

// Caso de uso: Cerrar orden y convertir a venta estándar
class CloseOrderToSaleUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(orderId: String): Map<String, Any> {
        return apiClient.post("/api/v1/orders/$orderId/close", mapOf())
    }
}

// Caso de uso: Listar roles
class ListRolesUseCase(
    private val apiClient: KtorClient,
    private val tenantId: String
) {
    suspend fun execute(): List<RoleEntity> {
        return apiClient.get("/api/v1/roles?tenant_id=$tenantId")
    }
}

class CreateRoleUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(role: RoleEntity): RoleEntity {
        return apiClient.post("/api/v1/roles", role)
    }
}

// Caso de uso: Listar permisos de usuario
class ListPermissionsUseCase(
    private val apiClient: KtorClient,
    private val userId: String
) {
    suspend fun execute(): List<UserPermissionEntity> {
        return apiClient.get("/api/v1/permissions?user_id=$userId")
    }
}

class GrantPermissionUseCase(
    private val apiClient: KtorClient
) {
    suspend fun execute(perm: UserPermissionEntity): UserPermissionEntity {
        return apiClient.post("/api/v1/permissions", perm)
    }
}

// Caso de uso: Sincronizar con dispositivos P2P
class SyncWithDevicesUseCase(
    private val syncManager: P2pSyncManager,
    private val localData: LocalDataManager,
    private val apiClient: KtorClient,
    private val backendUrl: String
) {
    suspend fun execute(): Map<String, List<com.kaja.pos.models.SyncResult>> {
        val p2pResults = syncManager.syncAllDevices()

        val pending = localData.getPendingEvents()
        for (event in pending) {
            try {
                apiClient.post<SyncResult>("/api/v1/sync/ingest", event)
                localData.markEventSynced(event.id)
            } catch (e: Exception) {
                // Se mantiene en outbox para próximo intento
            }
        }

        return p2pResults
    }

    suspend fun pendingCount(): Int = localData.pendingCount()
}

// Caso de uso: Obtener siguiente HLC
class GetNextHlcUseCase(
    private val apiClient: KtorClient,
    private val deviceId: String,
    private val backendUrl: String
) {
    suspend fun execute(): Long {
        try {
            val result: SyncResult = apiClient.get("/api/v1/sync/next-hlc?device_id=$deviceId")
            return result.hlc ?: System.currentTimeMillis()
        } catch (e: Exception) {
            return System.currentTimeMillis()
        }
    }
}

// Factory para crear casos de uso
fun createUseCases(
    apiClient: KtorClient,
    syncManager: P2pSyncManager,
    localData: LocalDataManager,
    securityService: SecurityService,
    activationService: ActivationTokenService,
    deviceId: String,
    backendUrl: String,
    tenantId: String,
    userId: String
): UseCases {
    return UseCases(
        bindDevice = BindDeviceUseCase(securityService, activationService, apiClient, localData),
        loginByPin = LoginByPinUseCase(apiClient),
        createSale = CreateSaleUseCase(apiClient, syncManager, localData, securityService, deviceId),
        closeShift = CloseShiftUseCase(apiClient, syncManager, localData, securityService, deviceId),
        listRecipes = ListRecipesUseCase(apiClient, tenantId),
        createRecipe = CreateRecipeUseCase(apiClient),
        listTables = ListTablesUseCase(apiClient, tenantId),
        createTable = CreateTableUseCase(apiClient),
        updateTable = UpdateTableUseCase(apiClient),
        listOrders = ListOrdersUseCase(apiClient, tenantId),
        createOrder = CreateOrderUseCase(apiClient),
        getOrder = GetOrderUseCase(apiClient),
        addOrderItem = AddOrderItemUseCase(apiClient),
        updateOrderItemStatus = UpdateOrderItemStatusUseCase(apiClient),
        closeOrderToSale = CloseOrderToSaleUseCase(apiClient),
        listRoles = ListRolesUseCase(apiClient, tenantId),
        createRole = CreateRoleUseCase(apiClient),
        listPermissions = ListPermissionsUseCase(apiClient, userId),
        grantPermission = GrantPermissionUseCase(apiClient),
        syncWithDevices = SyncWithDevicesUseCase(syncManager, localData, apiClient, backendUrl),
        getNextHlc = GetNextHlcUseCase(apiClient, deviceId, backendUrl)
    )
}

data class UseCases(
    val bindDevice: BindDeviceUseCase,
    val loginByPin: LoginByPinUseCase,
    val createSale: CreateSaleUseCase,
    val closeShift: CloseShiftUseCase,
    val listRecipes: ListRecipesUseCase,
    val createRecipe: CreateRecipeUseCase,
    val listTables: ListTablesUseCase,
    val createTable: CreateTableUseCase,
    val updateTable: UpdateTableUseCase,
    val listOrders: ListOrdersUseCase,
    val createOrder: CreateOrderUseCase,
    val getOrder: GetOrderUseCase,
    val addOrderItem: AddOrderItemUseCase,
    val updateOrderItemStatus: UpdateOrderItemStatusUseCase,
    val closeOrderToSale: CloseOrderToSaleUseCase,
    val listRoles: ListRolesUseCase,
    val createRole: CreateRoleUseCase,
    val listPermissions: ListPermissionsUseCase,
    val grantPermission: GrantPermissionUseCase,
    val syncWithDevices: SyncWithDevicesUseCase,
    val getNextHlc: GetNextHlcUseCase
)

// Extensión para convertir ByteArray a hex (usado en firmas)
private fun ByteArray.toHex(): String = joinToString("") { "%02x".format(it) }

// Extensión para encodeToString (serialización JSON)
private fun <T : Any> encodeToString(value: T): String {
    return kotlinx.serialization.json.Json.encodeToString(value)
}
