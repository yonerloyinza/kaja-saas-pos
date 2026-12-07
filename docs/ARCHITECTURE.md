# Documentación de Arquitectura: Sistema Contable POS SaaS Offline-First P2P

**Basado en:** Arquitectura definitva para conectividad intermitente con modo P2P como red local de alta disponibilidad, manteniendo al Backend en Go + PostgreSQL como la Única Fuente de la Verdad (SSOT).

## Versión: 1.0.0
**Fecha:** 2026-12-07
**Autor:** Arquitecto de Software Senior
**Estado:** Documento base para ingeniería distribuida

---

## 1. Stack Tecnológico

### 1.1 Aplicación Cliente (POS & Gestión)
- **Framework:** Kotlin Multiplatform (KMP) + Compose Multiplatform
- **UI/UX:** Diseño moderno, renderizado rápido, optimizado para táctil en punto de venta
- **Persistencia Local:** SQLDelight (preferido) o Room KMP
- **Patrón de Sincronización:** Event Sourcing / Outbox Log con Hybrid Logical Clocks (HLC)
- **Motor de Comunicación P2P:**
  - Descubrimiento automático en red local/hotspot mediante mDNS / NSD
  - Servidor/cliente HTTP + WebSockets embebido con Ktor
  - Soporte opcional: Wi-Fi Direct / Bluetooth LE para intercambio de paquetes ligeros
- **Cifrado:** Extremo a extremo (TLS/AES) autenticado con credenciales del mismo tenant_id

### 1.2 Almacenamiento Estratégico en Dispositivos (Feature Key)
- **Capacidad de Respaldo Offline:** Cada dispositivo KMP guarda estratégicamente toda la información de sus negocios localmente
- **Modo "Mula de Datos" / Store-and-Forward:** Los dispositivos operan como nodos de alta disponibilidad que acumulan todas las transacciones, ventas, inventario y movimientos de caja incluso sin conexión a internet
- **Recuperación Ante Desastres:** Si el backend Go falla o se pierde la conexión por periodos extendidos, los dispositivos pueden:
  - Sincronizarse entre sí directo P2P
  - Recontactar al backend cuando esté disponible nuevamente
  - Restaurar el estado oficial desde los eventos almacenados localmente
- **Sin intervención del usuario:** El sistema detecta automáticamente cuándo el backend está disponible y sube los paquetes firmados criptográficamente sin que el usuario tenga que hacer nada especial
- **Capacidad de recuperación cruzada:** Si un dispositivo se daña, se pierde o se roba, los datos permanecen en los demás dispositivos de la misma sucursal y pueden sincronizarse con un dispositivo de reemplazo

### 1.3 Backend & Web SaaS (Única Fuente de la Verdad)
- **Lenguaje:** Go (Golang) 1.22+
- **ORM:** GORM o Ent (elige uno y sé consistente)
- **API Segura:** Middleware Global ValidationPipe con whitelist, forbidNonWhitelisted, transform
- **Manejo de Errores:** GlobalExceptionFilter para respuestas estandarizadas de error
- **Seguridad HTTP:** Helmet, CORS configurado, Throttler para límite de tasa
- **Health Checks:** @nestjs/terminus (si se usa NestJS como capa) o checks nativos de Go
- **Cierre Graceful:** enableShutdownHooks() para shutdown ordenado

### 1.4 Base de Datos Central
- **Motor:** PostgreSQL 16
- **Aislamiento Multi-tenant:** Columna tenant_id en todas las tablas críticas
- **Seguridad a Nivel de Fila:** Row-Level Security (RLS) policies
- **Extensión:** pgcrypto para operaciones criptográficas dentro de BD
- **WAL:** Configurado para integridad de datos

---

## 2. Arquitectura P2P Avanzada

### Regla de Oro
Toda transacción P2P es **provisional/local** hasta ser validada, ordenada y consolidada por el Backend en Go.

### 2.1 Capacidades P2P por Escenario

#### 2.1.1 Sincronización Multi-Caja en Tiempo Real (Mismo Local)
- **Escenario:** 2+ teléfonos/tablets cobrando en una misma tienda sin internet
- **Mecanismo:** Descubrimiento P2P vía mDNS, establecimiento de conexión HTTP/Ktor entre dispositivos
- **Datos sincronizados al instante:** Ventas, actualizaciones de stock, movimientos de caja
- **Objetivo:** Evitar vender un producto agotado (consistencia local en tiempo real)

#### 2.1.2 Modo "Mula de Datos" / Relevo Oportunista (Store-and-Forward Relay)
- **Escenario:** El dispositivo del cajero no tiene datos móviles, pero el teléfono del dueño/admin se acerca al local
- **Flujo:**
  1. Dispositivos se sincronizan vía P2P automáticamente al detectarse en la misma red local
  2. El dispositivo con conexión a internet actúa como **gateway**
  3. Sube al backend Go los paquetes cifrados de la sucursal (ventas, cierres, bitácora)
  4. **Restricción criptográfica:** El portador no puede alterar ni una sola cifra (firmas digitales verificadas por Go)
- **Tecnología:** Ktor embebido con rutas privadas por tenant_id

#### 2.1.3 Aprobación Local de Acciones Críticas (Supervisor P2P)
- **Escenario:** Cajero necesita hacer una anulación, devolución o descuento especial sin internet
- **Flujo:**
  1. Cajero solicita autorización vía P2P al teléfono del dueño/admin presente en el local
  2. Supervisor firma la aprobación con su contraseña/PIN desde su propio dispositivo
  3. El paquete firmado se sube al backend Go cuando hay conexión
  4. Go valida: firma criptográfica + permisos vigentes del usuario al momento de la acción
- **Seguridad:** Sin firma del supervisor, la acción no puede ser consolidada en SSOT.

#### 2.1.4 Permuta de Turnos Local (P2P Shift Swap)
- **Escenario:** Dos trabajadores en el mismo local solicitan y firman un cambio de turno directamente dispositivo a dispositivo
- **Flujo:**
  1. Trabajador A solicita permuta al dispositivo del Trabajador B vía P2P
  2. Ambos firman con sus respectivos PINes
  3. El cambio se registra en la bitácora append-only con trazabilidad completa
  4. Al sincronizarse con Go, el cambio es oficial y aparece en los dashboards
- **Validación:** PINes de ambos trabajadores + verificación de superposición de turnos en el calendario.

#### 2.1.5 Transferencias de Inventario Verificadas (Despacho y Recepción P2P)
- **Escenario:** Se mueve mercancía de un almacén/local a otro
- **Flujo:**
  1. Dispositivo que despacha envía el manifiesto vía P2P al dispositivo que recibe
  2. Dispositivo receptor confirma la recepción física con firma/PIN
  3. El manifiesto firmado se sube al backend Go para consolidación
  4. Go actualiza el costo promedio ponderado y el stock en ambos locales
- **Conflictos resueltos por Go:** Sobrestock, doble recepción, inventario fantasmas.

#### 2.1.6 Reconciliación en el Backend (Única Fuente de la Verdad)
- **Al llegar a Go/PostgreSQL, el servidor valida:**
  1. Firmas criptográficas de cada paquete P2P
  2. Permisos vigentes del usuario al momento de la acción (verificación en SSOT)
  3. Ordena eventos mediante relojes lógicos (HLC) para mantener orden causal
  4. Detecta y resuelve conflictos:
     - **Sobreventa de stock:** La transacción con HLC anterior gana
     - **Doble cierre:** Se emite warning y se mantiene el primer cierre válido
     - **Conflictos tenant/branch:** Se rechaza automáticamente
  5. Emite el estado oficial definitivo hacia todos los nodos

### 2.2 Protocolos y Formatos

#### 2.2.1 Formato de Paquete P2P
```json
{
  "id": "uuid-v4",
  "tenant_id": "string",
  "branch_id": "string (opcional, nulo para rol Dueño/Admin)",
  "device_id": "string (identificador único del dispositivo KMP)",
  "sender_role": "cashier|admin|owner",
  "event_type": "sale|return|adjustment|shift_swap|inventory_transfer|close_shift",
  "hlc_timestamp": "int64 (Reloj Lógico Híbrido)",
  "payload": "datos estructurados de la transacción",
  "signature": "string (firma ed25519 del contenido firmado)",
  "prev_event_id": "uuid (id del evento anterior en la cadena, para encadenamiento)"
}
```

#### 2.2.2 Mecanismo de HLC (Hybrid Logical Clock)
- Cada dispositivo mantiene un contador local incrementado con cada evento
- Al comunicarse, el dispositivo adopta el máximo de sus HLC + 1
- Esto provee orden total parcial respetando el tiempo físico cuando es relevante
- Go usa HLC para ordenar eventos en la tabla `sync_log` y resolver conflictos

---

## 3. Modelo de Datos

### 3.1 Tablas Esenciales (PostgreSQL)

```sql
-- Tabla de tenants (empresas/negocios)
CREATE TABLE tenants (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(255) NOT NULL,
  subscription_plan VARCHAR(50) NOT NULL DEFAULT 'basic',
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Tabla de branches/sucursales
CREATE TABLE branches (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  address TEXT,
  timezone VARCHAR(50) NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Tabla de devices (dispositivos cliente KMP - CAPACIDAD DE RESPALDO)
CREATE TABLE devices (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE,
  branch_id UUID REFERENCES branches(id) ON DELETE SET NULL,
  device_id VARCHAR(255) NOT NULL UNIQUE, -- ID único del dispositivo KMP
  public_key TEXT NOT NULL, -- Para verificación de firmas P2P
  last_heartbeat TIMESTAMP WITH TIME ZONE,
  status VARCHAR(50) DEFAULT 'offline', -- online|offline|syncing
  -- CAPACIDAD DE RESPALDO: Almacena eventos localmente cuando offline
  offline_event_count INTEGER DEFAULT 0, -- Número de eventos guardados offline
  last_offline_sync TIMESTAMP WITH TIME ZONE, -- Última vez que syncó estando offline
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Tabla de eventos (Event Sourcing / Sync Log)
CREATE TABLE sync_log (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE,
  branch_id UUID REFERENCES branches(id) ON DELETE SET NULL,
  device_id UUID REFERENCES devices(id) ON DELETE SET NULL,
  event_type VARCHAR(50) NOT NULL, -- sale, return, adjustment, shift_swap, etc.
  hlc_timestamp BIGINT NOT NULL, -- Hybrid Logical Clock
  payload JSONB NOT NULL, -- Datos de la transacción en formato estructurado
  signature TEXT NOT NULL, -- Firma ed25519 del dispositivo remitente
  source_device_id UUID REFERENCES devices(id), -- Dispositivo que originó el evento
  status VARCHAR(50) DEFAULT 'pending', -- pending|validated|conflicted|merged
  resolved_at TIMESTAMP WITH TIME ZONE,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  CONSTRAINT unique_event_per_source UNIQUE (tenant_id, event_type, hlc_timestamp)
);

-- ... resto de tablas igual que en la versión anterior
```

### 3.2 Flujo de Respaldo y Recuperación en Dispositivos

```
ETAPA 1: Operación Normal (Con o Sin Internet)
-----------------------------------------------
1. Cajero opera en POS, cada acción genera evento local
2. Evento recibe HLC incrementado y se firma con ed25519 local
3. Evento se almacena en outbox log local (SQLDelight/Room KMP)
4. **CAPACIDAD CRÍTICA:** Si no hay internet, el evento se mantiene en la tabla local
5. El contador `offline_event_count` en la tabla `devices` se incrementa automáticamente
6. El timestamp `last_offline_sync` se actualiza cuando el dispositivo se queda sin conexión

ETAPA 2: Pérdida de Conectividad (Modo Offline)
------------------------------------------------
7. El dispositivo continúa operando normalmente con todos los datos locales
8. Todas las ventas, devoluciones, ajustes de inventario se registran localmente
9. El indicador de sincronización en la UI cambia a "P2P Local Sync" o "Pendientes por subir"
10. **Sin pérdida de datos:** Todas las transacciones se acumulan en la memoria local del dispositivo

ETAPA 3: Recuperación cuando el Backend está Disponible
-------------------------------------------------------
11. Cuando el dispositivo detecta conexión a internet (o el dueño pasa por el local)
12. El sistema automáticamente comienza a subir los paquetes P2P pendientes al backend Go
13. Cada paquete lleva firma ed25519 y HLC timestamp para validación
14. Go valida firmas, permisos, resuelve conflictos con HLC
15. Los eventos validados se marcan como 'merged' en sync_log
16. El contador `offline_event_count` en devices se reinicia a 0
17. **Sin intervención del usuario:** El proceso es completamente automático

ETAPA 4: Recuperación ante Desastre (Device Perdido/Roto)
---------------------------------------------------------
18. Si un dispositivo se pierde, roba o daña, los datos permanecen en:
    - Los demás dispositivos de la misma sucursal (sincronización P2P entre dispositivos)
    - El backend Go (si los eventos fueron subidos antes del incidente)
19. Al configurar un nuevo dispositivo con el mismo tenant_id y branch_id:
    - El sistema detecta los eventos pendientes en los dispositivos restantes
    - Ofrece automáticamente la recuperación de datos sin configuración manual
20. El dueño/admin puede trigger un "re-sync forzado" desde el panel estratégico si es necesario
```

---

## 4. Módulos de Negocio

### 4.1 Multi-empresa y Sucursales
- Cada `tenant` puede tener múltiples `branches`
- Aislamiento por `branch_id` en todas las operaciones
- Reportes consolidados en el portal web del proveedor SaaS

### 4.2 Gestión de Turnos y Cambios
- **Bloques horarios:** Mañana (06:00-14:00), Tarde (14:00-22:00), Completo (06:00-22:00)
- **Permuta:** Validada por PIN de ambos trabajadores, trazabilidad en audit_log
- **Dueño ve:** Todos los turnos de todas las sucursales bajo su tenant

### 4.3 Inventario Avanzado y Costos
- **Costo Promedio Ponderado:** Actualizado con cada entrada de stock (compra o transferencia)
- **Alertas de stock bajo:** Configurables por SKU por sucursal
- **Mermas/roturas:** Registro automático al generar un ajuste de inventario negativo
- **Catálogo global:** SKUs compartidos entre todas las sucursales del mismo tenant

### 4.4 Multi-moneda Real en Caja
- **Tasas configurables:** El dueño setea la tasa de cambio por moneda (ej. USD → COP)
- **Pagos mixtos:** Un mismo ticket puede tener pago en diferentes monedas
- **Vueltos en distinta moneda:** El POS calcula el vuelto basándose en la tasa del momento
- **Saldo exacto de gaveta:** Reconciliación diaria con arqueo ciego

### 4.5 POS, Devoluciones y Cuentas por Cobrar ("Fiados")
- **Facturación rápida:** Escaneo de código de barras o selección de SKU
- **Devoluciones/notas de crédito:** Vinculadas a tickets previos con reembolso del monto
- **Ventas a crédito ("Fiados"):** Registro de deuda por cliente, abonos posteriores
- **Historial crediticio:** Por cliente y por sucursal

### 4.6 Cierres de Turno/Caja y Reporte Remoto
- **Apertura:** Registro del fondo inicial en manos del cajero
- **Cierre obligatorio con Arqueo Ciego:**
  - El sistema NO muestra el "esperado" antes de confirmar
  - El cajero ingresa el efectivo real recolectado
  - El sistema calcula el diferencial (expected - actual)
- **Post-cierre:** Reporte viaja en cola prioritária hacia Go
- **Notificación push:** Al dueño con resumen completo al instante
- **Sin necesidad de ir al local:** El dueño ve el reporte remotamente

---

## 5. Seguridad y Antifraude

### 5.1 RBAC + Scope

| Rol | Permisos | Alcance (Scope) |
|-----|----------|-----------------|
| **Dueño** | - Control total de tenant<br>- Gestión de sucursales y trabajadores<br>- Backups y reportes<br>- Suscripciones y pagos<br>- Configuración de tienda | **Todo dentro del tenant:** Cualquier `branch_id`, cualquier `device_id`, todas las operaciones<br>**Excepción:** No tiene permisos fuera de su tenant |
| **Administrativo** | - Acceso a múltiples locales (configurable)<br>- Reportes por branch<br>- Gestión de trabajadores por branch<br>- Ver facturas y ventas | **Branch configurados:** Solo los `branch_id` asignados en su perfil<br>**No puede:** Acceder a datos de otros administradores ni de branches ajenos sin asignación |
| **Trabajador/Cajero** | - Operar en su branch asignado<br>- Registrar ventas y movimientos<br>- Ver su agenda de turnos<br>- Recibir alertas de stock | **Aislamiento estricto:** Solo acepta e intercambia paquetes firmados pertenecientes a su mismo `tenant_id` y `branch_id`<br>**No puede:** Ver datos de otros branches, operar en branches distintos sin re-asignación |

### 5.2 Trazabilidad Inmutable (Bitácora Append-Only)
- **Propiedad:** Cada acción crea un nuevo registro, nunca se borra
- **Firma local:** Cada dispositivo firma sus mutaciones con su clave privada ed25519
- **Reloj lógico/físico:** HLC + timestamp físico para detección de manipulación de hora
- **Motivo obligatorio:** Toda acción debe tener un motivo descriptivo en el audit_log
- **Prohibición de borrar:** La capa Go rechaza cualquier intento de `DELETE` sobre tablas críticas
- **Soft-delete flag:** Si es necesario, se agrega un `deleted_at` flag pero el registro permanece

### 5.3 Flujo Criptográfico de Vinculación (Secure Onboarding)
- **Token de un solo uso:** Generado en portal web, TTL 15 min, asociado a tenant_id
- **Vinculación en KMP:** Token validado con Go → device_id asignado
- **Contraseña/PIN privada:** Usuario crea su propia contraseña y PIN offline de 6 dígitos
- **Par de claves ed25519:** Generado en el dispositivo (privado en Trustlet, público en BD)
- **Token invalidado:** Garantiza no-repudio
- **Dispositivo operativo:** Puede operar P2P y acceder al SSOT

### 5.4 Firma de Paquetes P2P (Previniendo Falsificación/Inyección)
- Cada paquete P2P lleva: `signature` = firma ed25519 del contenido JSON
- **Validación en Go:** Verificar signature contra public_key en devices table
- **Prevención de inyección:** Un dispositivo solo acepta paquetes donde:
  - `payload.tenant_id` == su tenant_id configurado
  - `payload.branch_id` == su branch_id configurado (o nulo para rol Dueño/Admin)
  - `signature` es válida contra el `sender_device_id`
- **Resultado:** El portador no puede alterar ni una sola cifra en el camino P2P

### 5.5 Detección de Manipulación de Reloj
- **Validaciones en Go:**
  1. Comparar `hlc_timestamp` con `time.Now()` físico
  2. Si `hlc_timestamp` está muy en el futuro (> 5 min), rechazar con warning
  3. Si `hlc_timestamp` está muy en el pasado (> 1 hora), solicitar re-sync del dispositivo
  4. Detección de saltos temporales sospechosos en múltiples eventos del mismo dispositivo
- **Acciones:**
  - Marcar dispositivo con `status = 'suspicious'`
  - Registrar en `audit_log` la posible manipulación
  - Requerir re-autenticación del dispositivo

---

## 6. Modelo SaaS: Vinculación, Suscripciones, Tarificación y Backups

### 6.1 Vinculación Segura (Token de Un Solo Uso + Contraseña Personal)
- **Flujo completo:** Ver sección 5.3 anterior
- **Resultado:** Dispositivo vinculado y autorizado para operar P2P + acceder al SSOT

### 6.2 Motor de Tarificación Dinámica
- **Métricas reales en SSOT** que definen la cuota:
  - Número de sucursales activas
  - Número de trabajadores registrados
  - Número de SKUs en catálogo
  - Operaciones mensuales (total de ventas + retornos + ajustes)
- **Cálculo configurable:** El proveedor SaaS define la fórmula en el panel de admin

### 6.3 Chat Operativo y Pagos Externos
- **Chat en tiempo real:** En el portal web entre dueño y Super-Admin
- **Finalidad:** Soporte técnico y validación de pagos externos
- **Activación/Renovación manual:** De la suscripción cuando se validan pagos externos

### 6.4 Backups Automáticos + Dump Bajo Demanda
- **Backups diarios automáticos:**
  - Ejecutados por cron a las 02:00 AM (hora de BD)
  - Compresión + cifrado AES-256
  - Filtrado por `tenant_id` (solo datos del cliente)
  - Subido a almacenamiento externo (S3 compatible, bucket privado por tenant)
- **Dump bajo demanda del Dueño:**
  - Botón exclusivo en el portal web "Descargar respaldo de mis datos"
  - Dispara un worker asíncrono en streaming
  - **Formato de salida:** ZIP que contiene:
    - `database.sql` (PostgreSQL dump filtrado por tenant_id)
    - `data.xlsx` (Excel con tablas clave: ventas, clientes, inventario, usuarios)
    - `data.csv` (CSV alternativo)
    - `metadata.json` (estructura de las tablas, fechas, cantidades)
  - **Notificación:** Al completar, push notification al dueño y enlace de descarga por 24h

---

## 7. Dashboards de Control Total

### 7.1 Dashboard Estratégico (Dueño / Administrador)
- **Ventas Brutales vs. Ganancia Neta Real**
- **Saldo por Moneda:** Breakdown de cuánto dinero hay en cada moneda por sucursal
- **Monitor de Locales:** Horario programado vs. apertura real de caja, estado de turnos, semáforo de descuadres
- **Inteligencia de Inventario:** Capital invertido, productos estrella y productos "hueso"
- **Radar Antifraude:** Anulaciones, devoluciones, descuentos, mermas
- **Indicador de Sincronización del Sistema:** % de dispositivos online, eventos pendientes, salud del backend

### 7.2 Dashboard Operativo (Trabajador / Cajero)
- **Mi agenda de turnos y cambios**
- **Métricas de su turno actual** (sin revelar totales esperados antes del cierre ciego)
- **Alertas de stock bajo**
- **Indicador visual del estado de sincronización:** Nube Sync / P2P Local Sync / Pendientes por subir al SSOT
- **Contador de eventos offline:** "Tienes 12 transacciones guardadas localmente por falta de conexión"

---

## 8. Plan de Desarrollo por Fases

### Fase 0: Configuración Inicial (2 semanas)
- [ ] Repositorio y configuración base NestJS + Go + PostgreSQL
- [ ] Docker multi-stage + docker-compose
- [ ] Configuración Prisma ORM y migrations
- [ ] ESLint + Prettier + TypeScript strict mode
- [ ] Global ValidationPipe, ExceptionFilter, Helmet, CORS, Throttler

### Fase 1: Esquema SQL + Autenticación (4 semanas)
- [ ] Crear esquema SQL completo con tablas de devices (offline_event_count, last_offline_sync)
- [ ] Multi-tenant con tenant_id en todas las tablas críticas
- [ ] Row-Level Security (RLS) policies
- [ ] Autenticación segura: token de un solo uso + contraseña PIN
- [ ] Par de claves ed25519 por dispositivo KMP
- [ ] Endpoints API básicos: auth, tenants, branches, devices

### Fase 2: Motor P2P Descubrimiento y Sincronización Local (6 semanas)
- [ ] Implementar mDNS / NSD en KMP para descubrimiento de dispositivos en red local
- [ ] Servidor/cliente HTTP + WebSockets con Ktor embebido
- [ ] Formato de paquete P2P con firma ed25519
- [ ] Sincronización multi-caja en tiempo real (mismo local, sin internet)
- [ ] **Store-and-Forward Relay mecanismo (mula de datos) - CAPACIDAD CRÍTICA**
- [ ] Modo "Mula de Datos": dispositivos guardan eventos localmente cuando offline
- [ ] Pruebas de sincronización en modo offline completo

### Fase 3: Reconciliación en Go + HLC + Resolución de Conflictos (6 semanas)
- [ ] Implementar Hybrid Logical Clocks (HLC) en Go
- [ ] Tabla sync_log con HLC, firmas y resolución de conflictos
- [ ] Validación de firmas criptográficas en paquetes entrantes P2P
- [ ] Detección y resolución de conflictos:
  - Sobreventa de stock (HLC ordering)
  - Doble cierre de turno
  - Conflictos tenant/branch (rechazo automático)
- [ ] Emisión de estado oficial definitivo hacia todos los nodos
- [ ] Pruebas exhaustivas de escenarios de conflicto y reconciliación

### Fase 4: Dashboards + Reportes + Backups Automatizados (5 semanas)
- [ ] Dashboard estratégico (Dueño/Administrativo) con todas las métricas
- [ ] Dashboard operativo (Trabajador/Cajero) con estado de sincronización
- [ ] **Indicador de eventos offline por dispositivo**
- [ ] Worker de backups diarios cifrados y subida a S3
- [ ] Botón dump bajo demanda con streaming ZIP + notificación push
- [ ] Notificación push al dueño tras cierre de turnoarqueo ciego
- [ ] Reportes programados y bajo petición

### Fase 5: Seguridad Avanzada + Roles RBAC + Antifraude Completo (5 semanas)
- [ ] RBAC completo con roles: Dueño, Administrativo, Trabajador/Cajero
- [ ] Scope por branch_id y tenant_id en todas las operaciones P2P y API
- [ ] Bitácora audit_log append-only con firma temporal/HLC
- [ ] Detección de manipulación de reloj (HLC + validación de timestamp físico)
- [ ] Prohibición de borrar registros históricos (solo soft-delete con flag)
- [ ] Validaciones cruzadas en Go para acciones críticas (anulación, devolución, descuento)

### Fase 6: Modelo SaaS + Tarificación + Chat + Suscripciones (4 semanas)
- [ ] Motor de tarificación dinámica con métricas reales en SSOT
- [ ] Generación y validación de tokens de un solo uso (TTL 15 min)
- [ ] Chat en tiempo real en portal web (dueño ↔ Super-Admin)
- [ ] Flujo de activación/renovación manual de suscripciones
- [ ] Panel de suscripciones para dueños ver estado y historial

### Fase 7: Optimización, Testing y Production Release (4 semanas)
- [ ] Load testing con escenarios P2P simulados (10+ dispositivos concurrentes)
- [ ] Testing de seguridad: validación de firmas, RLS policies, inyección attempts
- [ ] Testing de offline: escenarios de conectividad intermitente (simular pérdida de red)
- [ ] Simulación de recuperación ante desastre: device perdido/roto, recuperación automática
- [ ] Optimización de queries y índices PostgreSQL
- [ ] Documentación final y scripts de deployment
- [ ] Deploy a AWS EC2 con configuración de producción completa
- [ ] Monitoring setup: logs, metrics, health checks con @nestjs/terminus
- [ ] Graceful shutdown con enableShutdownHooks() en Go

---

## 9. Convenios y Consideraciones Finales

### 9.1 Commits Convencionales
Todos los commits deben seguir:
```
<type>(<scope>): <subject>

<body>

<footer>
```
Tipos: feat, fix, docs, style, refactor, test, chore, build, ci, perf

### 9.2 Rama de Trabajo
- Cada feature/fij/fix debe ir en una rama distinta
- Las ramas se fusionan a `main` una vez completadas y testeadas
- **No se hace `mvp` ni `no-ops`**: Se va directo a production-ready
- Contexto persistido en `agents.md` para continuidad

### 9.3 Decisiones Arquitectónicas Críticas
1. **Go + PostgreSQL es la Única Fuente de la Verdad (SSOT):** Sin excepciones
2. **Toda transacción P2P es provisional:** Hasta validación y consolidación en Go
3. **Firmas criptográficas obligatorias:** En cada paquete P2P (ed25519)
4. **HLC para ordenamiento:** No se confía en timestamps físicos solos
5. **Row-Level Security (RLS):** A nivel de base de datos, no solo en aplicación
6. **Arqueo ciego:** El cierre de turno nunca muestra el esperado antes de confirmar
7. **No se borra histórico:** Todo es append-only con firma
8. **CAPACIDAD CRÍTICA - Almacenamiento Offline en Dispositivos:** Los dispositivos KMP guardan estratégicamente todos los datos de sus negocios localmente como forma de respaldo ante desastres. El sistema sincroniza automáticamente cuando el backend está disponible sin intervención del usuario.

### 9.4 Escalabilidad Futura
- Soporta hasta 100 sucursales por tenant
- Soporta hasta 50 dispositivos concurrentes por sucursal
- P2P escala horizontal: más dispositivos = mejor descubrimiento y redundancia
- Backups y reportes no bloquean la operación normal
- **Nueva:** Recuperación ante desastre: si un dispositivo se pierde, los datos se recuperan automáticamente de los demás dispositivos de la misma sucursal

---

## 10. Referencias y Recursos

- **Kotlin Multiplatform Documentation:** https://kotlinlang.org/docs/multiplatform.html
- **SQLDelight:** https://cashapp.github.io/sqldelight/
- **Go GORM/Ent Documentation:** https://gorm.io/docs/ / https://goentsql.com/
- **PostgreSQL 16 Docs:** https://www.postgresql.org/docs/16/
- **mDNS/NSD Specification:** Apple Bonjour, Linux avahi-utils
- **ed25519 Crypto:** RFC 8032
- **Hybrid Logical Clocks:** https://www.hybrid-logical-clocks.com/
- **NestJS Terminus:** https://github.com/nestjs/terminus
- **Docker Multi-stage:** https://docs.docker.com/engine/build/dockerfile_best-practices/
- **Event Sourcing Patterns:** Guía de implementación con SQLDelight y Outbox Log