package com.kaja.pos.models

import kotlinx.serialization.Serializable

@Serializable
data class Tenant(
    val id: String,
    val name: String,
    val subscriptionPlan: String = "basic"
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
    val currentStock: Int = 0,
    val averageCost: Double = 0.0,
    val minStockAlert: Int = 5,
    val maxStockCapacity: Int = 1000,
    val lastCostUpdate: Long? = null
)

@Serializable
data class SyncEvent(
    val id: String,
    val tenantId: String,
    val branchId: String?,
    val deviceId: String?,
    val eventType: String,
    val hlcTimestamp: Long,
    val payload: String,
    val signature: String,
    val prevEventId: String? = null,
    val status: String = "pending"
)

@Serializable
data class SyncResult(
    val eventId: String,
    val status: String,
    val conflict: Boolean = false,
    val message: String,
    val resolvedBy: String? = null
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
data class DeviceCredentials(
    val deviceId: String,
    val tenantId: String,
    val branchId: String?,
    val privateKeyPem: String?,
    val pinHash: String?,
    val linkedAt: Long = System.currentTimeMillis()
)

@Serializable
data class HLC(
    val physical: Long,
    val logical: Int,
    val node: Int
)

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