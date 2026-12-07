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

// Punto de entrada principal de la aplicación Kaja POS
@Composable
fun KajaPosApp() {
    // Inicializar servicios
    val coroutineScope = rememberCoroutineScope()
    val securityService = remember { createSecurityService() }
    val activationService = remember { createActivationTokenService() }
    val apiClient = remember { createApiClient("https://kaja.xprad.com", coroutineScope.coroutineContext) }
    val p2pManager = remember { createP2pManager(coroutineScope) }
    
    val useCases = remember {
        createUseCases(apiClient, p2pManager, securityService, activationService)
    }

    // Estado de navegación
    var currentScreen by remember { mutableStateOf(Screen.Welcome) }
    var isDeviceLinked by remember { mutableStateOf(securityService.isDeviceLinked()) }
    var syncResult by remember { mutableStateOf<String?>(null) }

    // Navegación
    when (currentScreen) {
        Screen.Welcome -> {
            if (isDeviceLinked) {
                MainScreen(
                    onNavigateToPos = { currentScreen = Screen.Pos },
                    onNavigateToInventory = { currentScreen = Screen.Inventory },
                    onNavigateToShift = { currentScreen = Screen.Shift },
                    onNavigateToSync = { currentScreen = Screen.Sync },
                    onLogout = {
                        securityService.unlinkDevice()
                        isDeviceLinked = false
                        currentScreen = Screen.Welcome
                    }
                )
            } else {
                WelcomeScreen(
                    onNavigateToPos = {},
                    onNavigateToInventory = {},
                    onNavigateToShift = {},
                    onNavigateToSync = {}
                )
            }
        }
        Screen.Pos -> {
            PosScreen(
                onBack = { currentScreen = Screen.Main },
                onSaleCompleted = { sale ->
                    val result = useCases.createSale.execute(sale)
                    currentScreen = Screen.Main
                }
            )
        }
        Screen.Inventory -> {
            InventoryScreen(onBack = { currentScreen = Screen.Main })
        }
        Screen.Shift -> {
            ShiftScreen(
                onBack = { currentScreen = Screen.Main },
                onCloseShift = { shift ->
                    val result = useCases.closeShift.execute(shift)
                    currentScreen = Screen.Main
                }
            )
        }
        Screen.Sync -> {
            SyncScreen(
                onBack = { currentScreen = Screen.Main },
                syncManager = p2pManager,
                onSyncCompleted = {
                    syncResult = "Sincronización completada"
                    currentScreen = Screen.Main
                }
            )
        }
    }
}

// Pantalla principal (después de vincular)
@Composable
fun MainScreen(
    onNavigateToPos: () -> Unit,
    onNavigateToInventory: () -> Unit,
    onNavigateToShift: () -> Unit,
    onNavigateToSync: () -> Unit,
    onLogout: () -> Unit
) {
    Column(
        modifier = Modifier.fillMaxSize().padding(16.dp)
    ) {
        Text(
            text = "Bienvenido a Kaja POS",
            style = MaterialTheme.typography.headlineMedium
        )
        Spacer(modifier = Modifier.height(24.dp))
        
        Text(
            text = "Seleccione una opción:",
            style = MaterialTheme.typography.bodyMedium
        )
        Spacer(modifier = Modifier.height(16.dp))
        
        Button(
            onClick = onNavigateToPos,
            modifier = Modifier.fillMaxWidth(),
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.primary)
        ) {
            Text("🛒 Nueva Venta")
        }
        Spacer(modifier = Modifier.height(12.dp))
        
        Button(
            onClick = onNavigateToInventory,
            modifier = Modifier.fillMaxWidth(),
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.secondaryContainer)
        ) {
            Text("📦 Inventario")
        }
        Spacer(modifier = Modifier.height(12.dp))
        
        Button(
            onClick = onNavigateToShift,
            modifier = Modifier.fillMaxWidth(),
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.tertiaryContainer)
        ) {
            Text("🕐 Turno / Cierre")
        }
        Spacer(modifier = Modifier.height(12.dp))
        
        Button(
            onClick = onNavigateToSync,
            modifier = Modifier.fillMaxWidth(),
            colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.errorContainer)
        ) {
            Text("🔄 Sincronización P2P")
        }
        Spacer(modifier = Modifier.height(24.dp))
        
        Button(
            onClick = onLogout,
            colors = ButtonDefaults.buttonColors(containerColor = Color.Red)
        ) {
            Text("Cerrar Sesión")
        }
    }
}

// Enum de pantallas
enum class Screen {
    Welcome, Main, Pos, Inventory, Shift, Sync
}