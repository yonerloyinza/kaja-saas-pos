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