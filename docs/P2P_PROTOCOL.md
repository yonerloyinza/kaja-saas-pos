# Protocolo P2P y Motor de Sincronización

## 1. Formato de Paquete P2P

Cada paquete交换 entre dispositivos P2P sigue este esquema JSON estructurado:

```json
{
  "id": "uuid-v4",
  "tenant_id": "string (obligatorio)",
  "branch_id": "string (opcional, nulo para rol Dueño/Admin)",
  "device_id": "string (identificador único del dispositivo KMP)",
  "sender_role": "cashier|admin|owner",
  "event_type": "sale|return|adjustment|shift_swap|inventory_transfer|close_shift",
  "hlc_timestamp": "int64 (Reloj Lógico Híbrido)",
  "payload": "object (datos estructurados de la transacción)",
  "signature": "string (firma ed25519 del contenido firmado)",
  "prev_event_id": "uuid (id del evento anterior en la cadena, para encadenamiento)",
  "device_timestamp": "int64 (timestamp físico en ms, opcional para debugging)"
}
```

### Campos Detalle:

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `id` | uuid | Identificador único del evento/paquete |
| `tenant_id` | string | ID del tenant/negocio (validación obligatoria en Go) |
| `branch_id` | string | ID de la sucursal (nulo para Dueño/Admin que ven todo) |
| `device_id` | string | Device ID del dispositivo remitente |
| `sender_role` | enum | Rol del remitente: cashier|admin|owner |
| `event_type` | enum | Tipo de evento: sale, return, adjustment, shift_swap, inventory_transfer, close_shift |
| `hlc_timestamp` | int64 | **Reloj Lógico Híbrido** - Provee orden total parcial |
| `payload` | object | Datos de la transacción (varía por event_type) |
| `signature` | string | **Firma ed25519** sobre el contenido firmado (id + tenant_id + branch_id + device_id + event_type + hlc_timestamp + payload) |
| `prev_event_id` | uuid | Para encadenamiento lógico y detección de brechas |
| `device_timestamp` | int64 | Timestamp físico en ms (solo para debugging, no para ordenamiento) |

---

## 2. Firmas Criptográficas (ed25519)

### 2.1 Generación de Pares de Claves
- Cada dispositivo KMP genera **una sola vez** al momento de la vinculación segura:
  - **Clave privada:** Almacenada en Trustlet/Keystore del dispositivo (nunca sale del dispositivo)
  - **Clave pública:** Enviada al backend Go y almacenada en la tabla `devices.public_key`
- **Nunca** se comparten claves privadas entre dispositivos

### 2.2 Proceso de Firma (Local en Dispositivo KMP)
```
1. Construir contenido a firmar:
   contenido = JSON.stringify({
     id: paquete.id,
     tenant_id: paquete.tenant_id,
     branch_id: paquete.branch_id,
     device_id: paquete.device_id,
     event_type: paquete.event_type,
     hlc_timestamp: paquete.hlc_timestamp,
     payload: paquete.payload
   })

2. Firmar con clave privada del dispositivo:
   signature = ed25519_sign(private_key, contenido)

3. Adjuntar firma al paquete:
   paquete.signature = signature (base64 encoded)
```

### 2.3 Validación en Go (Backend SSOT)
```
1. Extraer sender_device_id del paquete entrante
2. Consultar devices table: SELECT public_key FROM devices WHERE device_id = sender_device_id
3. Verificar tenant_id coincide con el tenant del validador
4. Verificar branch_id coincide (o rolDueño/Admin)
5. Validar firma:
   ok = ed25519_verify(public_key, contenido, signature)
6. Si ok → continuar con reconciliación
   Si NO → rechazar paquete, registrar en audit_log, marcar device suspicious
```

### 2.3 Prevención de Falsificación e Inyección
- **Falsificación:** Impossible sin la clave privada del dispositivo original (reside en Trustlet)
- **Inyección entre compañeros:** Un dispositivo solo acepta paquetes donde:
  - `payload.tenant_id` == su tenant_id configurado
  - `payload.branch_id` == su branch_id configurado (o rol Dueño/Admin)
  - `signature` es válida contra `sender_device_id`'s public key
- **Resultado:** El portador no puede alterar ni una sola cifra en el camino P2P

---

## 3. Reloj Lógico Híbrido (HLC)

### 3.1 Concepto
El HLC combina tiempo físico y reloje lógico para proveer:
- **Orden total parcial:** Si evento A happen-before evento B, entonces HLC(A) < HLC(B)
- **Conciencia de tiempo físico:** Cuando los eventos están separados en tiempo, el HLC refleja el orden físico

### 3.2 Algoritmo HLC

#### En Dispositivo KMP (emisor):
```
Inicializar: hlc = { logical: 0, physical: now() }

Al generar cada evento:
1. hlc.logical = hlc.logical + 1
2. hlc.physical = max(hlc.physical, now()) 
   // Si now() > hlc.physical, usar now(); sino mantener hlc.physical
3. HLC del evento = hlc (combinar logical y physical en formato int64)
4. Retornar HLC como timestamp del evento

Formato int64 HLC:
   [32 bits lógico][32 bits físico unix timestamp ms]
   // O el formato que se elija, asegurando que:
   // - Siempre hlc1 < hlc2 si happen-before
   // - Si now1 < now2 físicamente, el refleja en el HLC
```

#### En Go (receptor y reconciliación):
```
Al recibir evento P2P con HLC:
1. Comparar con HLC actual del receptor
2. Adoptar: nuevo_hlc = max(hlc_recibido, hlc_actual) + 1 (para propio evento)
3. Usar HLC para ordenar en la tabla sync_log
4. Resolver conflictos:
   - Si HLC nuevo < HLC existente: el evento existente gana (es más antiguo en causal)
   - Si HLC nuevo > HLC existente: el nuevo evento gana
   - Si HLC nuevo == HLC existente: empate raro -> resolver por ID de evento o fecha física
```

### 3.3 Propiedades en Go/PostgreSQL

```sql
-- Tabla sync_log con HLC
CREATE TABLE sync_log (
  id UUID PRIMARY KEY,
  hlc_timestamp BIGINT NOT NULL, -- HLC combinado en int64
  event_type VARCHAR(50) NOT NULL,
  status VARCHAR(50) DEFAULT 'pending',
  resolved_at TIMESTAMP WITH TIME ZONE,
  
  -- Para resolución de conflictos
  conflict_count INTEGER DEFAULT 0,
  resolution VARCHAR(50) DEFAULT 'pending', -- winner, loser, merged
  
  -- Timestamps de ayuda
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Índice para ordenamiento y conflicto detection
CREATE INDEX idx_sync_log_tenant_hlc ON sync_log (tenant_id, hlc_timestamp DESC);
CREATE INDEX idx_sync_log_status_hlc ON sync_log (status, hlc_timestamp DESC);
```

### 3.4 Resolución de Conflictos en Go

#### Escenario 1: Sobreventa de Stock
```
1. Evento A: venta de 1 producto, HLC = 100
2. Evento B: venta de 1 producto (stock ya 0), HLC = 101
3. Llegar ambos a Go en orden distinto por P2P
4. Go ordena por HLC: evento A (100) antes que B (101)
5. Validación: stock disponible al HLC 100 = sí, al HLC 101 = no (ya vendido)
6. Resultado: Evento A ganador, Evento B rechazado o marcado como conflictivo
7. Stock oficial queda: -1 (solo la venta A consolidada)
```

#### Escenario 2: Doble Cierre de Turno
```
1. Cajero A cierra turno HLC = 200
2. Cajero B cierra turno HLC = 201 (sobre la misma caja, sin conocimiento)
3. Ambos paquetes llegan a Go en distinto orden
4. Go verifica: branch_id mismo, device_id diferente
5. Ordenar por HLC: el primero en tiempo causal gana
6. El segundo recibe: "Conflicto: doble cierre detectado, el cierre HLC 200 es oficial"
7. Se registra warning en audit_log, el segundo cierre no altera los números oficiales
```

#### Escenario 3: Conflicto tenant/branch
```
1. Dispositivo X (tenant_id=T1, branch_id=B1) intenta subir paquete con
   tenant_id=T2, branch_id=B2
2. Go valida: tenant_id T2 no pertenece a este device
3. Acción: Rechazo automático con error code 409
4. Registro: audit_log entry "Intento de acceso no autorizado: device X trying T2/B2"
5. Dispositivo X marcado con status='suspicious' si repetido
```

---

## 4. Flujo Completo: P2P → SSOT Reconciliación

```
ETAPA 1: Origen Local (Dispositivo KMP)
--------------------------------------
1. Cajero opera en POS offline
2. Cada mutación (venta, ajuste, etc.) genera evento local
3. HLC incrementado localmente en el dispositivo
4. Evento firmado localmente con ed25519 private key
5. Almacenado en outbox log local (SQLDelight/Room KMP)
6. Evento visible en vista local P2P Local Sync

ETAPA 2: Sincronización P2P Local
---------------------------------
7. Dispositivos en mismo local descubren vía mDNS/NSD
8. Establecen conexión HTTP/Ktor entre pares
9. Intercambian eventos firmados P2P
10. Cada dispositivo valida firmas y permisos (tenant_id, branch_id)
11. Eventos válidos aplicados localmente con HLC ordering
12. Eventos inválidos rechazados con log en audit

ETAPA 3: Subida al Backend Go (Gateway)
----------------------------------------
13. Dispositivo con conexión a internet actúa como gateway
14. Recoge todos los paquetes del outbox local
15. Envía al backend Go en lote (batch) via HTTPS
16. Paquetes cifrados TLS, firmas ya incluidas

ETAPA 4: Reconciliación en Go/PostgreSQL
-----------------------------------------
17. Go valida cada paquete:
    a. Firma ed25519 verificada contra public_key en DB
    b. tenant_id y branch_id verificados contra device_id
    c. HLC ordering aplicado para orden causal
    d. Conflictos detectados y resueltos (stock, doble cierre, etc.)
18. Evento validado → INSERT en tabla sync_log con status='validated'
19. Datos oficiales actualizados en tablas centrales (sales, inventory, shifts, etc.)
20. status changed a 'merged' en sync_log

ETAPA 5: Broadcast Estado Oficial
----------------------------------
21. Go emite estado oficial a todos los nodos P2P:
    - Actualizar vistas locales de cada dispositivo
    - HLC actualizado en dispositivos receptores
    - Notificación de conflictos resueltos (o inexistentes)
22. Dispositivos actualizan su vista local con el estado SSOT
23. Sincronización status cambia de "Pendientes por subir" a "Nube Sync" o "P2P Local Sync"

ETAPA 6: Consistencia Final
----------------------------
24. Todos los nodos tienen el mismo estado oficial
25. No hay versiones conflictivas en ningún dispositivo
26. La contabilidad es coherente y auditables
```

---

## 5. Manejo de Errores y Casos Edge

| Escenario | Comportamiento |
|-----------|----------------|
| Firma inválida | Paquete rechazado, audit_log entry, device marcado suspicious |
| tenant_id mismatch | Rechazo automático, error 409, no entrega de datos |
| branch_id mismatch (rol no-Dueño) | Rechazo automático |
| HLC muy en el futuro (> 5 min) | Warning, solicitar re-sync, no rechazar automático pero logar |
| HLC muy en el pasado (> 1 hora) | Solicitar re-sync completo del dispositivo |
| Paquete duplicado (mismo id) | Ignorar segundo, mantener primero |
| Red cortada durante subida | Outbox log mantiene evento local, re-intento al recuperar conexión |
| Dispositivo perdido/robado | Revocar claves públicas en Go, nuevos dispositivos se vinculan con nuevos tokenes |
| Reconciliación manual forzada | Admin puede triggers re-sync desde el panel super-admin |