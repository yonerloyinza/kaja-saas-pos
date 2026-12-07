package com.kaja.pos.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.*
import com.kaja.pos.models.*
import com.kaja.pos.network.*
import com.kaja.pos.p2p.*
import com.kaja.pos.security.*
import com.kaja.pos.domain.*

// Pantalla principal de bienvenida
@Composable
fun WelcomeScreen(
    onNavigateToPos: () -> Unit,
    onNavigateToInventory: () -> Unit,
    onNavigateToShift: () -> Unit,
    onNavigateToSync: () -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.surface),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        Text(
            text = "KAJA POS",
            style = MaterialTheme.typography.displayLarge,
            color = MaterialTheme.colorScheme.primary
        )
        Text(
            text = "Sistema Contable y Punto de Venta",
            style = MaterialTheme.typography.bodyLarge,
            color = MaterialTheme.colorScheme.onSurfaceVariant
        )
        Spacer(modifier = Modifier.height(40.dp))

        Button(
            onClick = onNavigateToPos,
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
        ) {
            Text("Nueva Venta")
        }
        Spacer(modifier = Modifier.height(12.dp))

        Button(
            onClick = onNavigateToInventory,
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.secondaryContainer)
        ) {
            Text("Inventario")
        }
        Spacer(modifier = Modifier.height(12.dp))

        Button(
            onClick = onNavigateToShift,
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.tertiaryContainer)
        ) {
            Text("Turno / Cierre")
        }
        Spacer(modifier = Modifier.height(12.dp))

        Button(
            onClick = onNavigateToSync,
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.errorContainer)
        ) {
            Text("Sincronización P2P")
        }
    }
}

// Pantalla de POS (venta)
@Composable
fun PosScreen(
    onBack: () -> Unit,
    onSaleCompleted: (Sale) -> Unit
) {
    var selectedItems by remember { mutableStateOf(mutableListOf<String>()) }
    var totalAmount by remember { mutableStateOf(0.0) }

    Column(
        modifier = Modifier.fillMaxSize().padding(16.dp)
    ) {
        TopAppBar(
            title = { Text("POS - Nueva Venta") },
            navigationIcon = {
                IconButton(onClick = onBack) {
                    androidx.compose.material3.Icon(
                        imageVector = androidx.compose.material.icons.Icons.Outlined.ArrowBack,
                        contentDescription = "Volver"
                    )
                }
            },
            colors = TopAppBarDefaults.topAppBarColors(
                containerColor = MaterialTheme.colorScheme.primary,
                contentColor = MaterialTheme.colorScheme.onPrimary
            )
        )

        // Lista de items
        LazyColumn(
            modifier = Modifier.weight(1f)
        ) {
            item {
                Text(
                    text = "Productos",
                    style = MaterialTheme.typography.titleMedium
                )
            }
            items(listOf("Leche", "Pan", "Huevos", "Café", "Azúcar", "Arroz")) { item ->
                Card(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(vertical = 4.dp)
                        .clickable { selectedItems.add(item); totalAmount += 2.5 },
                    colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceVariant)
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth().padding(16.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Text(text = item, style = MaterialTheme.typography.bodyLarge)
                        Spacer(modifier = Modifier.weight(1f))
                        Text(text = "$2.50", style = MaterialTheme.typography.bodyMedium)
                        Button(onClick = { selectedItems.add(item); totalAmount += 2.5 }) {
                            Text("+")
                        }
                    }
                }
            }
        }

        // Total
        Row(
            modifier = Modifier.fillMaxWidth().padding(vertical = 16.dp),
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Text(text = "Total:", style = MaterialTheme.typography.titleLarge)
            Text(
                text = "$${"%.2f".format(totalAmount)}",
                style = MaterialTheme.typography.titleLarge.copy(
                    color = MaterialTheme.colorScheme.primary,
                    fontWeight = androidx.compose.ui.text.font.FontWeight.Bold
                )
            )
        }

        // Botón completar venta
        Button(
            onClick = {
                val sale = Sale(
                    id = java.util.UUID.randomUUID().toString(),
                    branchId = "branch-001",
                    totalAmount = totalAmount,
                    status = "completed"
                )
                onSaleCompleted(sale)
            },
            enabled = totalAmount > 0,
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
        ) {
            Text("Completar Venta")
        }
    }
}

// Pantalla de inventario
@Composable
fun InventoryScreen(
    onBack: () -> Unit
) {
    Column(
        modifier = Modifier.fillMaxSize().padding(16.dp)
    ) {
        TopAppBar(
            title = { Text("Inventario") },
            navigationIcon = {
                IconButton(onClick = onBack) {
                    androidx.compose.material3.Icon(
                        imageVector = androidx.compose.material.icons.Icons.Outlined.ArrowBack,
                        contentDescription = "Volver"
                    )
                }
            },
            colors = TopAppBarDefaults.topAppBarColors(
                containerColor = MaterialTheme.colorScheme.primary,
                contentColor = MaterialTheme.colorScheme.onPrimary
            )
        )

        LazyColumn(
            modifier = Modifier.fillMaxSize()
        ) {
            item {
                Text(
                    text = "Productos en Inventario",
                    style = MaterialTheme.typography.titleMedium
                )
            }
            items(listOf("Leche - 12 unidades", "Pan - 24 unidades", "Huevos - 60 unidades", "Café - 8 unidades")) { item ->
                Card(
                    modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
                    colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceVariant)
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth().padding(16.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Text(text = item, style = MaterialTheme.typography.bodyLarge)
                        Spacer(modifier = Modifier.weight(1f))
                        Text(text = "Stock: OK", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.primary)
                    }
                }
            }
        }
    }
}

// Pantalla de turno
@Composable
fun ShiftScreen(
    onBack: () -> Unit,
    onCloseShift: (Shift) -> Unit
) {
    var isOpen by remember { mutableStateOf(true) }

    Column(
        modifier = Modifier.fillMaxSize().padding(16.dp)
    ) {
        TopAppBar(
            title = { Text("Turno de Caja") },
            navigationIcon = {
                IconButton(onClick = onBack) {
                    androidx.compose.material3.Icon(
                        imageVector = androidx.compose.material.icons.Icons.Outlined.ArrowBack,
                        contentDescription = "Volver"
                    )
                }
            },
            colors = TopAppBarDefaults.topAppBarColors(
                containerColor = MaterialTheme.colorScheme.primary,
                contentColor = MaterialTheme.colorScheme.onPrimary
            )
        )

        Column(
            modifier = Modifier.fillMaxSize(),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.Center
        ) {
            if (isOpen) {
                Icon(
                    imageVector = androidx.compose.material.icons.Icons.Filled.AccessTime,
                    contentDescription = "Turno Abierto",
                    tint = MaterialTheme.colorScheme.primary,
                    modifier = Modifier.size(64.dp)
                )
                Text(
                    text = "Turno Abierto",
                    style = MaterialTheme.typography.headlineMedium,
                    color = MaterialTheme.colorScheme.primary
                )
                Text(
                    text = "Fondo inicial: $100.00",
                    style = MaterialTheme.typography.bodyLarge
                )
                Spacer(modifier = Modifier.height(24.dp))

                Button(
                    onClick = {
                        val shift = Shift(
                            id = java.util.UUID.randomUUID().toString(),
                            branchId = "branch-001",
                            initialCashAmount = 100.0,
                            blindClose = true
                        )
                        onCloseShift(shift)
                    },
                    colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.error)
                ) {
                    Text("Cerrar Turno (Arqueo Ciego)")
                }
            } else {
                Icon(
                    imageVector = androidx.compose.material.icons.Icons.Filled.CheckCircle,
                    contentDescription = "Turno Cerrado",
                    tint = MaterialTheme.colorScheme.primary,
                    modifier = Modifier.size(64.dp)
                )
                Text(
                    text = "Turno Cerrado",
                    style = MaterialTheme.typography.headlineMedium,
                    color = MaterialTheme.colorScheme.primary
                )
                Text(
                    text = "Efectivo final: $145.50",
                    style = MaterialTheme.typography.bodyLarge
                )
                Text(
                    text = "Diferencia: +$5.50",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.success
                )
            }
        }
    }
}

// Pantalla de sincronización P2P
@Composable
fun SyncScreen(
    onBack: () -> Unit,
    syncManager: com.kaja.pos.p2p.P2pSyncManager,
    onSyncCompleted: () -> Unit
) {
    var syncing by remember { mutableStateOf(false) }
    var syncResult by remember { mutableStateOf<String?>(null) }

    Column(
        modifier = Modifier.fillMaxSize().padding(16.dp)
    ) {
        TopAppBar(
            title = { Text("Sincronización P2P") },
            navigationIcon = {
                IconButton(onClick = onBack) {
                    androidx.compose.material3.Icon(
                        imageVector = androidx.compose.material.icons.Icons.Outlined.ArrowBack,
                        contentDescription = "Volver"
                    )
                }
            },
            colors = TopAppBarDefaults.topAppBarColors(
                containerColor = MaterialTheme.colorScheme.primary,
                contentColor = MaterialTheme.colorScheme.onPrimary
            )
        )

        Column(
            modifier = Modifier.fillMaxSize(),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.Center
        ) {
            Text(
                text = "Dispositivos cercanos: 2",
                style = MaterialTheme.typography.titleMedium
            )
            Spacer(modifier = Modifier.height(16.dp))

            // Lista de dispositivos
            LazyColumn(
                modifier = Modifier.fillMaxWidth().height(120.dp)
            ) {
                items(listOf("Caja 1 - 192.168.1.10", "Caja 2 - 192.168.1.11")) { device ->
                    Card(
                        modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
                        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceVariant)
                    ) {
                        Row(
                            modifier = Modifier.fillMaxWidth().padding(16.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Text(text = device, style = MaterialTheme.typography.bodyMedium)
                            Spacer(modifier = Modifier.weight(1f))
                            Icon(
                                imageVector = androidx.compose.material.icons.Icons.Filled.Wifi,
                                contentDescription = "Conectado",
                                tint = MaterialTheme.colorScheme.primary
                            )
                        }
                    }
                }
            }

            Spacer(modifier = Modifier.height(24.dp))

            Button(
                onClick = {
                    syncing = true
                    // Simular sincronización
                    syncResult = "Sincronización completada: 5 eventos enviados"
                    syncing = false
                    onSyncCompleted()
                },
                enabled = !syncing,
                colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
            ) {
                if (syncing) {
                    CircularProgressIndicator(modifier = Modifier.size(20.dp))
                } else {
                    Text("Sincronizar con dispositivos cercanos")
                }
            }

            syncResult?.let {
                Spacer(modifier = Modifier.height(16.dp))
                Text(
                    text = it,
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.primary
                )
            }
        }
    }
}

// ============================================================
// Pantalla de login por PIN (restaurante/retail)
// ============================================================
@Composable
fun LoginByPinScreen(
    onLoginSuccess: () -> Unit,
    onBack: () -> Unit
) {
    var pin by remember { mutableStateOf("") }
    var error by remember { mutableStateOf<String?>(null) }
    var loading by remember { mutableStateOf(false) }

    Column(
        modifier = Modifier.fillMaxSize().padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        Text(
            text = "Ingreso rápido",
            style = MaterialTheme.typography.headlineMedium
        )
        Spacer(modifier = Modifier.height(8.dp))
        Text(
            text = "Ingrese su PIN de 4-6 dígitos",
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant
        )
        Spacer(modifier = Modifier.height(24.dp))

        error?.let { msg ->
            Text(text = msg, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.error)
            Spacer(modifier = Modifier.height(12.dp))
        }

        TextField(
            value = pin,
            onValueChange = { pin = it },
            label = { Text("PIN") },
            maxLength = 6,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
            singleLine = true,
            modifier = Modifier.fillMaxWidth()
        )
        Spacer(modifier = Modifier.height(24.dp))

        Button(
            onClick = {
                loading = true
                // Simular validación de PIN
                if (pin.length >= 4) {
                    loading = false
                    onLoginSuccess()
                } else {
                    loading = false
                    error = "PIN inválido"
                }
            },
            enabled = !loading && pin.isNotEmpty(),
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
        ) {
            if (loading) CircularProgressIndicator(modifier = Modifier.size(20.dp)) else Text("Ingresar")
        }
        Spacer(modifier = Modifier.height(16.dp))
        Button(onClick = onBack, colors = ButtonDefaults.buttonColors()) {
            Text("Volver")
        }
    }
}

// ============================================================
// Navegación principal por rol (después de autenticar)
// ============================================================
@Composable
fun RoleNavigationScreen(
    role: String,
    businessMode: String,
    onLogout: () -> Unit,
    onNavigateToPos: () -> Unit,
    onNavigateToInventory: () -> Unit,
    onNavigateToShift: () -> Unit,
    onNavigateToSync: () -> Unit,
    onNavigateToTables: () -> Unit,
    onNavigateToOrders: () -> Unit,
    onNavigateToKDS: () -> Unit,
    onNavigateToRecipes: () -> Unit
) {
    Column(
        modifier = Modifier.fillMaxSize().padding(16.dp)
    ) {
        Text(
            text = "Panel de $role",
            style = MaterialTheme.typography.headlineMedium
        )
        Spacer(modifier = Modifier.height(24.dp))

        // Accesos según rol
        when (role) {
            "ADMIN", "CASHIER", "owner", "administrativo" -> {
                POSQuickActions(
                    onNavigateToPos = onNavigateToPos,
                    onNavigateToInventory = onNavigateToInventory,
                    onNavigateToShift = onNavigateToShift,
                    onNavigateToSync = onNavigateToSync,
                    showRestaurant = businessMode != "RETAIL",
                    onNavigateToTables = onNavigateToTables,
                    onNavigateToOrders = onNavigateToOrders,
                    onNavigateToRecipes = onNavigateToRecipes
                )
            }
            "WAITER" -> {
                WaiterActions(
                    onNavigateToTables = onNavigateToTables,
                    onNavigateToOrders = onNavigateToOrders
                )
            }
            "KITCHEN" -> {
                KitchenActions(onNavigateToKDS = onNavigateToKDS)
            }
            "WAREHOUSE" -> {
                WarehouseActions(onNavigateToInventory = onNavigateToInventory)
            }
            else -> {
                POSQuickActions(
                    onNavigateToPos = onNavigateToPos,
                    onNavigateToInventory = onNavigateToInventory,
                    onNavigateToShift = onNavigateToShift,
                    onNavigateToSync = onNavigateToSync,
                    showRestaurant = businessMode != "RETAIL",
                    onNavigateToTables = onNavigateToTables,
                    onNavigateToOrders = onNavigateToOrders,
                    onNavigateToRecipes = onNavigateToRecipes
                )
            }
        }

        Spacer(modifier = Modifier.height(32.dp))
        Button(
            onClick = onLogout,
            colors = ButtonDefaults.buttonColors(containerColor = Color.Red)
        ) {
            Text("Cerrar sesión")
        }
    }
}

// Accesos rápidos POS (cajero/admin)
@Composable
private fun POSQuickActions(
    onNavigateToPos: () -> Unit,
    onNavigateToInventory: () -> Unit,
    onNavigateToShift: () -> Unit,
    onNavigateToSync: () -> Unit,
    showRestaurant: Boolean,
    onNavigateToTables: () -> Unit,
    onNavigateToOrders: () -> Unit,
    onNavigateToRecipes: () -> Unit
) {
    LazyColumn(
        modifier = Modifier.fillMaxWidth()
    ) {
        item {
            Text("Punto de Venta", style = MaterialTheme.typography.titleMedium)
            Spacer(modifier = Modifier.height(8.dp))
        }
        item {
            Button(onClick = onNavigateToPos, modifier = Modifier.fillMaxWidth(),
                colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
            ) { Text("🛒 Nueva Venta") }
        }
        Spacer(modifier = Modifier.height(12.dp))
        item {
            Button(onClick = onNavigateToInventory, modifier = Modifier.fillMaxWidth(),
                colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.secondaryContainer)
            ) { Text("📦 Inventario") }
        }
        Spacer(modifier = Modifier.height(12.dp))
        item {
            Button(onClick = onNavigateToShift, modifier = Modifier.fillMaxWidth(),
                colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.tertiaryContainer)
            ) { Text("🕐 Turno / Cierre") }
        }
        Spacer(modifier = Modifier.height(12.dp))
        item {
            Button(onClick = onNavigateToSync, modifier = Modifier.fillMaxWidth(),
                colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.errorContainer)
            ) { Text("🔄 Sincronización P2P") }
        }

        if (showRestaurant) {
            Spacer(modifier = Modifier.height(24.dp))
            item {
                Text("Restaurante / Gastronomía", style = MaterialTheme.typography.titleMedium)
                Spacer(modifier = Modifier.height(8.dp))
            }
            item {
                Button(onClick = onNavigateToTables, modifier = Modifier.fillMaxWidth(),
                    colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
                ) { Text("🪑 Mesas") }
            }
            Spacer(modifier = Modifier.height(12.dp))
            item {
                Button(onClick = onNavigateToOrders, modifier = Modifier.fillMaxWidth(),
                    colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.secondaryContainer)
                ) { Text("📋 Órdenes / Comandas") }
            }
            Spacer(modifier = Modifier.height(12.dp))
            item {
                Button(onClick = onNavigateToRecipes, modifier = Modifier.fillMaxWidth(),
                    colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.tertiaryContainer)
                ) { Text("👨‍🍳 Recetas") }
            }
        }
    }
}

// Accesos mesero
@Composable
private fun WaiterActions(
    onNavigateToTables: () -> Unit,
    onNavigateToOrders: () -> Unit
) {
    LazyColumn(modifier = Modifier.fillMaxWidth()) {
        item {
            Text("Mesero", style = MaterialTheme.typography.titleMedium)
            Spacer(modifier = Modifier.height(8.dp))
        }
        item {
            Button(onClick = onNavigateToTables, modifier = Modifier.fillMaxWidth(),
                colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
            ) { Text("🪑 Mapa de Mesas") }
        }
        Spacer(modifier = Modifier.height(12.dp))
        item {
            Button(onClick = onNavigateToOrders, modifier = Modifier.fillMaxWidth(),
                colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.secondaryContainer)
            ) { Text("📋 Tomar Pedido") }
        }
    }
}

// Accesos cocina (KDS)
@Composable
private fun KitchenActions(onNavigateToKDS: () -> Unit) {
    Column(modifier = Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
        Text("Cocina / KDS", style = MaterialTheme.typography.titleMedium)
        Spacer(modifier = Modifier.height(24.dp))
        Button(onClick = onNavigateToKDS, modifier = Modifier.fillMaxWidth(),
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
        ) { Text("👨‍🍳 Ver Cocina (KDS)") }
    }
}

// Accesos almacén
@Composable
private fun WarehouseActions(onNavigateToInventory: () -> Unit) {
    Column(modifier = Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
        Text("Almacén", style = MaterialTheme.typography.titleMedium)
        Spacer(modifier = Modifier.height(24.dp))
        Button(onClick = onNavigateToInventory, modifier = Modifier.fillMaxWidth(),
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
        ) { Text("📦 Gestionar Inventario") }
    }
}

// ============================================================
// Pantalla de Mesas (mapa)
// ============================================================
@Composable
fun TableScreen(
    onBack: () -> Unit,
    onSelectTable: (TableEntity) -> Unit
) {
    var tables by remember { mutableStateOf(listOf<TableEntity>()) }

    Column(modifier = Modifier.fillMaxSize().padding(16.dp)) {
        TopAppBar(
            title = { Text("Mesas") },
            navigationIcon = { IconButton(onClick = onBack) {
                androidx.compose.material3.Icon(
                    imageVector = androidx.compose.material.icons.Icons.Outlined.ArrowBack,
                    contentDescription = "Volver"
                )
            }},
            colors = TopAppBarDefaults.topAppBarColors(
                containerColor = MaterialTheme.colorScheme.primary,
                contentColor = MaterialTheme.colorScheme.onPrimary
            )
        )

        LazyGrid(
            columns = GridCells.Fixed(3),
            modifier = Modifier.fillMaxSize()
        ) {
            items(tables) { table ->
                val isOccupied = table.status == "occupied"
                Card(
                    modifier = Modifier.size(120.dp, 100.dp),
                    colors = CardDefaults.cardColors(
                        containerColor = if (isOccupied) MaterialTheme.colorScheme.errorContainer
                        else MaterialTheme.colorScheme.surfaceVariant
                    ),
                    onClick = { onSelectTable(table) }
                ) {
                    Column(
                        modifier = Modifier.fillMaxSize(),
                        horizontalAlignment = Alignment.CenterHorizontally,
                        verticalArrangement = Arrangement.Center
                    ) {
                        Icon(
                            imageVector = if (isOccupied)
                                androidx.compose.material.icons.Icons.Filled.Table
                            else androidx.compose.material.icons.Icons.Outlined.Table,
                            contentDescription = "Mesa ${table.number}",
                            tint = if (isOccupied) MaterialTheme.colorScheme.error
                            else MaterialTheme.colorScheme.primary
                        )
                        Text(text = "Mesa ${table.number}", style = MaterialTheme.typography.bodyMedium)
                        Text(text = table.status, style = MaterialTheme.typography.bodySmall,
                            color = if (isOccupied) MaterialTheme.colorScheme.error
                            else MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
        }
    }
}

// ============================================================
// Pantalla de Orden / Comanda
// ============================================================
@Composable
fun OrderScreen(
    onBack: () -> Unit,
    table: TableEntity?,
    onAddItem: (OrderItemEntity) -> Unit,
    onCloseOrder: () -> Unit
) {
    var items by remember { mutableStateOf(listOf<OrderItemEntity>()) }
    var total by remember { mutableStateOf(0.0) }

    Column(modifier = Modifier.fillMaxSize().padding(16.dp)) {
        TopAppBar(
            title = { Text("Orden - Mesa ${table?.number ?: "?"}") },
            navigationIcon = { IconButton(onClick = onBack) {
                androidx.compose.material3.Icon(
                    imageVector = androidx.compose.material.icons.Icons.Outlined.ArrowBack,
                    contentDescription = "Volver"
                )
            }},
            colors = TopAppBarDefaults.topAppBarColors(
                containerColor = MaterialTheme.colorScheme.primary,
                contentColor = MaterialTheme.colorScheme.onPrimary
            )
        )

        Row(modifier = Modifier.fillMaxWidth().padding(vertical = 8.dp)) {
            Text(text = "Productos", style = MaterialTheme.typography.titleMedium)
            Spacer(modifier = Modifier.weight(1f))
            Text(text = "Total: $${"%.2f".format(total)}", style = MaterialTheme.typography.titleLarge.copy(
                fontWeight = androidx.compose.ui.text.font.FontWeight.Bold,
                color = MaterialTheme.colorScheme.primary
            ))
        }

        LazyColumn(modifier = Modifier.weight(1f)) {
            items(items) { item ->
                Row(
                    modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Column {
                        Text(text = item.inventoryId, style = MaterialTheme.typography.bodyMedium)
                        Text(text = item.notes ?: "", style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    Spacer(modifier = Modifier.weight(1f))
                    Text(text = "${item.quantity} x $${"%.2f".format(item.unitPrice)}",
                        style = MaterialTheme.typography.bodyMedium)
                    Chip(
                        onClick = { },
                        label = { Text(item.status) },
                        colors = ChipDefaults.colors(containerColor = when (item.status) {
                            "PENDING" -> MaterialTheme.colorScheme.secondaryContainer
                            "PREPARING" -> MaterialTheme.colorScheme.primaryContainer
                            "READY" -> MaterialTheme.colorScheme.successContainer
                            "SERVED" -> MaterialTheme.colorScheme.surfaceVariant
                            else -> MaterialTheme.colorScheme.surfaceVariant
                        })
                    )
                }
            }
        }

        Spacer(modifier = Modifier.height(16.dp))
        Button(
            onClick = onCloseOrder,
            modifier = Modifier.fillMaxWidth(),
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
        ) { Text("Cerrar cuenta y cobrar") }
    }
}

// ============================================================
// Pantalla KDS (Cocina)
// ============================================================
@Composable
fun KDSScreen(
    onBack: () -> Unit,
    onMarkPreparing: (String) -> Unit,
    onMarkReady: (String) -> Unit,
    onMarkServed: (String) -> Unit
) {
    var items by remember { mutableStateOf(listOf<OrderItemEntity>()) }

    Column(modifier = Modifier.fillMaxSize().padding(16.dp)) {
        TopAppBar(
            title = { Text("Cocina - KDS") },
            navigationIcon = { IconButton(onClick = onBack) {
                androidx.compose.material3.Icon(
                    imageVector = androidx.compose.material.icons.Icons.Outlined.ArrowBack,
                    contentDescription = "Volver"
                )
            }},
            colors = TopAppBarDefaults.topAppBarColors(
                containerColor = MaterialTheme.colorScheme.primary,
                contentColor = MaterialTheme.colorScheme.onPrimary
            )
        )

        Text(text = "Órdenes en cocina", style = MaterialTheme.typography.titleMedium)
        Spacer(modifier = Modifier.height(16.dp))

        LazyColumn(modifier = Modifier.fillMaxSize()) {
            items(items.filter { it.status == "PENDING" || it.status == "PREPARING" }) { item ->
                Card(
                    modifier = Modifier.fillMaxWidth().padding(vertical = 6.dp),
                    colors = CardDefaults.cardColors(
                        containerColor = if (item.status == "PREPARING")
                            MaterialTheme.colorScheme.primaryContainer
                        else MaterialTheme.colorScheme.surfaceVariant
                    )
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth().padding(16.dp),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Column {
                            Text(text = item.inventoryId, style = MaterialTheme.typography.bodyLarge)
                            Text(text = item.notes ?: "", style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant)
                            Text(text = "Orden: ${item.orderId}", style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                        Row {
                            if (item.status == "PENDING") {
                                Button(onClick = { onMarkPreparing(item.id) },
                                    colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
                                ) { Text("En Cocina") }
                            }
                            if (item.status == "PREPARING") {
                                Button(onClick = { onMarkReady(item.id) },
                                    colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.secondary)
                                ) { Text("Listo") }
                            }
                            if (item.status == "READY") {
                                Button(onClick = { onMarkServed(item.id) },
                                    colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.tertiary)
                                ) { Text("Entregado") }
                            }
                        }
                    }
                }
            }
        }
    }
}