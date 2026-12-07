# Entregables Esperados - Sistema Contable POS SaaS Offline-First P2P

Basado en la especificación arquitectónica definitive para conectividad intermitente con modo P2P.

## 1. Esquema de Base de Datos (PostgreSQL)

### Archivo: `docs/DB_SCHEMA.sql`

**Contenido:** Esquema SQL completo con todas las tablas necesarias para:
- Multi-tenancy (tenant_id en todas las tablas críticas)
- Row-Level Security (RLS)
- Event Sourcing / Sync Log
- Hybrid Logical Clocks (hlc_timestamp)
- device_id, branch_id para aislamiento
- Inventario con costo promedio ponderado
- Mermas, roturas, consumo interno
- Multi-moneda con tasas configurables
- Devoluciones y notas de crédito
- Fiados (ventas a crédito) con abonos
- Cierres ciegos (arqueo ciego) de turno/caja
- Suscripciones y backups
- Auditoría inmutable (append-only)

**Tablas principales incluidas:**
- `tenants` - Empresas/negocios
- `branches` - Sucursales por tenant
- `devices` - Dispositivos KMP con public_key y estado
- `sync_log` - Bitácora de eventos con HLC y firmas ed25519
- `shifts` - Gestión de turnos conarqueo ciego
- `inventory` - Stock por SKU por branch con costo promedio
- `sales` - Transacciones de venta
- `payments` - Pagos mixtos y multi-moneda
- `shrinkages` - Mermas y roturas
- `subscriptions` - Suscripciones SaaS
- `backups` - Backups programados y bajo demanda
- `audit_log` - Bitácora inmutable de todos los cambios

---

## 2. Arquitectura del Motor de Sincronización P2P + Reconciliación SSOT

### Archivo: `docs/P2P_PROTOCOL.md`

**Contenido:** Diseño técnico detallado de:

#### 2.1 Motor P2K en KMP
- **Descubrimiento:** mDNS / NSD para detección automática en red local/hotspot
- **Comunicación:** Ktor embebido con servidores HTTP + WebSockets
- **Cifrado:** TLS/AES extremo a extremo autenticado por tenant_id
- **Formato de paquete:** JSON estructurado con:
  - id, tenant_id, branch_id, device_id
  - sender_role (cashier|admin|owner)
  - event_type
  - hlc_timestamp (Hybrid Logical Clock)
  - payload (datos de la transacción)
  - signature (ed25519 firma del remitente)
  - prev_event_id (para encadenamiento)

#### 2.2 Algoritmo de Reconciliación en Go
- **Validación en incoming:** Verificar firma ed25519 contra public_key en DB
- **Permisos vigentes:** Verificar que el device_id tiene permisos para el branch_id/tenant_id en el momento de la acción
- **Ordenamiento HLC:** Usar relojes lógicos híbridos para ordenar eventos y resolver conflictos
- **Resolución de conflictos:**
  - **Sobreventa de stock:** Gana la transacción con HLC anterior (más antigua en tiempo causal)
  - **Doble cierre:** Se mantiene el primer cierre válido, se emite warning para el segundo
  - **Conflictos tenant/branch:** Rechazo automático con error code 409
- **Emisión de estado oficial:** After reconciliation, broadcast the "official" state a todos los nodos P2P
- **Outbox Log pattern:** Mutaciones inmutables almacenadas localmente antes de subir al SSOT

#### 2.3 Flujo Completo P2P → SSOT
1. Dispositivo A origina evento → firma local + HLC incrementado
2. Dispositivo B recibe evento P2P → valida firma + permisos + HLC
3. Ambos almacenan en outbox/local log
4. Cuando hay conexión, gateway sube paquetes al backend Go
5. Go valida firmas, permisos, resuelve conflictos con HLC
6. Go actualiza SSOT (PostgreSQL) y emite estado oficial
7. Todos los nodos reciben estado oficial y actualizan su vista local

---

## 3. Arquitectura de Seguridad, Cierres y Antifraude

### Archivo: `docs/SECURITY_ARCHITECTURE.md`

**Contenido:** Flujo criptográfico y lógico de:

#### 3.1 Flujo de Vinculación Criptográfica
1. Dueño genera token UUID v4 (TTL 15 min) en portal web
2. Token asociado a tenant_id en BD
3. Usuario ingresa token en app KMP
4. Go valida token → responde con device_id asignado
5. Usuario crea contraseña privada + PIN offline (6 dígitos)
6. Dispositivo genera par de claves ed25519:
   - Privado: Almacenado en Trustlet/Keystore del dispositivo (nunca sale)
   - Público: Enviado a BD en tabla `devices`
7. Token invalidado (marcado usado)
8. Dispositivo ahora autorizado para P2P + acceso SSOT

#### 3.2 Firma de Paquetes P2P (Previniendo Falsificación/Inyección)
- Cada paquete P2P lleva: `signature` = firma ed25519 del contenido JSON
- **Validación en Go:**
  1. Extraer `sender_device_id` del paquete
  2. Consultar `public_key` de ese device_id en tabla `devices`
  3. Verificar que `payload.tenant_id` == tenant_id del dispositivo validador
  4. Verificar que `payload.branch_id` == branch_id del dispositivo validador (o rol Dueño/Admin)
  5. Verificar `signature` contra el contenido del paquete + private key del remitente
- **Resultado:** Si alguna verificación falla, el paquete es rechazado y registrado en audit_log

#### 3.3 Arqueo Ciego (Blind Close)
- **Flujo:**
  1. Cierre de turno iniciado por el cajero
  2. Sistema NO muestra el "esperado" (total teórico)
  3. Cajero ingresa el efectivo real recolectado en la gaveta
  4. Sistema calcula: `discrepancy = initial_cash + total_sales - final_cash_ingresado`
  5. Cajero confirma el discrepancy (puede ser positivo o negativo)
  6. Cierre oficial registrado con `blind_close = true`
  7. Reporte viaja al backend Go en cola prioritaria
  8. Notificación push al dueño con resumen completo

#### 3.4 Detección de Manipulación de Reloj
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

## 4. Diseño de Dashboards y Worker de Backups/Dumps por Tenant

### Archivo: `docs/DASHBOARDS_AND_BACKUPS.md`

**Contenido:** Diseño visual y de infraestructura de:

#### 4.1 Dashboard Diseño

##### Dashboard Estratégico (Dueño/Administrador)
- **Layout:** Dashboard tipo "mission control" con paneles resucentes
- **Colores:** Semáforos (verde/amarillo/rojo) para estados críticos
- **Gráficos:**
  - Ventas brutas vs. Ganancia neta (línea temporal por periodo)
  - Saldo por moneda (pastel o barras apiladas)
  - Monitor de locales (tabla condensada con estado de cada sucursal)
  - Inteligencia de inventario (matriz: capital invertido vs. rotación)
  - Radar antifraude (indicadores con umbrales de alerta)

##### Dashboard Operativo (Trabajador/Cajero)
- **Layout:** Interfaz más simples, foco en la tarea actual
- **Elementos:**
  - Agenda de turnos próxima semana
  - Métricas de turno actual (sin totales esperados antes del cierre ciego)
  - Alertas de stock bajo (con opción de reabastecer)
  - Indicador de sincronización (Nube / P2P Local / Pendientes)
  - Botón rápido "Ver mis ventas pendientes de subir"

##### Diseño Visual Consumido
- **Tipografía:** System fonts (SF Pro, Roboto, Inter) para legibilidad táctil
- **Colores:** Paleta corporativa con status colors (verde éxito, amarilloWarning, rojo error)
- **Micro-interacciones:** Hover states, pull-to-refresh, skeleton loaders
- **Responsive:** Mobile-first, tabletas POS, navegador web para dueños

#### 4.2 Worker de Backups y Dumps

##### Backups Diarios Automatizados
- **Ejecución:** Cron a las 02:00 AM (hora de PostgreSQL)
- **Proceso:**
  1. `pg_dump` filtrado por `tenant_id` solo
  2. Compresión gzip/bzip2
  3. Cifrado AES-256 (OpenSSL o pgcrypto dentro de BD)
  4. Subida a almacenamiento S3 compatible (bucket privado por tenant)
  5. Registro en tabla `backups` con status `completed`
- **Notificación:** Al completar, evento en cola para notificar al dueño

##### Dump Bajo Demanda (Dueño)
- **Disparador:** Botón "Descargar respaldo de mis datos" en portal web
- **Worker asíncrono en streaming:**
  1. Iniciar transacción de dump
  2. Stream `COPY` de tablas clave filtradas por `tenant_id`
  3. Generar archivos en memoria temporal:
     - `database.sql` (PostgreSQL dump filtrado)
     - `data.xlsx` (Excel con: ventas, clientes, inventario, usuarios)
     - `data.csv` (CSV alternativo)
     - `metadata.json` (estructura, conteos, fechas)
  4. Empaquetar en ZIP en streaming (sin llenar memoria local)
  5. Subir ZIP a S3 y generar URL firmada por 24h
  6. Notificación push al dueño con enlace de descarga
  7. Auto-expirar URL después de 24 horas

##### Reportes Adicionales
- **Reporte de ventas por periodo:** Filtrado por tenant_id, branch_id, fechas
- **Reporte de inventario:** Stock actual, movimientos, mermas por SKU
- **Reporte de Turnos:** Cierres, discrepancies, fondo inicial vs. final

---

## 5. Plan de Desarrollo por Fases (MVP a Production)

### Fase 0: Configuración Inicial (2 semanas)
- [ ] Repositorio base NestJS + Go + PostgreSQL
- [ ] Docker multi-stage + docker-compose configurado
- [ ] Prisma ORM + migrations iniciales
- [ ] ESLint + Prettier + TypeScript strict mode
- [ ] Global middleware: ValidationPipe, ExceptionFilter, Helmet, CORS, Throttler

### Fase 1: Esquema SQL + Autenticación (4 semanas)
- [ ] Crear todas las tablas del esquema DB (ver DB_SCHEMA.sql)
- [ ] Multi-tenant con tenant_id en todas las tablas críticas
- [ ] Row-Level Security (RLS) policies por tenant y branch
- [ ] Autenticación segura: token de un solo uso + contraseña PIN
- [ ] Par de claves ed25519 por dispositivo KMP
- [ ] Endpoints API básicos: auth, tenants, branches, devices, users

### Fase 2: Motor P2P Descubrimiento y Sincronización Local (6 semanas)
- [ ] Implementar mDNS / NSD en KMP para descubrimiento de dispositivos en red local
- [ ] Servidor/cliente HTTP + WebSockets con Ktor embebido
- [ ] Formato de paquete P2P con firma ed25519 (ver P2P_PROTOCOL.md)
- [ ] Sincronización multi-caja en tiempo real (mismo local, sin internet)
- [ ] Store-and-Forward Relay mecanismo (mula de datos)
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
- [ ] Worker de backups diarios cifrados y subida a S3
- [ ] Botón dump bajo demanda con streaming ZIP + notificación push
- [ ] Notificación push al dueño tras cierre de turno arqueo ciego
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
- [ ] Optimización de queries y índices PostgreSQL (ver índices en ARCHITECTURE.md)
- [ ] Documentación final y scripts de deployment
- [ ] Deploy a AWS EC2 con configuración de producción completa
- [ ] Monitoring setup: logs, metrics, health checks con @nestjs/terminus
- [ ] Graceful shutdown con enableShutdownHooks() en Go