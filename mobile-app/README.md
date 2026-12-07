# Kaja POS - App Móvil (Kotlin Multiplatform)

## Estructura del Proyecto

```
mobile-app/
├── build.gradle.kts
├── settings.gradle.kts
├── libs.versions.toml
├── androidApp/
│   ├── build.gradle.kts
│   ├── src/main/AndroidManifest.xml
│   └── src/main/java/com/kaja/pos/mobile/MainActivity.kt
├── iosApp/
│   └── build.gradle.kts
└── shared/
    ├── build.gradle.kts
    └── src/
        ├── commonMain/kotlin/com/kaja/pos/
        │   ├── models/DataModels.kt
        │   ├── network/ApiClient.kt
        │   ├── p2p/P2pManager.kt
        │   ├── security/SecurityManager.kt
        │   ├── domain/UseCases.kt
        │   └── ui/
        │       ├── MainScreens.kt
        │       └── KajaPosApp.kt
        ├── androidMain/kotlin/
        └── iosMain/kotlin/
```

## Requisitos Previos

- **Android Studio** (para compilar Android)
- **Xcode 15+** (para compilar iOS, solo macOS)
- **JDK 17**
- **Gradle 8.2+**

## Compilación

### Android
```bash
cd mobile-app
./gradlew :androidApp:assembleDebug
```

### iOS (solo macOS)
```bash
cd mobile-app
./gradlew :iosApp:embedAndSignAppleFrameworkForXcode
```

## Arquitectura

### Capas
1. **models** - Modelos de datos con serialización JSON (Kotlinx Serialization)
2. **network** - Cliente Ktor para comunicación con backend Go
3. **p2p** - Motor P2P con mDNS, WebSocket y sincronización store-and-forward
4. **security** - Firmas ed25519, PIN offline, vinculación con token de un solo uso
5. **domain** - Casos de uso (venta, cierre de turno, sincronización)
6. **ui** - Pantallas Compose Multiplatform (POS, Inventario, Turno, Sincronización)

### Características Principales

- ✅ **Offline-First**: Opera sin internet usando SQLDelight local
- ✅ **P2P Local**: Descubrimiento mDNS y sincronización entre dispositivos
- ✅ **Firmas Criptográficas**: ed25519 para validar paquetes P2P
- ✅ **HLC**: Relojes Lógicos Híbridos para ordenamiento de eventos
- ✅ **Arqueo Ciego**: Cierre de turno sin mostrar totales esperados
- ✅ **Multi-moneda**: Soporte para pagos en diferentes monedas
- ✅ **Vinculación Segura**: Token de un solo uso + PIN offline

## Endpoints del Backend

La app se conecta a: `https://kaja.xprad.com`

Endpoints principales:
- `POST /api/v1/sync/ingest` - Ingresar evento P2P
- `GET /api/v1/sync/pending` - Eventos pendientes
- `GET /api/v1/sync/status` - Estado de sincronización
- `POST /api/v1/sales` - Registrar venta
- `POST /api/v1/shifts/:id/close` - Cerrar turno
- `GET /api/v1/audit/log` - Bitácora de auditoría
- `GET /api/v1/audit/verify-integrity` - Verificar integridad

## Flujo de Vinculación

1. Dueño genera token en el portal web (TTL 15 min)
2. Usuario ingresa token en la app móvil
3. Usuario crea contraseña privada y PIN offline
4. Se genera par de claves ed25519 en el dispositivo
5. Token se invalida (no-repudio)
6. Dispositivo listo para operar P2P y acceder al backend