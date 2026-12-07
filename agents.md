# Agentes - Arquitectura Offline-First P2P + SSOT

**Rol:** Arquitecto de Software Senior, Especialista en Ciberseguridad y Experto en Sistemas Distribuidos Offline-First y Local-First  
**Contexto:** Sistema contable y POS SaaS multi-tenant para pequeños negocios con conectividad intermitente  
**Estado:** Documentación base para ingeniería distribuida

---

## 1. Stack Tecnológico

### App Cliente (POS & Gestión)
- **Framework:** Kotlin Multiplatform (KMP) + Compose Multiplatform
- **UI/UX:** Moderna, rápida, optimizada para uso táctil en punto de venta
- **Persistencia Local:** SQLDelight (o Room KMP) con patrón Event Sourcing / Outbox Log
- **Motor de Comunicación P2P:** mDNS / NSD para descubrimiento automático en red local/hotspot
- **Servidor/Cliente HTTP + WebSockets embebido:** Ktor con soporte opcional Wi-Fi Direct / Bluetooth LE
- **Cifrado:** Extremo a extremo (TLS/AES) autenticado con credenciales del mismo tenant_id

### Backend & Web SaaS (Única Fuente de la Verdad)
- **Lenguaje:** Go (Golang)
- **ORM:** GORM o Ent
- **API Segura:** Con Portal Web de Clientes (Dueños) y Panel Super-Admin (Proveedor SaaS)
- **Seguridad:** Global ValidationPipe con whitelist, forbidNonWhitelisted, transform
- **Excepciones:** GlobalExceptionFilter para respuestas estandarizadas de error

### Base de Datos Central
- **Motor:** PostgreSQL 16
- **Aislamiento:** Multi-tenant usando tenant_id con Row-Level Security (RLS)
- **Patrones:** Event Sourcing, Hybrid Logical Clocks (HLC), bitácora append-only

---

## 2. Arquitectura P2P Avanzada

### Regla Estricta
Toda transacción P2P es **provisional/local** hasta ser validada, ordenada y consolidada por el Backend en Go.

### Capacidades P2P para Operación Real

#### Sincronización Multi-Caja en Tiempo Real (Mismo Local)
- 2+ teléfonos/tablets cobrando en una misma tienda sin internet
- Descubrimiento vía P2P y compartición instantánea de ventas, actualizaciones de stock y movimientos de caja
- **Objetivo:** Evitar vender un producto agotado

#### Modo "Mula de Datos" / Relevo Oportunista (Store-and-Forward Relay)
- El dispositivo del cajero no tiene datos móviles, pero el teléfono del dueño/admin se acerca al local
- Sincronización P2P automática entre dispositivos
- El dispositivo con conexión a internet actúa como **gateway** y sube al backend Go los paquetes cifrados
- **Restricción:** El portador no puede alterar ni una sola cifra (firmas digitales verificadas)

#### Aprobación Local de Acciones Críticas (Supervisor P2P)
- Cajero necesita hacer una anulación, devolución o descuento especial sin internet
- Solicitud de autorización vía P2P al teléfono del dueño/admin presente en el local
- La aprobación se firma con contraseña/PIN desde el dispositivo del supervisor
- **Validación:** El backend Go verifica firmas criptográficas y permisos vigentes

#### Permuta de Turnos Local (P2P Shift Swap)
- Dos trabajadores en el mismo local solicitan y firman un cambio de turno directamente dispositivo a dispositivo
- **Validación:** PINes de ambos trabajadores
- **Trazabilidad:** Registro append-only con usuario, device_id, motivo

#### Transferencias de Inventario Verificadas (Despacho y Recepción P2P)
- El dispositivo que despacha envía el manifiesto vía P2P al dispositivo que recibe
- El dispositivo receptor confirma la recepción física con firma/PIN
- **Consolidación:** El backend Go valida y emite el estado oficial definitivo

#### Reconciliación en el Backend (Única Fuente de la Verdad)
- Al llegar a Go/PostgreSQL, el servidor:
  - Valida firmas criptográficas
  - Verifica permisos vigentes del usuario al momento de la acción
  - Ordena eventos mediante relojes lógicos (HLC)
  - Detecta y resuelve conflictos (sobreventa de stock, doble cierre)
  - Emite el estado oficial definitivo hacia todos los nodos

---

## 3. Módulos de Negocio y Operación Real (Core)

### Multi-empresa y Sucursales
- Gestión de múltiples locales por negocio
- Isolación por branch_id con RLS

### Gestión de Turnos y Cambios
- Bloques horarios mínimos por sucursal: Mañana, Tarde, Completo
- Permuta entre compañeros con validación de PIN y trazabilidad
- Dueño tiene visibilidad total de todos los cambios

### Inventario Avanzado y Costos
- Catálogo global por tenant
- Stock por local
- Transferencias entre locales
- Compras a proveedores con Costo Promedio Ponderado
- Registro de mermas, roturas y consumo interno

### Multi-moneda Real en Caja
- Tasas configurables por el dueño
- Soporte en POS para pagos mixtos y vueltos en distinta moneda
- Actualización del saldo exacto de cada gaveta

### POS, Devoluciones y Cuentas por Cobrar ("Fiados")
- Facturación rápida
- Devoluciones/notas de crédito vinculadas a tickets previos
- Gestión de ventas a crédito con abonos

### Cierres de Turno/Caja y Reporte Remoto al Dueño
- **Apertura:** Con fondo inicial registrado
- **Cierre:** Obligatorio con Arqueo Ciego (sin mostrar el esperado antes de confirmar)
- **Post-cierre:** El reporte viaja en cola prioritaria hacia Go, disparando notificación push inmediata al dueño
- **Resumen completo:** Sin necesidad de ir al local

---

## 4. Dashboards de Control Total (Diferenciados por Rol)

### Dashboard Estratégico (Dueño / Administrativo)
- Ventas brutas vs. Ganancia Neta Real
- Saldo por moneda
- Monitor en vivo de locales: horario programado vs. apertura real de caja
- Estado de turnos con semáforo de descuadres
- Inteligencia de inventario: capital invertido, productos estrella y productos "hueso"
- Radar antifraude: anulaciones, devoluciones, descuentos, mermas

### Dashboard Operativo (Trabajador / Cajero)
- Agenda de turnos y cambios
- Métricas de su turno actual (sin revelar totales esperados antes del cierre ciego)
- Alertas de stock bajo
- Indicador visual del estado de sincronización: Nube Sync / P2P Local Sync / Pendientes por subir al SSOT

---

## 5. Seguridad Lógica, Roles y Antifraude

### RBAC + Scope
- **Dueño:** Control total, finanzas, suscripción y backups
- **Administrativo:** Acceso multi-local configurables
- **Trabajador/Cajero:** Aislamiento estricto a su branch_id
  - Tanto en la nube como en P2P, un dispositivo solo acepta e intercambia paquetes firmados pertenecientes a su mismo tenant_id y branch_id
  - **Excepción:** Dispositivos con rol Dueño/Admin

### Trazabilidad Inmutable
- **Bitácora append-only** firmada localmente con: usuario, device_id, reloj lógico/físico (detección de manipulación de hora) y motivo
- **Prohibición:** Borrar registros históricos
- **Integridad:** Cualquier modificación debe crear un nuevo registro enmendado, no eliminar el original

---

## 6. Modelo SaaS: Vinculación, Suscripciones, Tarificación y Backups

### Vinculación Segura (Token de Un Solo Uso + Contraseña Personal)
- El dueño genera un token de un solo uso en la web
- Al ingresarlo en KMP se vincula el dispositivo (device_id)
- **Obligatorio:** El usuario crea su propia contraseña privada (y PIN offline)
- **Resultado:** Token invalidado para garantizar no-repudio

### Motor de Tarificación Dinámica
- Cálculo configurable de cuota mensual/anual según métricas reales en el SSOT
- Métricas: sucursales, trabajadores, SKUs y operaciones mensuales

### Chat Operativo y Pagos Externos
- Chat en tiempo real en el portal web entre dueño y Super-Admin
- **Finalidad:** Soporte y validación de pagos externos
- **Activación/Renovación:** Manual de la suscripción

### Backups Automáticos + Dump Bajo Demanda del Dueño
- **Backups diarios** cifrados en PostgreSQL
- **Botón exclusivo para el Dueño:** Dispara un worker asíncrono en streaming
- **Filtro:** Por tenant_id
- **Formato de descarga:** ZIP con sus datos en Excel/CSV y JSON/SQLite

---

## 7. Entregables Esperados

1. **Esquema de Base de Datos (PostgreSQL):** Tablas completas con soporte para Event Sourcing / Sync Log, HLC, device_id, tenant_id, branch_id, horarios/permutas, inventario con costo promedio, mermas, multi-moneda, devoluciones, fiados, cierres ciegos, suscripciones, backups y auditoría.

2. **Arquitectura del Motor de Sincronización P2P + Reconciliación SSOT:** Diseño técnico en KMP (mDNS + Ktor embebido + cifrado entre pares) y algoritmo de resolución de conflictos en Go para garantizar que el backend sea siempre la única fuente de la verdad sin perder ventas.

3. **Arquitectura de Seguridad, Cierres y Antifraude:** Flujo criptográfico de vinculación, firma de paquetes P2P (evitando falsificación o inyección de datos entre compañeros), arqueo ciego y detección de manipulación de reloj.

4. **Diseño de Dashboards y Worker de Backups/Dumps por Tenant.**

5. **Plan de Desarrollo por Fases (MVP a Producción):**
   - Fase 1: Esquema SQL base + Autenticación multi-tenant + POS básico
   - Fase 2: Motor P2P descubrimiento y sincronización local
   - Fase 3: Reconciliación en Go + HLC + Resolución de conflictos
   - Fase 4: Dashboards + Reportes + Backups automatizados
   - Fase 5: Seguridad avanzada + Roles RBAC + Antifraude completo
   - Fase 6: Tarificación dinámica + Chat operativo + Suscripciones

---

## ¿Por qué este enfoque P2P + SSOT es tan potente?

### Efecto "Mula de Datos" (Store-and-Forward)
Si la tienda está en una zona donde no entran los datos móviles, los trabajadores operan todo el día entre sus dispositivos por Wi-Fi local/Hotspot. En cuanto el dueño pasa por el local (o un trabajador sale a una zona con cobertura), su teléfono recoge los paquetes firmados criptográficamente y los sube al servidor Go. **El servidor verifica las firmas digitales de cada cajero**, así que el portador no puede alterar ni una sola cifra en el camino.

### Sin caos de versiones
Al exigir que el Backend en Go sea la Única Fuente de la Verdad usando relojes lógicos (HLC) y bitácora de eventos inmutables, se evita que dos teléfonos offline se sobrescriban datos mutuamente y corrompan la contabilidad.

---

## Roadmap de Desarrollo

Este proyecto está diseñado para ir directamente a **production-ready**, sin pasar por un MVP simplificado. Cada feature/fij/fix debe ir en una rama distinta que finalmente se une a main.

### Estructura de ramas por feature:
- `feature/sql-schema` - Esquema de base de datos inicial
- `feature/mpd-discovery` - Descubrimiento mDNS + Ktor P2P
- `feature/offline-sync` - Sincronización offline + Outbox Log
- `feature/go-reconciliation` - Reconciliación en Go con HLC
- `feature/rbac-security` - RBAC + Roles + Antifraude
- `feature/dashboards` - Dashboards estratégicos y operativos
- `feature/saas-model` - Tarificación + Suscripciones + Backups
- `main` - Integración final production-ready

### Contexto persistido
- Cada agente o desarrollador puede continuar desde el último estado conocido
- Los decisiones de diseño están documentadas en este archivo
- Los compromisos arquitectónicos están explícitos y justificados

---

## Convenios de Commits

Todos los commits deben seguir el formato de Commits Convencionales:

```
<type>(<scope>): <subject>

<body>

<footer>
```

Tipos permitidos: feat, fix, docs, style, refactor, test, chore, build, ci, perf

Ejemplo:
```
feat(mpd-discovery): agregar descubrimiento mDNS multifunción

Agregar descubrimiento de dispositivos P2P mediante mDNS/NSD con
filtros por tenant_id y branch_id para aislamiento multi-tenant.

Closes #123
```