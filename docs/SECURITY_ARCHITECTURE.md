# Arquitectura de Seguridad, Cierres y Antifraude

## 1. Modelo RBAC + Scope por Rol

### 1.1 Definición de Roles y Permisos

| Rol | Permisos Principales | Alcance (Scope) |
|-----|---------------------|-----------------|
| **Dueño** | - Control total de tenant<br>- Gestión de sucursales y trabajadores<br>- Backups y reportes<br>- Suscripciones y pagos<br>- Configuración de tienda | **Todo dentro del tenant:** Cualquier `branch_id`, cualquier `device_id`, todas las operaciones<br>**Excepción:** No tiene permisos fuera de su tenant |
| **Administrativo** | - Acceso a múltiples locales (configurable)<br>- Reportes por branch<br>- Gestión de trabajadores por branch<br>- Ver facturas y ventas | **Branch configurados:** Solo los `branch_id` asignados en su perfil<br>**No puede:** Acceder a datos de otros administradores ni de branches ajenos sin asignación |
| **Trabajador/Cajero** | - Operar en su branch asignado<br>- Registrar ventas y movimientos<br>- Ver su agenda de turnos<br>- Recibir alertas de stock | **Aislamiento estricto:** Solo acepta e intercambia paquetes firmados pertenecientes a su mismo `tenant_id` y `branch_id`<br>**No puede:** Ver datos de otros branches, operar en branches distintos sin re-asignación |

### 1.2 Validación de Scope en Go (Backend SSOT)

Cada operación entrante (API REST o paquete P2P) pasa por validador de scope:

```go
func validateScope(operation Operation, device *Device, tenantID string, branchID string) bool {
    switch operation.Type {
    case "sale", "return", "adjustment", "shift_swap", "inventory_transfer":
        // Validar tenant_id
        if device.TenantID != tenantID {
            logUnauthorizedAccess(device.DeviceID, operation, tenantID, branchID)
            return false
        }
        
        // Validar branch_id (excepto Dueño)
        if device.Role != "owner" && device.BranchID != nil && *device.BranchID != branchID {
            logUnauthorizedAccess(device.DeviceID, operation, tenantID, branchID)
            return false
        }
        
        // Verificar permisos del rol
        if !hasRolePermission(device.Role, operation) {
            return false
        }
        
        return true
    }
    
    // Operaciones generales (login, logout, profile, etc.)
    return device.TenantID == tenantID
}
```

### 1.3 Registro de Accesos No Autorizados

```go
func logUnauthorizedAccess(deviceID, operation, requestedTenant, requestedBranch string) {
    audit_log.Create(&AuditLogEntry{
        Action:        "unauthorized_access_attempt",
        EntityType:    "operation",
        EntityID:      operation.ID,
        TenantID:      requestedTenant,
        BranchID:      requestedBranch,
        DeviceID:      deviceID,
        HLCTimestamp:  hlc.Now(),
        OldValues: map[string]interface{}{
            "device_role": device.Role,
            "attempted_tenant": requestedTenant,
            "attempted_branch": requestedBranch,
        },
        NewValues: nil,
        UserAgent:     operation.UserAgent,
        IPAddress:     operation.IP,
    })
}
```

---

## 2. Trazabilidad Inmutable (Bitácora Append-Only)

### 2.1 Estructura del Audit Log

Cada acción crítica genera un registro en la tabla `audit_log` que **nunca** es borrado:

```sql
CREATE TABLE audit_log (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  action VARCHAR(50) NOT NULL, -- create, update, delete, login, logout, sync, 
                            -- sale, return, adjustment, shift_swap, close_shift, etc.
  entity_type VARCHAR(50) NOT NULL, -- tenant, branch, device, sale, shift, inventory, etc.
  entity_id UUID NOT NULL, -- ID del ente afectado
  old_values JSONB, -- Estado anterior (null para create operations)
  new_values JSONB, -- Estado nuevo (null para delete operations soft)
  user_device_id UUID REFERENCES devices(id), -- Dispositivo que originó la acción
  hlc_timestamp BIGINT NOT NULL, -- Reloj lógico en momento de la acción
  ip_address INET, -- IP origen (para operaciones web/API)
  user_agent TEXT, -- User agent del cliente
  session_token VARCHAR(255), -- Token de sesión (para rastreo)
  purpose VARCHAR(100), -- ¿Por qué se hizo esta acción? (venta, cierre, ajuste, etc.)
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  
  -- Restricciones de integridad
  CONSTRAINT no_null_hlc CHECK (hlc_timestamp > 0),
  CONSTRAINT entity_must_exist CHECK (
    (entity_type = 'tenant' AND entity_id IN (SELECT id FROM tenants)) OR
    (entity_type = 'branch' AND entity_id IN (SELECT id FROM branches)) OR
    (entity_type = 'device' AND entity_id IN (SELECT id FROM devices)) OR
    (entity_type = 'sale' AND entity_id IN (SELECT id FROM sales)) OR
    (entity_type = 'shift' AND entity_id IN (SELECT id FROM shifts))
  )
);
```

### 2.2 Propiedades Inmutables

| Propiedad | Descripción |
|-----------|-------------|
| **Append-only** | Solo INSERT, nunca UPDATE ni DELETE sobre los registros existentes |
| **Firma temporal/HLC** | Cada registro tiene HLC para orden temporal y detección de manipulación |
| **Motivo obligatorio** | Campo `purpose` es obligatorio en todas las inserciones |
| **Soft-delete flag** | Si es necesario retirar un registro, se añade `soft_deleted = true` pero el registro físico permanece |
| **Índice de integridad** | Índice parcial para detectar gaps en la secuencia HLC por tenant |

### 2.3 Detector de Manipulación de Hora

Go valida cada evento entrante contra el reloj físico:

```go
func detectClockTampering(device *Device, eventHLCTimestamp int64) bool {
    now := time.Now().UnixMilli()
    
    // Si el evento dice que ocurrió en el futuro (> 5 minutos)
    if eventHLCTimestamp > now + 5*60*1000 {
        // Warning pero no bloquear automáticamente
        // Registrar para revisión
        return true // bandera de suspicious
    }
    
    // Si el evento está más de 1 hora en el pasado
    // Puede indicar reinicio de dispositivo o manipulación
    if now - eventHLCTimestamp > 60*60*1000 {
        return true // requiere re-sync y revisión
    }
    
    // Validación HLC: el HLC no debería disminuir para un mismo dispositivo
    // si comparamos con el último evento conocido
    lastHLC := device.LastKnownHLC
    if eventHLCTimestamp <= lastHLC && device.Role != "owner" {
        // HLC decreasing sospechoso
        return true
    }
    
    return false
}
```

### 2.4 Acciones Prohibidas

| Acción | Comportamiento en Go |
|--------|----------------------|
| `DELETE` sobre ventas, shifts, inventory, sync_log | Rechazado con error 403/409, registrado en audit_log |
| `UPDATE` sobre registros firmed/validated | Solo permisivo si `status = 'pending'` y rol Dueño/Admin |
| `DROP` tablas críticas | Bloqueado a nivel de BD, migraciones solo vía Prisma `reset` en dev |
| Borrar historial de sincronización | Impossible por diseño de esquema y políticas de BD |

---

## 3. Flujo de Arqueo Ciego (Blind Close)

### 3.1 Concepto
El cierre de turno ciega el valor "esperado" (total teórico de ventas) para evitar sesgos psicológicos en el cajero. El cajero cierra con el efectivo real sin saber cuánto se esperaba.

### 3.2 Flujo Paso a Paso

```
ETAPA 1: Iniciar Cierre
----------------------
1. Cajero presiona "Cerrar Turno" en la app KMP
2. Sistema valida: ¿Turno ya cerrado? Si sí, error y no permitir
3. Sistema valida: ¿Ya hay un cierre pendiente sin subir? Si sí, pending warning
4. Obtener device_id del cajero actual y branch_id

ETAPA 2: Recolectar Efectivo Real
----------------------------------
5. Cajero ingresa el monto efectivo real recolectado en la gaveta
6. Sistema NO muestra el "total esperado" en ningún momento
7. Cajero ve solo: "Ingrese el efectivo total de la gaveta"

ETAPA 3: Calcular Desviación
----------------------------
8. Sistema calcula automáticamente:
   - initial_cash: Fondos iniciales del turno (configurados al abrir)
   - total_sales: Suma de todas las ventas del turno (desde opening, ocultas)
   - final_cash_entered: Monto que ingresó el cajero
   - discrepancy = initial_cash + total_sales - final_cash_entered
9. System muestra solo el discrepancy (positivo o negativo), SIN revelar total_sales

ETAPA 4: Confirmación Final
----------------------------
10. Cajero revisa el discrepancy calculado
11. Cajero confirma: "Sí, el discrepancy es correcto" o "No, hay error"
12. Si confirma → Cierre oficial registrado
13. Si rechaza → Volver al paso 5, permitir corregir el ingreso de efectivo

ETAPA 5: Registro Oficial
-------------------------
14. Registrar en tabla shifts:
    - status = 'closed'
    - final_cash_amount = final_cash_entered
    - discrepancy_amount = calculated_discrepancy
    - closed_by_device_id = device_id del cajero
    - closed_at = now()
    - blind_close = true (marcador para no revelar totals después)
15. Calcular score de confianza del cajero basado en discrepancias históricas

ETAPA 6: Enviar al SSOT
------------------------
16. Reporte de cierre viaja en cola prioritária hacia Go/PostgreSQL
17. Disparar notificación push al dueño/administrador con resumen:
    - Total de ventas (oculto durante el proceso, ahora mostrado en reporte)
    - Fondos iniciales
    - Efectivo final
    - Discrepancy (positivo/negativo)
    - Estado: blind_close = true (marcado, pero datos sí mostrados al dueño)
18. Sincronizar vista local del cajero: turno cerrado, datos listos para próxima apertura
```

### 3.3 Resumen Que Llega al Dueño (Push Notification)

```
✅ Turno Cerrado - Ciegue completado

Cajador: [Nombre]
Sucursal: [Nombre]
Fondo inicial: $[X.XX]
Efectivo final: $[Y.XX]
Discrepancy: $[Z.XX] [positivo/negativo]
Hora de cierre: [HH:MM]

⚠️ Arqueo ciego realizado - El cajero no vio el total esperado antes de cerrar.

Ver reporte completo en la app.
```

### 3.4 Post-Cierre: Qué Muestra el Dueño

Una vez cerrado (con blind_close = true), el dueño ve en su dashboard:

- **Total de ventas del turno:** Sí, mostrado (fue capturado durante el turno)
- **Fondo inicial:** Valor configurado al apertura
- **Efectivo recaudado:** Lo que el cajero ingresó
- **Discrepancy:** Difference entre expected (basado en ventas reales + fondo inicial) y actual
- **Semáforo:** Verde (dentro de rango aceptable), Amarillo (atención), Rojo (mayor discrepancia)
- **Acciones:** Reabrir turno si fue error, notas sobre el cierre, etc.

---

## 4. Flujo Criptográfico de Vinculación (Secure Onboarding)

### 4.1 Paso a Paso: Del Token al Dispositivo Vinculado

```
ETAPA 1: Dueño Genera Token (Portal Web)
-----------------------------------------
1. Dueño entra al portal web SaaS
2. Clic en "Generar token de vinculación único"
3. Sistema Go genera:
   - token: UUID v4 (TTL 15 minutos)
   - associate: tenant_id del dueño
   - single_use: true (solo se usa una vez)
   - used: false (inicialmente)
4. Token guardado en tabla `activation_tokens` con campos: id, tenant_id, used, created_at
5. Token mostrado en pantalla y copiado por dueño

ETAPA 2: Ingresar Token en App KMP
-----------------------------------
6. Usuario abre la app KMP (POS & Gestión)
7. En pantalla de bienvenida o configuración: "Ingrese token de vinculación"
8. Usuario pega/teclea el token de 8-12 caracteres
9. App KMP valida token con backend Go:
   GET /api/v1/activation/validate?token=XYZ123

ETAPA 3: Validación en Go
-------------------------
10. Go busca token en tabla activation_tokens:
    - Si no encontrado → error "Token inválido o expirado"
    - Si ya used= true → error "Token ya utilizado"
    - Si TTL expirado (now() > created_at + 15min) → error "Token expirado"
    - Si válido → continuar

ETAPA 4: Vinculación del Dispositivo
-------------------------------------
11. Go genera/verifica device_id:
    - Device ID es UUID v4 único por dispositivo/físico
    - Si el dispositivo ya está registrado (por hardware) → usar existing device_id
    - Si nuevo dispositivo → generar nuevo device_id
    
12. Go actualiza registro del dispositivo:
    - device.tenant_id = tenant_id del token
    - device.device_id = el generado/verificado UUID
    - device.status = 'active'
    - device.role = 'cashier' (por defecto, puede cambiar luego)
    - device.branch_id = branch_id por defecto o nil
    - device.last_heartbeat = now()

13. Go genera par de claves ed25519 en el dispositivo KMP:
    - **Private key:** Almacenado en Trustlet/Keystore del dispositivo (nunca sale)
    - **Public key:** Enviada al cliente KMP, también almacenada en devices.public_key en BD
    - Las claves se generan usando el standard ed25519 (RFC 8032)
    
14. Go marca token como usado:
    - UPDATE activation_tokens SET used = true WHERE id = token_id

ETAPA 5: Usuario Crea Contraseña/PIN
-------------------------------------
15. App KMP muestra: "Cree su contraseña privada y PIN de 6 dígitos para operaciones offline"
16. Usuario ingresa:
    - password_private: Contraseña maestra (para encriptar datos locales sensibles)
    - pin_offline: PIN de 6 dígitos para acciones críticas (anulación, devolución, shift swap)
17. Estos credenciales se almacenan en keystore del dispositivo, encriptados con la clave maestra
18. El dispositivo ya está totalmente operativo:
    - Puede operar P2P en modo local (sin internet)
    - Puede firmar paquetes P2P con su clave ed25519
    - Puede sincronizar cuando haya conexión
    - Tiene acceso al SSOT (backend Go) con sus permisos

ETAPA 6: Operación Normal
--------------------------
19. Dispositivo ahora está listo para:
    - Ventas P2P locales con otros dispositivos del mismo branch/tenant
    - Sincronización cuando haya internet
    - Acceso al portal web del dueño
    - Generación y uso de PIN para acciones críticas

20. Flujo completado: No-repudio garantizado por firmas criptográficas
```

### 4.2 Seguridad Post-Vinculación

| Verificación | Frecuencia | Acción si falla |
|--------------|------------|-----------------|
| Validez de token (ya usado) | Cada operación | Rechazar y solicitar nuevo token |
| Expiración de sesión | Cada 24h o al cerrar app | Desloguear, requiere re-autenticación |
| Integridad de claves ed25519 | Cada envío P2P | Rechazar paquete, logar evento |
| Consistencia tenant_id/branch_id | Cada sincronización | Re-sync del dispositivo, posible re-vinculación |
| Actualización de heartbeat | Cada 30s (webSocket) | Si > 5min sin heartbeat → status='offline', notificar al dueño |

---

## 5. Dashboard de Seguridad y Antifraude (Dueño/Administrador)

### 5.1 Módulo Antifraude en el Dashboard

#### Indicadores Críticos (KPIs de Fraude)
| Indicador | Umbral de Alerta | Acción |
|-----------|------------------|--------|
| **Anulaciones % sobre ventas** | > 3% en periodo móvil | Revisar anulaciones del cajero, validar motivos |
| **Devoluciones % sobre ventas** | > 5% en periodo móvil | Verificar devoluciones vinculadas a tickets reales |
| **Descuentos % sobre ventas** | > 10% en periodo móvil | Revisar autorizaciones de descuentos por PIN |
| **Mermas totales** | Cualquier monto inesperado | Investigar causa: rotura, hurto, desperdicio |
| **Discrepancies de turno** | > 2% del fondo inicial | Revisar procesos dearqueo, capacitación de cajeros |
| **Operaciones P2P sospechosas** | > 0 en periodo | Revisar logs de dispositivos sospechosos |
| **Cambios de turno no autorizados** | Cualquier cambio sin firma PIN doble | Validar permutas registradas |

#### Radar de Actividades Suspensas
- **Dispositivos con status='suspicious':** Lista de dispositivos flaggeados por manipulación de reloj, firmas inválidas, accesos no autorizados
- **Intentos de acceso no autorizado:** Gráfico temporal de intentos fallidos por dispositivo/IP
- **Picos de anulaciones/devoluciones:** Comparación con periodo anterior y promedia del sector (anonimizado)

#### Reporte Forense
- **Filtrar por:** Rango de fechas, dispositivo, cajero, sucursal, tipo de operación
- **Exportar:** CSV/Excel forense con: evento, HLC, dispositivo, usuario, motivo, resultado
- **Filtro por tenant:** Solo ver datos de tu tenant (multi-tenant isolation)

### 5.2 Acciones Antifraude Disponibles para Dueño

1. **Revisar dispositivo sospechoso:** Ver historial de eventos, firmas, HLC timestamps
2. **Revocar dispositivo:** Invalidar su par de claves públicas en Go, forzar re-vinculación
3. **Anular transacción específica:** Si hay evidencia de fraude, Go puede anular (marcar como cancelled en audit_log, nunca borrar)
4. **Forzar re-sync:** Dispositivo problemático sincroniza de nuevo con validación completa
5. **Modificar permisos:** Ajustar branch_id/role de un dispositivo en el panel admin
6. **Bloqueo temporal:** Bloquear dispositivo por X horas si detectan patrones fraudulentos repetidos

### 5.3 Cumplimiento y Auditoría

- **Retención de logs:** Los registros de `audit_log` se mantienen por 7 años (configurable por ley local)
- **Acceso solo Dueño/Super-Admin:** Los registros son visibles solo para roles con permiso de finanzas
- **Integridad criptográfica:** Cada lote de audit_log entries puede ser verificado colectivamente para asegurar que no hayan sido alterados
- **Backup de auditoría:** Los logs de auditoría se replican en un bucket S3 separado y cifrado, independiente de los backups de datos operativos

---

## 6. Configuración de Helmet, CORS y Throttler en Go/NestJS

### 6.1 Helmet (Seguridad HTTP Headers)
```go
// En el middleware de inicialización de Go/NestJS
app.Use(helmet.Shelter()) // o equivalente

// Headers añadidos automáticamente:
// - X-Content-Type-Options: nosniff
// - X-Frame-Options: DENY
// - X-XSS-Protection: 1; mode=block
// - Strict-Transport-Security: max-age=31536000; includeSubDomains
// - Referrer-Policy: strict-origin-when-cross-origin
// - Content-Security-Policy: configurado por políticas externas
```

### 6.2 CORS (Cross-Origin Resource Sharing)
```go
// Configuración restrictiva por tenant
corsConfig := cors.Config{
    AllowOrigins: func(r *http.Request) []string {
        // Solo permitir orígenes del mismo tenant
        return []string{fmt.Sprintf("https://app.%s.com", tenantID)}
    },
    AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
    AllowHeaders: []string{
        "Content-Type",
        "Authorization",
        "X-Tenant-ID",
        "X-Branch-ID",
        "X-Device-ID",
    },
    AllowCredentials: true,
    MaxAge: 86400, // 24 horas
    // Exponer headers críticos
    ExposeHeaders: []string{
        "X-Rate-Limit-Limit",
        "X-Rate-Limit-Remaining",
        "X-Rate-Limit-Reset",
    },
}
app.UseCors(corsConfig)
```

### 6.3 Throttler (Límite de Tasa)
```go
// Protección contra brute force y abuso
throttlerConfig := throttler.Config{
    Rate: limiter.Limit{ // 100 requests por minuto por IP/tenant
        Duration: time.Minute,
        MaximumRequests: 100,
    },
    BlockDuration: time.Hour, // Bloqueo por 1 hora después de exceder
    LimitBy: func(r *http.Request) string {
        // Limitar por tenant_id + device_id combinado
        return fmt.Sprintf("%s:%s", r.Header.Get("X-Tenant-ID"), r.Header.Get("X-Device-ID"))
    },
    SkipSuccessfulRequests: true, // No contar requests exitosos pesadamente
}
app.UseThrottle(throttlerConfig)
```

### 6.4 Validación Global Pipe (NestJS Style)
```typescript
// En main.ts o app.module.ts
app.useGlobalPipes(new ValidationPipe({
    whitelist: true, // Quitar propiedades no definidas en DTOs
    forbidNonWhitelisted: true, // Error si el DTO tiene props no whitelisted
    transform: true, // Transformar tipos automáticamente (string → number, etc.)
    errorHttpStatusCode: 400, // Status code para errores de validación
    validator: new ClassValidatorValidator(), // Usar class-validator/class-transformer
}))

// Ejemplo DTO para operación P2P
@SellSaleDto {
  @IsNotEmpty()
  @IsUUID('4')
  eventId: string;
  
  @IsNotEmpty()
  @IsString()
  tenantId: string;
  
  @IsNotEmpty()
  @IsString()
  branchId?: string; // nulo para Dueño/Admin
  
  @IsNotEmpty()
  @IsUUID('4')
  deviceId: string;
  
  @IsNotEmpty()
  @IsString()
  eventType: 'sale' | 'return' | 'adjustment' | 'shift_swap' | 'inventory_transfer' | 'close_shift';
  
  @IsNotEmpty()
  @IsObject()
  payload: any;
  
  @IsNotEmpty()
  @IsString()
  signature: string;
  
  @IsOptional()
  @IsInt64()
  hlcTimestamp?: number;
}
```

### 6.5 Excepción Global Filter
```typescript
// Captura todos los errores y los estandariza
app.useGlobalFilters(new GlobalExceptionFilter());

// Responde siempre con esta estructura:
{
  status: 'error' | 'success',
  message: 'Descripción legible del error',
  errorCode: 'VALIDATION_ERROR' | 'AUTHORIZATION_ERROR' | 'NOT_FOUND' | 'CONFLICT' | etc.,
  timestamp: ISO fecha/hora,
  path: ruta solicitada,
  requestId: uuid v4 para rastreo
}
```

---

## 7. Convenios de Seguridad Finales

### 7.1 Nunca Confiar en Datos Entrantes
- Toda dato veniente del cliente (KMP dispositivo) o P2P debe ser validado en Go
- **Nunca** fiarse del `hlc_timestamp` del paquete solo para ordenamiento - verificar consistencia
- **Nunca** fiarse del `branch_id` o `tenant_id` del paquete - consultar BD para verificar
- **Nunca** fiarse de la firma sin verificar contra `public_key` en BD

### 7.2 Principio de Mínimo Privilegio
- Los dispositivos solo pueden operar en su `branch_id` asignado
- Los roles tienen el mínimo de permisos necesarios para su función
- Las APIs retornan solo los datos que el rol está autorizado a ver

### 7.3 Defensa en Profundidad
1. **Nivel HTTP:** Helmet + CORS + Throttler
2. **Nivel Aplicación:** ValidationPipe + GlobalExceptionFilter
3. **Nivel API:** Guardas de rol y scope en cada endpoint
4. **Nivel BD:** Row-Level Security (RLS) policies
5. **Nivel Criptográfico:** Firmas ed25519 en cada paquete P2P
6. **Nivel Lógico:** HLC ordering y resolución de conflictos

### 7.4 Monitoreo y Alertas
- **Health checks:** Endpoint `/health` que verifica: BD conectada, RLS activadas, claves P2P válidas
- **Metrics:** Contadores de operaciones por rol, tasa de rechazos, intentos fallidos de acceso
- **Alertas automáticas:** Si se detectan patrones de fraude (ej. > 3 anulaciones en 10 ventas por mismo dispositivo)
- **Reportes periódicos:** Semanales/mensuales de seguridad enviados al dueño y al super-admin

### 7.5 Respuesta a Incidentes de Seguridad
1. **Detectar:** Monitoreo alerta sobre actividad sospechosa
2. **Isolar:** Marcar dispositivo(s) sospechoso(s) con `status='suspicious'` en BD
3. **Revocar:** Invalidar claves públicas, forzar re-vinculación
4. **Investigar:** Revisar audit_log entries para el período de la incidencia
5. **Notificar:** Al dueño y/o super-admin con evidencias
6. **Reponer:** Si fue falso positivo, limpiar flags y restaurar operaciones normales
7. **Documentar:** Incidente añadido a reporte de seguridad trimestral