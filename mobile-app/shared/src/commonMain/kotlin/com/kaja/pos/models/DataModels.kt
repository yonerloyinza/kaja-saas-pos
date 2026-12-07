package com.kaja.pos.models

import kotlinx.serialization.Serializable

@Serializable
data class Tenant(
    val id: String,
    val name: String,
    val subscriptionPlan: String = "basic",
    val businessMode: String = "RETAIL" // RETAIL | RESTAURANT | HYBRID
)

@Serializable
data class Branch(
    val id: String,
    val tenantId: String,
    val name: String,
    val address: String? = null,
    val timezone: String = "UTC"
)

@Serializable
data class Device(
    val id: String,
    val tenantId: String,
    val branchId: String?,
    val deviceId: String,
    val publicKey: String,
    val status: String = "offline"
)

@Serializable
data class Sale(
    val id: String,
    val branchId: String,
    val shiftId: String?,
    val deviceId: String?,
    val totalAmount: Double,
    val currency: String = "USD",
    val paymentMethod: String?,
    val status: String = "completed",
    val createdAt: Long = System.currentTimeMillis()
)

@Serializable
data class Payment(
    val id: String,
    val saleId: String,
    val amount: Double,
    val currency: String,
    val exchangeRate: Double? = null,
    val paymentMethod: String,
    val deviceId: String?,
    val createdAt: Long = System.currentTimeMillis()
)

@Serializable
data class Shift(
    val id: String,
    val branchId: String,
    val cashierDeviceId: String?,
    val startTime: Long,
    val endTime: Long? = null,
    val status: String = "open",
    val initialCashAmount: Double,
    val finalCashAmount: Double? = null,
    val discrepancyAmount: Double? = null,
    val blindClose: Boolean = false,
    val createdAt: Long = System.currentTimeMillis()
)

@Serializable
data class InventoryItem(
    val id: String,
    val branchId: String,
    val sku: String,
    val productType: String = "SIMPLE", // SIMPLE | INGREDIENT | RECIPE
    val currentStock: Int = 0,
    val averageCost: Double = 0.0,
    val minStockAlert: Int = 5,
    val maxStockCapacity: Int = 1000,
    val lastCostUpdate: Long? = null
)

// RecipeItem - Relación de receta: producto RECIPE -> ingrediente (cantidad decimal)
@Serializable
data class RecipeItem(
    val id: String,
    val tenantId: String,
    val recipeId: String,
    val ingredientId: String,
    val quantity: Double,
    val unit: String = "unit" // unit|gram|ml|oz
)

// Table - Mesa/Zona del restaurante
@Serializable
data class TableEntity(
    val id: String,
    val tenantId: String,
    val branchId: String,
    val number: String,
    val zone: String? = null,
    val capacity: Int = 4,
    val status: String = "free" // free|occupied|cleaning|reserved
)

// Order - Orden abierta de mesa/comanda
@Serializable
data class OrderEntity(
    val id: String,
    val tenantId: String,
    val branchId: String,
    val tableId: String?,
    val waiterId: String?,
    val status: String = "open", // open|paid|closed|voided
    val totalAmount: Double = 0.0,
    val convertedToSaleId: String? = null,
    val createdAt: Long = System.currentTimeMillis()
)

// OrderItem - Ítem de una orden/comanda
@Serializable
data class OrderItemEntity(
    val id: String,
    val orderId: String,
    val inventoryId: String,
    val quantity: Double = 1.0,
    val unitPrice: Double = 0.0,
    val notes: String? = null, // modificadores ej. "sin cebolla"
    val status: String = "PENDING", // PENDING|PREPARING|READY|SERVED
    val preparedAt: Long? = null,
    val servedAt: Long? = null
)

// Role - Rol de usuario con permisos atómicos
@Serializable
data class RoleEntity(
    val id: String,
    val tenantId: String,
    val name: String, // ADMIN|CASHIER|WAITER|KITCHEN|WAREHOUSE
    val permissions: String = "" // lista separada por comas
)

// UserPermission - Permiso atómico asignado a un usuario
@Serializable
data class UserPermissionEntity(
    val id: String,
    val tenantId: String,
    val userId: String,
    val permission: String, // ej. CAN_CHARGE, CAN_TAKE_ORDERS
    val granted: Boolean = true
)

// Usuario extendido con rol y PIN
@Serializable
data class UserEntity(
    val id: String,
    val tenantId: String,
    val branchId: String?,
    val roleId: String?,
    val email: String,
    val role: String, // ADMIN|CASHIER|WAITER|KITCHEN|WAREHOUSE | owner|administrativo|cashier
    val pin: String? = null, // hash del PIN numérico
    val isActive: Boolean = true,
    val deviceId: String? = null
)

// Credenciales del dispositivo vinculado (almacenadas localmente)
@Serializable
data class DeviceCredentials(
    val deviceId: String,
    val tenantId: String,
    val branchId: String?,
    val publicKeyHex: String,
    val pinHash: String,
    val pinSalt: String,
    val linkedAt: Long = System.currentTimeMillis()
)

// Evento pendiente en el outbox local (sincronización offline-first)
@Serializable
data class OutboxEvent(
    val id: String,
    val tenantId: String,
    val branchId: String?,
    val deviceId: String?,
    val eventType: String,
    val hlcTimestamp: Long,
    val payload: String,
    val signature: String,
    val prevEventId: String? = null,
    val status: String = "pending",
    val createdAt: Long = System.currentTimeMillis()
)

// Resultado de vinculación de dispositivo
@Serializable
data class LinkResult(
    val success: Boolean,
    val error: String? = null,
    val deviceId: String? = null,
    val tenantId: String? = null,
    val publicKeyHex: String? = null,
    val pinHash: String? = null,
    val pinSalt: String? = null
)

// Dispositivo P2P descubierto
@Serializable
data class P2PDevice(
    val deviceId: String,
    val tenantId: String,
    val branchId: String?,
    val ipAddress: String,
    val port: Int,
    val lastSeen: Long = System.currentTimeMillis(),
    var isOnline: Boolean = true
)

// Resultado de sincronización
@Serializable
data class SyncResult(
    val eventId: String,
    val status: String,
    val conflict: Boolean = false,
    val message: String,
    val resolvedBy: String? = null,
    val hlc: Long? = null
)

@Serializable
data class SyncStatus(
    val tenantId: String,
    val pendingCount: Int = 0,
    val conflictedCount: Int = 0,
    val mergedCount: Int = 0,
    val lastSync: Long? = null
)

@Serializable
data class HLC(
    val physical: Long,
    val logical: Int,
    val node: Int
)
