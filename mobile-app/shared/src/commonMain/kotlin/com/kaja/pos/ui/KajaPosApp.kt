package com.kaja.pos.ui

import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import com.kaja.pos.models.*
import com.kaja.pos.network.*
import com.kaja.pos.p2p.*
import com.kaja.pos.security.*
import com.kaja.pos.domain.*
import com.kaja.pos.data.*

// Punto de entrada principal de la aplicación Kaja POS (Retail + Restaurante)
@Composable
fun KajaPosApp() {
    // Servicios
    val coroutineScope = rememberCoroutineScope()
    val securityService = remember { createSecurityService() }
    val activationService = remember { createActivationTokenService() }
    val apiClient = remember { createApiClient("https://kaja.xprad.com", coroutineScope.coroutineContext) }
    val p2pManager = remember { createP2pManager(coroutineScope) }
    val localData = remember { createInMemoryLocalDataSource() }

    // Estado de sesión
    var isDeviceLinked by remember { mutableStateOf(securityService.isDeviceLinked()) }
    var tenantId by remember { mutableStateOf<String?>(null) }
    var userId by remember { mutableStateOf<String?>(null) }
    var role by remember { mutableStateOf<String?>(null) }
    var businessMode by remember { mutableStateOf<String?>(null) }
    var currentScreen by remember { mutableStateOf<Screen>(Screen.Welcome) }
    var syncResult by remember { mutableStateOf<String?>(null) }
    var selectedTable by remember { mutableStateOf<TableEntity?>(null) }

    val useCases = remember {
        createUseCases(
            apiClient = apiClient,
            syncManager = p2pManager,
            localData = localData,
            securityService = securityService,
            activationService = activationService,
            deviceId = securityService.getDeviceId() ?: "device-unknown",
            backendUrl = "https://kaja.xprad.com",
            tenantId = tenantId ?: "",
            userId = userId ?: ""
        )
    }

    // Navegación
    when (currentScreen) {
        Screen.Welcome -> {
            if (isDeviceLinked && tenantId != null) {
                RoleBasedScreen(
                    role = role ?: "CASHIER",
                    businessMode = businessMode ?: "RETAIL",
                    onLogout = {
                        securityService.unlinkDevice()
                        isDeviceLinked = false
                        tenantId = null
                        userId = null
                        role = null
                        businessMode = null
                        currentScreen = Screen.Welcome
                    },
                    onNavigateToPos = { currentScreen = Screen.Pos },
                    onNavigateToInventory = { currentScreen = Screen.Inventory },
                    onNavigateToShift = { currentScreen = Screen.Shift },
                    onNavigateToSync = { currentScreen = Screen.Sync },
                    onNavigateToTables = { currentScreen = Screen.Tables },
                    onNavigateToOrders = { currentScreen = Screen.Orders },
                    onNavigateToKDS = { currentScreen = Screen.KDS },
                    onNavigateToRecipes = { currentScreen = Screen.Recipes }
                )
            } else {
                WelcomeScreen(
                    onNavigateToPos = { currentScreen = Screen.LoginByPin },
                    onNavigateToInventory = {},
                    onNavigateToShift = {},
                    onNavigateToSync = {}
                )
            }
        }
        Screen.LoginByPin -> {
            LoginByPinScreen(
                onLoginSuccess = {
                    tenantId = "tenant-001"
                    userId = "user-001"
                    role = "CASHIER"
                    businessMode = "HYBRID"
                    isDeviceLinked = true
                    currentScreen = Screen.RoleBased
                },
                onBack = { currentScreen = Screen.Welcome }
            )
        }
        Screen.RoleBased -> {
            RoleBasedScreen(
                role = role ?: "CASHIER",
                businessMode = businessMode ?: "RETAIL",
                onLogout = {
                    securityService.unlinkDevice()
                    isDeviceLinked = false
                    tenantId = null
                    userId = null
                    role = null
                    businessMode = null
                    currentScreen = Screen.Welcome
                },
                onNavigateToPos = { currentScreen = Screen.Pos },
                onNavigateToInventory = { currentScreen = Screen.Inventory },
                onNavigateToShift = { currentScreen = Screen.Shift },
                onNavigateToSync = { currentScreen = Screen.Sync },
                onNavigateToTables = { currentScreen = Screen.Tables },
                onNavigateToOrders = { currentScreen = Screen.Orders },
                onNavigateToKDS = { currentScreen = Screen.KDS },
                onNavigateToRecipes = { currentScreen = Screen.Recipes }
            )
        }
        Screen.Pos -> {
            PosScreen(
                onBack = { currentScreen = Screen.RoleBased },
                onSaleCompleted = { sale ->
                    val result = useCases.createSale.execute(sale)
                    currentScreen = Screen.RoleBased
                }
            )
        }
        Screen.Inventory -> {
            InventoryScreen(onBack = { currentScreen = Screen.RoleBased })
        }
        Screen.Shift -> {
            ShiftScreen(
                onBack = { currentScreen = Screen.RoleBased },
                onCloseShift = { shift ->
                    val result = useCases.closeShift.execute(shift)
                    currentScreen = Screen.RoleBased
                }
            )
        }
        Screen.Sync -> {
            SyncScreen(
                onBack = { currentScreen = Screen.RoleBased },
                syncManager = p2pManager,
                onSyncCompleted = {
                    syncResult = "Sincronización completada"
                    currentScreen = Screen.RoleBased
                }
            )
        }
        Screen.Tables -> {
            TableScreen(
                onBack = { currentScreen = Screen.RoleBased },
                onSelectTable = { table ->
                    selectedTable = table
                    currentScreen = Screen.OrderDetail
                }
            )
        }
        Screen.OrderDetail -> {
            val table = selectedTable.value
            if (table != null) {
                OrderScreen(
                    onBack = { currentScreen = Screen.Tables },
                    table = table,
                    onAddItem = { item ->
                        // Agregar ítem a la orden local (en producción conectar a UseCase)
                    },
                    onCloseOrder = {
                        useCases.closeOrderToSale.execute(table.id)
                        currentScreen = Screen.RoleBased
                    }
                )
            } else {
                Column(
                    modifier = Modifier.fillMaxSize().padding(16.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.Center
                ) {
                    Text("No hay mesa seleccionada", style = MaterialTheme.typography.bodyMedium)
                    Button(onClick = { currentScreen = Screen.Tables }) {
                        Text("Volver a mesas")
                    }
                }
            }
        }
        Screen.KDS -> {
            KDSScreen(
                onBack = { currentScreen = Screen.RoleBased },
                onMarkPreparing = { itemId ->
                    useCases.updateOrderItemStatus.execute(itemId, "PREPARING")
                },
                onMarkReady = { itemId ->
                    useCases.updateOrderItemStatus.execute(itemId, "READY")
                },
                onMarkServed = { itemId ->
                    useCases.updateOrderItemStatus.execute(itemId, "SERVED")
                }
            )
        }
        Screen.Recipes -> {
            Column(modifier = Modifier.fillMaxSize().padding(16.dp)) {
                TopAppBar(
                    title = { Text("Recetas") },
                    navigationIcon = { IconButton(onClick = { currentScreen = Screen.RoleBased }) {
                        androidx.compose.material3.Icon(
                            imageVector = androidx.compose.material.icons.Icons.Outlined.ArrowBack,
                            contentDescription = "Volver"
                        )
                    }}
                )
                Text("Gestión de recetas (conectada al backend)",
                    style = MaterialTheme.typography.bodyMedium)
            }
        }
    }
}

// Pantalla de navegación basada en rol
@Composable
fun RoleBasedScreen(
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
    RoleNavigationScreen(
        role = role,
        businessMode = businessMode,
        onLogout = onLogout,
        onNavigateToPos = onNavigateToPos,
        onNavigateToInventory = onNavigateToInventory,
        onNavigateToShift = onNavigateToShift,
        onNavigateToSync = onNavigateToSync,
        onNavigateToTables = onNavigateToTables,
        onNavigateToOrders = onNavigateToOrders,
        onNavigateToKDS = onNavigateToKDS,
        onNavigateToRecipes = onNavigateToRecipes
    )
}

// Enum de pantallas
enum class Screen {
    Welcome, LoginByPin, RoleBased, Main, Pos, Inventory, Shift, Sync, Tables, OrderDetail, KDS, Recipes
}
