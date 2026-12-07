# Dashboards de Control y Worker de Backups/Dumps

## 1. Dashboard Estratégico (Dueño / Administrativo)

### 1.1 Layout y Diseño Visual

#### Estructura del Dashboard
El dashboard estratégico sigue un diseño "mission control" con paneles organizados por prioridad:

```
+===================================================================+
|  HEADER: Nombre del Tenente | Fecha actual | Notificaciones       |
+===================================================================+
|  PANEL 1: Ventas & Ganancia (Resumen Ejecutivo)                 |
|  PANEL 2: Monitor de Locales (Estado en Tiempo Real)            |
|  PANEL 3: Inventario & Capital Invertido                        |
|  PANEL 4: Radar Antifraude (KPIs Críticos)                     |
|  PANEL 5: Estado de Sincronización (Todos los nodos)            |
+===================================================================+
|  FOOTER: Enlaces rápidos | Ayuda | Cerrar sesión              |
+===================================================================+
```

#### Colores y Tipografía
- **Colores semáforos:** Verde (#22c55e) = OK, Amarillo (#eab308) = Warning, Rojo (#ef4444) = Error
- **Fondo:** Dark mode optimizado para entornos de tienda (menor fatiga visual)
- **Tipografía:** Inter/SF Pro para legibilidad en pantallas grandes
- **Íconos:** Linealucicons o similar, estilo línea única, colores semáforo

### 1.2 Paneles Detallados

#### PANEL 1: Ventas & Ganancia (Resumen Ejecutivo)
**Gráficos incluidos:**

1. **Ventas Brutas vs. Ganancia Neta (Línea Temporal)**
   - Eje X: Fechas (último mes, trimestre, año)
   - Eje Y: Monto en USD (o moneda local)
   - Dos líneas: Ventas brutas (área clara), Ganancia neta (área sombreada)
   - Filtro por: Sucursal, moneda, periodo

2. **Saldo por Moneda (Pastel Apilado)**
   - Desglose: USD, COP, EUR, etc. con % sobre total
   - Mostrar cuánto dinero físico hay en cada moneda por sucursal
   - Click para ver detalle por sucursal

3. **Ticket Promedio y Total de Transacciones**
   - Valor numérico grande y destacado
   - Tendencia comparada vs. periodo anterior
   - Número total de transacciones cerradas

**Datos adicionales (acordeón expandible):**
- Ventas por hora (heatmap de actividad)
- Top 10 productos más vendidos
- Total de devoluciones y anulaciones (con % sobre ventas)
- Descuentos totales y monto promedio

#### PANEL 2: Monitor de Locales (Estado en Tiempo Real)
**Tabla condensada con estado de cada sucursal:**

| Sucursal | Abierta? | Turnos Activos | Descuadre Actual | Sincronización | Última Actualización |
|----------|----------|----------------|------------------|----------------|---------------------|
| Sucursal 1 | 🟢 | 2 turnos | $0.00 | Nube Sync | Hace 5 min |
| Sucursal 2 | 🟢 | 1 turno | +$15.50 | P2P Local | Hace 12 min |
| Sucursal 3 | 🔴 | 0 turnos | -$50.00 | Pendiente | Hace 45 min |

**Indicadores visuales:**
- 🟢 Verde: Todo normal, sincronizado
- 🟡 Amarillo: Alertas menores, sincronización pending
- 🔴 Rojo: Problemas críticos (sin sincronizar, descuadre mayor)

**Acciones rápidas desde el panel:**
- Forzar re-sync de una sucursal
- Ver reporte detallado de una sucursal
- Enviar notificación push a dispositivos de esa sucursal

#### PANEL 3: Inventario & Capital Invertido
**Gráficos y métricas:**

1. **Capital Invertido vs. Rotación**
   - Barra: Capital total en inventario actual
   - Línea: Valor de ventas del periodo
   - Ratio: Rotación de inventario (ventas / capital invertido)

2. **Productos Estrella (Top 20%)**
   - Lista de SKUs que generan el 80% de las ventas
   - Indicador: "Estrella" ⭐ al lado
   - Velocidad de rotación y stock actual

3. **Productos "Hueso" (Menor Rotación)**
   - SKUs con menor movimiento en los últimos 30 días
   - Sugerencia: Promoción o liquidación
   - Días en inventario

4. **Alerta de Stock Bajo**
   - Cuántos SKUs están por debajo del mínimo configurado
   - Lista desplegable con: SKU, nombre, stock actual, mínimo, branch
   - Botón "Solicitar reabastecimiento" (crea orden de compra pending)

**Métricas adicionales:**
- Total de SKUs activos por tenant
- SKUs con stock cero (agotado)
- Valor total del inventario (stock actual × costo promedio ponderado)
- Mermas del periodo (comparado con periodo anterior)

#### PANEL 4: Radar Antifraude (KPIs Críticos)
**Cuatro indicadores principales en tarjetas grandes:**

1. **Anulaciones % sobre Ventas**
   - Valor: Ej. "2.3%" 
   - Umbral: Verde < 3%, Amarillo 3-5%, Rojo > 5%
   - Tendencia: Flecha ↑/↓ comparado con periodo anterior
   - Número absoluto: Total anulaciones este mes

2. **Devoluciones % sobre Ventas**
   - Valor: Ej. "4.1%"
   - Umbral: Verde < 5%, Amarillo 5-10%, Rojo > 10%
   - Tendencia comparada

3. **Descuentos % sobre Ventas**
   - Valor: Ej. "8.7%"
   - Umbral: Verde < 10%, Amarillo 10-15%, Rojo > 15%
   - Incluye: Descuentos por PIN, promociones automáticas, bonificaciones

4. **Mermas Totales (Monto)**
   - Valor: Ej. "$1,250.00"
   - Comparado con periodo anterior: ↑ 12% o ↓ 5%
   - Desglose por causa: Rotura, hurto, desperdicio, error

**Tarjetas secundarias:**
- Operaciones P2P sospechosas: 0 (este periodo)
- Intentos de acceso no autorizado: 2 (este periodo)
- Discrepancies de turno fuera de rango: 1 (este periodo)

#### PANEL 5: Estado de Sincronización (Todos los Nodos)
**Vista completa de la salud del sistema P2P + Nube:**

```
ESTADO GENERAL DEL SISTEMA
├─ 🟢 Nube Sync: Operativo (última sincronización: hace 2 min)
├─ 🟡 P2P Local: 14 dispositivos conectados, 3 pending upload
├─ 🔴 Pendientes por SSOT: 23 transacciones locales sin subir al backend
│  └─ Detalle: Ver transacciones pendientes
└─ 💚 Integridad de Datos: Todos los HLC Orderings válidos
```

**Desglose por sucursal:**
| Branch | Dispositivos | Local Sync | Nube Sync | Pendientes | Última Conexión |
|--------|-------------|------------|-----------|------------|-----------------|
| B-001 | 3 | ✅ | ✅ | 0 | Hace 2 min |
| B-002 | 5 | ⚠️ | ✅ | 5 | Hace 15 min |
| B-003 | 2 | ❌ | ❌ | 12 | Hace 2 horas |

**Acciones masivas:**
- "Sincronizar todo" - Forzar upload de todos los pending al backend
- "Revisar dispositivos offline" - Ver qué dispositivos no se conectan desde hace > 1 hora
- "Estado saludable" - Ver resumen general

### 1.3 Micro-interacciones y UX

- **Hover states:** Tarjetas levantan sombra, KPIs muestran valor adicional al pasar mouse
- **Pull-to-refresh:** En dispositivos táctiles, arrastre hacia abajo para actualizar
- **Skeleton loaders:** Mientras cargan los datos, mostrar estructura ósea animada
- **Error boundaries:** Si falla un panel, no afecta el resto; mostrar error localizado con botón "Reintentar"
- **Responsive:** En móvil/tablet, los paneles se apilan verticalmente; en web desktop, disposición en grid

### 1.4 Acciones desde el Dashboard Estratégico

1. **Forzar cierre de turno:** Enviar comando a un dispositivo específico para que cierre turno (conarqueo ciego)
2. **Generar reporte bajo demanda:** Crear dump de datos para periodo seleccionado
3. **Enviar notificación push:** A todos los dispositivos o seleccionados
4. **Re-sync manual:** Forzar sincronización de un branch o dispositivo específico
5. **Modificar permisos:** Ajustar branch_id o rol de un dispositivo desde el panel
6. **Ver log de auditoría:** Filtrar y ver eventos recientes del sistema

---

## 2. Dashboard Operativo (Trabajador / Cajero)

### 2.1 Layout Simplificado

El dashboard del trabajador se enfoca en su tarea actual y minimiza distracciones:

```
+===================================================================+
|  HEADER: Bienvenido [Nombre] | Turno Actual                  |
+===================================================================+
|  ¡Hoy es [Día!] | [Hora Actual]                              |
+-------------------------------------------------------------------+
|  ⭐ MI TURNO HOY                                                    |
|  Turno: Mañana | Inicio: 06:00 | Fin estimado: 14:00            |
|  Estado: ▶️ En curso | Sincronización: 🟢 Nube Sync          |
+-------------------------------------------------------------------+
|  📊 MÉTRICAS DE ESTE TURNO                                         |
|  Ventas totales: $[-] (no revelado antes del cierre ciego)         |
|  Clientes atendidos: 24                                            |
|  Ticket promedio: $[-]                                             |
|  Descuentos otorgados: 2                                           |
+-------------------------------------------------------------------+
|  ⚠️ ALERTAS ACTIVAS                                                 |
|  • Stock bajo: Leche 2 unidades restantes                          |
|  • Permuta pendiente: Intercambio con María (pendiente firma)      |
+-------------------------------------------------------------------+
|  📱 ESTADO DE SINCRONIZACIÓN                                         |
|  Nube Sync: 🟢 Todos mis datos están en el backend                 |
|  P2P Local: 🟡 Sincronizando con compañeros de caja              |
|  Pendientes: 0 transacciones por subir                             |
+-------------------------------------------------------------------+
|  📋 PRÓXIMOS ACTOS                                                    |
|  • Pausa para almuerzo: 10:00 - 10:15                              |
|  • Cambio de turno con [Nombre]: 14:00                             |
+===================================================================+
|  BOTÓN ACCION RÁPIDA: "Ver mis ventas pendientes de subir"          |
+===================================================================+
```

### 2.2 Elementos Detallados

#### 2.2.1 Mi Turno de Hoy
- **Bloque horario:** Mañana (06:00-14:00), Tarde (14:00-22:00), Completo (06:00-22:00)
- **Estado:** ▶️ En curso, ⏸️ Pausa, ✅ Cerrado, 🔴 Ausente
- **Sincronización:** Indicador pequeño que muestra estado actual
- **Horario estimado de fin:** Basado en bloques configurados

#### 2.2.2 Métricas de este Turno
- **Ventas totales:** Mostrado solo al cierre ciego (nunca durante el turno)
  - Durante el terminal: Solo se ven métricas intermedias genéricas
  - El indicador muestra "Ventas: [-]" para no revelar el total esperado
- **Clientes atendidos:** Número entero, visible durante el turno
- **Ticket promedio:** Solo visible al cierre, durante el tour muestra "Promedio: [-]"
- **Descuentos otorgados:** Contador visible (ej. "2 descuentos hoy")

**Regla de oro:** "Nunca revelar el total esperado antes del cierre ciego"

#### 2.2.3 Alertas Activas
**Alertas que pueden aparecer durante el turno:**

1. **Stock bajo por SKU:**
   - Formato: "Stock bajo: [SKU nombre] [X] unidades restantes"
   - Umbral: Cuando `current_stock <= min_stock_alert` configurado en inventario
   - Acción: "Solicitar reabastecimiento" o "Marcar como agotado"

2. **Permuta pendiente:**
   - Formato: "Permuta pendiente: Intercambio con [Nombre] (pendiente firma PIN)"
   - Cuando un compañero solicitó permuta y está esperando firma del trabajador
   - Acción: "Firmar permuta con PIN" o "Rechazar permuta"

3. **Sincronización pending:**
   - Formato: "Sincronizando con 3 compañeros P2P" o "Subiendo 5 transacciones al cloud"
   - Cuando hay transacciones locales sin subir al backend SSOT
   - Acción: "Subir ahora" o "Sincronizar later"

4. **Alerta de turno próximo a terminar:**
   - Formato: "Termina en 30 min" o "Faltan 2 horas para tu turno"
   - Aparece cuando faltan 2 horas o menos del turno programado

5. **Pedido de reabastecimiento entrante:**
   - Cuando el dueño o admin ha creado una orden de compra para tu branch
   - Mostrar en el dashboard como notificación

#### 2.2.4 Estado de Sincronización
**Tres estados posibles con indicadores visuales:**

1. **🟢 Nube Sync:**
   - Significado: Todos los eventos de este turno ya se subieron al backend Go
   - Datos: "Todos mis datos están en el backend"
   - Acciones: Ninguna necesaria

2. **🟡 P2P Local Sync:**
   - Significado: Hay transacciones sincronizadas con compañeros P2P locales, pero aún no subidas al cloud
   - Datos: "Sincronizando con [N] compañeros de caja"
   - Acciones: "Ver compañeros sincronizados" o "Subir al cloud"

3. **🔴 Pendientes por subir al SSOT:**
   - Significado: Hay transacciones locales que aún no han sido sincronizadas ni P2P ni al cloud
   - Datos: "Tengo [N] transacciones pendientes de subir"
   - Acciones: "Subir ahora" (trigger upload al backend Go)

**Indicador interactivo:**
- Al tocar el indicador de sincronización, mostrar lista detallada:
  - "Venta #1024 - $45.00 - Pendiente desde 10:30"
  - "Devolución #108 - $22.50 - Pendiente desde 11:15"
  - Botón "Subir todas" para enviar todas al backend

#### 2.2.5 Próximos Actos
- **Pausa programada:** Hora y duración de la pausa laboral
- **Cambio de turno:** Cuándo y con quién se realizará el cambio
- **Alertas de reunión:** Si hay comunicados del dueño o admin

### 2.3 Acciones Rápidas Disponibles

1. **Solicitar reabastecimiento:** Crear orden de compra pending para SKU con stock bajo
2. **Firmar permuta de turno:** Ingresar PIN de 6 dígitos para validar cambio de turno con compañero
3. **Ver transacciones pendientes:** Listar y subir transacciones locales al backend
4. **Ver alertas de stock:** Ver lista completa de SKUs con stock bajo en tu branch
5. **Cerrar turno actual:** Iniciar proceso dearqueo ciego (blind close)
6. **Ver notificaciones del dueño:** Mensajes o alertas enviadas desde el panel estratégico

### 2.4 Indicador Visual de Sincronización (Resumen)

```
+-------------------+------------------------------------------+
|  🟢 Nube Sync     | Todos mis datos están actualizados en    |
|                 | el backend Go. No hay elementos pending. |
+-------------------+------------------------------------------+
|  🟡 P2P Local Sync| Sincronicé con compañeros en la tienda. |
|                 | aún hay elementos por subir al cloud.    |
+-------------------+------------------------------------------+
|  🔴 Pendientes SSOT| Tengo [N] transacciones locales que     |
|                | aún no suben al backend. Urgente subirlas.|
+-------------------+------------------------------------------+
```

Al tocar el indicador, expandir con detalles de qué elementos son y cuánto tiempo llevan pending.

---

## 3. Worker de Backups y Dumps Bajo Demanda

### 3.1 Backups Diarios Automatizados

#### 3.1.1 Configuración y Ejecución
- **Disparador:** Cron job configurado en el contenedor Go/NestJS
- **Horario:** Daily a las 02:00 AM (hora de la base de datos, configurable por tenant timezone)
- **Frecuencia:** Cada 24 horas, sin intervención humana

#### 3.1.2 Proceso de Backup Paso a Paso

```
ETAPA 1: Inicio del Worker
-------------------------
1. Worker se dispara según cron schedule
2. Verificar salud del sistema:
   - ¿Base de datos PostgreSQL respondiendo? Sí → Continuar
   - ¿Hay otro backup en progreso? Sí → Esperar y logar error
   - ¿Último backup exitoso hace > 24h? Sí → Continuar
   - Si no → Loguear "Backup skippeado, el de ayer aún no completó"

ETAPA 2: Generación del Dump
----------------------------
3. Ejecutar pg_dump filtrado por tenant_id:
   pg_dump -h postgres -U user -d dbname \
     --data-only \
     --schema=public \
     --toggle=disable_triggers \
     --file=/tmp/backup_raw.sql \
     --where="tenant_id = 'tenant-uuid-aqui'"

4. Opcional: Usar lógica Prisma/Go en lugar de pg_dump puro:
   - Iterar por tablas críticas filtrando por tenant_id
   - Generar INSERTs en lotes para controlar tamaño
   - Mejor control sobre qué tablas incluir/excluir

ETAPA 3: Compresión y Cifrado
--------------------------------
5. Comprimir archivo:
   gzip /tmp/backup_raw.sql → /tmp/backup.sql.gz

6. Cifrar con AES-256:
   openssl enc -aes-256-cbc -salt -in /tmp/backup.sql.gz -out /tmp/backup.enc \
     -pass pass:contrasena_del_día (o clave derivada KMS)

   O usar pgcrypto dentro de PostgreSQL:
   CREATE ENCRYPTED BACKUP con políticas configuradas

ETAPA 4: Subida a Almacenamiento Externo
------------------------------------------
7. Subir archivo cifrado a S3 compatible:
   aws s3 cp /tmp/backup.enc s3://backups/tenant-uuid-aqui/daily/$(date +%Y-%m-%d).sql.gz.enc

8. Verificar subida:
   - Headers de S3 confirmados
   - Tamaño de archivo reportado
   - Permisos: Solo el dueño de ese tenant y el super-admin pueden acceder

ETAPA 9: Registro en Base de Datos
-----------------------------------
9. Registrar en tabla `backups`:
   INSERT INTO backups (
     tenant_id,
     filename,
     file_size,
     storage_path,
     encrypted,
     status,
     due_date
   ) VALUES (
     'tenant-uuid-aqui',
     'daily_backup_' || DATE_TRUNC('day', now()) || '.sql.gz.enc',
     filesize('/tmp/backup.enc'),
     's3://backups/tenant-uuid-aqui/daily/' || DATE_TRUNC('day', now()) || '.sql.gz.enc',
     true,
     'completed',
     now() + interval '24 hours'
   );

ETAPA 10: Notificación y Limpieza
------------------------------------
10. Enviar notificación al dueño:
    - "✅ Backup diario completado"
    - Tamaño del archivo
    - Fecha y hora
    - Enlace de descarga (por 24h)

11. Limpiar archivos temporales:
    rm -f /tmp/backup_raw.sql /tmp/backup.sql.gz /tmp/backup.enc

12. Finalizar worker con status 'completed'
```

#### 3.1.3 Parámetros de Configuración
- **Retención:** Mantener los últimos 30 backups diarios por tenant (configurable)
- **Cifrado:** AES-256 siempre, claves rotadas cada 90 días via KMS
- **Compresión:** gzip nivel 6-9 (balance velocidad/tamaño)
- **Almacenamiento:** S3 compatible (AWS S3, DigitalOcean Spaces, MinIO, etc.)
- **Bucket por tenant:** Aislamiento total de backups entre tenants

### 3.2 Dump Bajo Demanda (Dueño)

#### 3.2.1 Disparador
- **Ubicación:** Portal web del Dueño, panel lateral o menú "Configuración"
- **Botón:** "Descargar respaldo de mis datos" o "Exportar mis datos"
- **Acceso:** Solo disponible para rol Dueño (validado por tenant_id en sesión)

#### 3.2.2 Flujo Asíncrono de Worker

```
ETAPA 1: Solicitud y Validación
--------------------------------
1. Dueño hace clic en "Descargar respaldo de mis datos"
2. Frontend valida sesión: ¿Es Dueño del tenant?
3. Go recibe request y valida permisos:
   - SELECT role FROM users WHERE device_id = current_device
   - Verificar role = 'owner' AND tenant_id coincide
4. Si no tiene permiso → error 403 "No tiene permisos de backup"
5. Si tiene permiso → continuar

ETAPA 2: Iniciar Worker Asíncrono
----------------------------------
6. Responder al frontend inmediatamente:
   {
     "status": "processing",
     "message": "Generando respaldo de sus datos...",
     "requestId": "uuid-v4-para-tracking"
   }
7. Disparar worker en background (cola de mensajes, Job scheduler, o HTTP async):
   - Cola: RabbitMQ, AWS SQS, o NimbusQL
   - Endpoint: POST /api/v1/backups/trigger?type=full_dump
   - El worker se encarga del resto sin bloquear la UI

ETAPA 3: Proceso de Dump en Streaming
---------------------------------------
El worker ejecuta estas etapas:

ETAPA 3A: Extraer Datos de PostgreSQL
--------------------------------------
1. Conectar a BD con cursor iternable (no cargar todo en memoria)
2. Para cada tabla crítica, filtrar por tenant_id:
   - sales (todas las ventas del tenant)
   - inventory (stock actual y movimientos)
   - customers (clientes del tenant, si aplica)
   - users (usuarios del tenant, sin passwords sensibles)
   - shifts (turnos del tenant)
   - settings (configuración general por tenant)
   
3. Usar COPY command o cursores FETCH para streaming:
   - Evitar OFFSET/LARGE LIMIT que sean lentos
   - Usar WHERE tenant_id = 'uuid' en cada query
   - Tamaño de lote: 1000-5000 registros por lote

ETAPA 3B: Generar Archivos de Salida
--------------------------------------
El ZIP contiene 4 archivos principales:

1. `database.sql` - PostgreSQL dump filtrado
   - CREATE TABLE statements (solo estructura necesaria)
   - INSERT statements con datos filtrados por tenant_id
   - Solo tablas críticas (ver lista abajo)
   - Aproximadamente: 5-50MB dependiendo del volumen de datos

2. `data.xlsx` - Excel con vistas resumidas
   - Hoja 1: Ventas ( columnas: fecha, hora, SKU, cantidad, monto, moneda, branch)
   - Hoja 2: Inventario (SKU, nombre, stock actual, costo promedio, min_stock, branch)
   - Hoja 3: Usuarios (solo nombre, rol, device_id - sin passwords)
   - Hoja 4: Configuración (sucursales, horarios, parámetros del sistema)
   - Formato: .xlsx optimizado (no todos los campos, solo los esenciales)
   - Aproximadamente: 0.5-5MB

3. `data.csv` - CSV alternativo/ligero
   - Mismo contenido que data.xlsx pero en formato CSV
   - Útil para importaciones a otros sistemas o análisis rápidos
   - Aproximadamente: 0.1-2MB

4. `metadata.json` - Metadatos estructurales
   ```json
   {
     "tenant_id": "uuid",
     "generated_at": "2026-12-07T02:00:00Z",
     "generated_by": "automated_worker_or_owner",
     "record_counts": {
       "sales": 12543,
       "inventory_skus": 857,
       "customers": 423,
       "shifts": 89
     },
     "table_structure": {
       "sales": {"columns": ["id", "timestamp", "total_amount", ...], "count": 12543},
       "inventory": {"columns": ["sku", "current_stock", ...], "count": 857}
     },
     "summary": {
       "total_sales_amount": 45892.50,
       "total_records": 14412,
       "date_range": {"start": "2023-01-01", "end": "2026-12-07"}
     }
   }
   ```

ETAPA 3C: Empaquetado en Streaming (Crucial)
---------------------------------------------
**Este es el paso más importante para no llenar memoria:**

1. Crear stream ZIP en memoria o disco temporal pequeño:
   ```go
   // Pseudo-código Go
   func createStreamingZip(w io.Writer) {
       zipWriter := zip.NewWriter(w)
       
       // Agregar database.sql en chunks
       addFileToZipStream(zipWriter, "database.sql", readSqlInChunks())
       
       // Agregar data.xlsx en chunks
       addFileToZipStream(zipWriter, "data.xlsx", readXlsxInChunks())
       
       // Agregar data.csv en chunks
       addFileToZipStream(zipWriter, "data.csv", readCsvInChunks())
       
       // Agregar metadata.json
       addFileToZipStream(zipWriter, "metadata.json", []byte(metadataJson))
       
       zipWriter.Close()
   }
   ```

2. **Nunca cargar todos los archivos en memoria RAM juntos**
3. **Usar buffered I/O y streaming throughout**
4. **Tamaño máximo de ZIP: 500MB** (si los datos son mayores, dividir en múltiples ZIPs o ofrecer solo database.sql)

ETAPA 3D: Subir ZIP a Almacenamiento y Generar URL
-----------------------------------------------------
1. Subir archivo ZIP a S3 (o almacenamiento configurado):
   aws s3 cp /tmp/full_backup.zip s3://backups/tenant-uuid-aqui/dumps/$(date +%Y-%m-%d)_full.zip

2. Generar URL firmada (presigned URL) con TTL limitado:
   - TTL: 24 horas (configurable, por seguridad)
   - Solo download, no upload
   - URL: https://s3.amazonaws.com/bucket/key?signature=...&expires=...

3. Guardar registro en tabla `backups`:
   INSERT INTO backups (
     tenant_id,
     filename,
     file_size,
     storage_path,
     encrypted,  // false para dumps "planos", o true si se cifra el ZIP
     status,
     due_date,
     triggered_by  // 'owner_manual' vs 'daily_automatic'
   ) VALUES (...);

ETAPA 4: Notificar al Dueño con Enlace de Descarga
---------------------------------------------------
4. Respuesta al frontend con:
   {
     "status": "completed",
     "message": "Tu respaldo está listo para descargar",
     "downloadUrl": "https://presigned-s3-url... (válido 24h)",
     "filename": "kaja_backup_2026-12-07_full.zip",
     "expiresAt": "2026-12-08T02:00:00Z",
     "recordSummary": {
       "sales": 12543,
       "inventorySKUs": 857,
       "generatedAt": "2026-12-07T02:15:00Z"
     }
   }

5. Mostrar en la UI:
   - ✅ "Tu respaldo está listo"
   - Enlace de descarga destacado
   - Tiempo de expiración: "Expira en 24 horas"
   - Botón "Descargar de nuevo" si el usuario quiere otro

ETAPA 5: Limpieza
-------------------
6. Limpiar archivo temporal:
   rm -f /tmp/full_backup.zip

7. Loguear operación en audit_log:
   - Acción: "manual_backup_downloaded" o "manual_backup_generated"
   - Entidad: "backup"
   - Registrar quién descargó y cuándo

```

#### 3.2.3 Tablas Incluidas en el Dump Bajo Demanda

**Tablas críticas (siempre incluidas):**
- `sales` - Todas las ventas filtradas por tenant_id
- `inventory` - Stock actual, SKU, costo promedio por branch
- `shifts` - Turnos cerrados y abiertos del tenant
- `users` - Usuarios con solo: nombre, rol, device_id (SIN passwords, SIN hashes de PIN)
- `payments` - Métodos de pago (sin números de tarjeta completos, solo últimos 4 dígitos si aplica)
- `shrinkages` - Mermas y roturas del tenant
- `subscriptions` - Datos de suscripción del tenant (monto, plan, status)

**Tablas opcionales (incluir si hay datos):**
- `audit_log` - Últimos 30 días o versión resumida
- `backups` - Historial de backups previos (metadatos, no datos completos)
- `configurations` - Parámetros de tienda configurados por dueño

**Tablas EXCLUIDAS (nunca incluyen datos sensibles):**
- Cualquier tabla con passwords, hashes de PIN, números de tarjeta completos
- Datos de salarios o información HR de empleados (excepto nombre y rol)
- Datos fiscales completos (RUT/CUIT números completos, solo últimos 4 dígitos)

#### 3.2.4 Tamaño Estimado y Tiempos

| Escenario | Registros Aprox. | Tamaño database.sql | Tamaño ZIP Total | Tiempo Estimado |
|-----------|-----------------|--------------------|------------------|-----------------|
| Pequeño (nuevo negocio) | < 10,000 ventas | 2-5 MB | 8-15 MB | 2-5 minutos |
| Mediano (negocio establecido) | 10,000 - 100,000 ventas | 5-20 MB | 15-40 MB | 5-15 minutos |
| Grande (múltiples sucursales) | > 100,000 ventas | 20-50 MB | 40-100 MB | 15-30 minutos |

**Métricas de progreso mostradas al usuario:**
- "Extrayendo datos... 45% completado"
- "Generando archivo Excel... 78% completado"
- "Empaquetando ZIP... completado"
- "Subiendo a la nube... 30% completado"

---

## 4. Flujo Completo: Desde el Cierre de Turno hasta el Dashboard del Dueño

```
1. CAJERO CIERRE DE TURNO
   └─► Blind close ejecutado en dispositivo KMP
   └─► Reporte generado localmente (sin totals esperados)
   └─► Estado: pending_upload al backend

2. GATEWAY DEVICE (Dueño o admin con internet)
   └─► Recoge todos los pending del local
   └─▸ Sube lote al backend Go via HTTPS
   └─▸ Paquetes con firmas ed25519 y HLC timestamps

3. BACKEND GO - RECONCILIATION
   └─▸ Validar firmas criptográficas
   └─▸ Verificar permisos tenant_id/branch_id
   └─▸ Aplicar HLC ordering para ordenamiento
   └─▸ Resolver conflictos (stock, doble cierre, etc.)
   └─▸ Actualizar SSOT (PostgreSQL): ventas, shifts, inventory
   └─▸ Emite estado oficial a todos los nodos

4. NOTIFICACIÓN PUSH AL DUEÑO
   └─▸ "✅ Turno cerrado - Cajero [Nombre]"
   └─▸ Resumen: Ventas $X.XX, Efectivo $Y.XX, Discrepancy $Z.XX
   └─▸ Enlace: "Ver reporte completo"
   └─▸ Prioridad: Alta (notificación inmediata)

5. DUEÑO DASHBOARD - ACTUALIZACIÓN
   └─▸ Panel 2 (Monitor de Locales): Actualiza estado de esa sucursal
   └─▸ Panel 1 (Ventas & Ganancia): Incluye nuevas ventas en totales
   └─▸ Panel 5 (Sincronización): Estado cambia de "pending" a "nube sync"
   └─▸ Indicadores actualizados en tiempo real

6. DUEÑO PUEDE:
   - Ver reporte detallado del cierre
   - Descargar dump de datos si lo necesita
   - Enviar notificación a cajeros
   - Forzar re-sync si hubo algún problema
   - Ver historial de cierres anteriores
```

---

## 5. Métricas y KPIs de Monitoreo del Sistema

### 5.1 Métricas de Salud del Sistema (Go/Prometheus)

| Métrica | Descripción | Umbral Alerta |
|---------|-------------|---------------|
| `p2p_connections_active` | Conexiones P2P activas en todos los dispositivos | < 80% de dispositivos esperados |
| `p2p_sync_pending` | Cantidad de transacciones pendientes de subir al cloud | > 100 transacciones |
| `sync_log_validated_rate` | % de eventos P2P validados exitosamente en Go | < 95% |
| `backup_success_rate` | % de backups diarios que completan exitosamente | < 98% |
| `backup_age_hours` | Horas desde el último backup exitoso | > 24 horas (crítico) |
| `hlc_clock_drift` | Desviación promedio de HLC entre dispositivos | > 5 minutos |
| `audit_log_growth_rate` | Rate de crecimiento de la tabla audit_log por hora | N/A (monitoreo only) |
| `device_offline_since` | Tiempo que un dispositivo lleva offline | > 2 horas (warning), > 24 hours (crítico) |

### 5.2 Dashboards de Monitoreo Técnico

**Para DevOps/SRE:**
- Grafana con datasource PostgreSQL/Prometheus
- Alertas configuradas para umbrales críticos
- On-call rotation para incidentes de medianoche

**Para Dueño/Administrador (parte del dashboard estratégico):**
- Ya cubierto en los paneles anteriores
- Foco en negocio, no en técnico
- Métricas traducidas a lenguaje de negocio ("ventas totales", "stock bajo", etc.)

---

## 6. Convenios de UI/UX para Dashboards

### 6.1 Principios Diseño
1. **Mobile-first:** Los dashboards deben verse bien en tablets POS (1024x768 minimum)
2. **Data-dense:** Mostrar mucha información en poco espacio para dueños que monitorean muchos locales
3. **Semáforos:** Usar colores consistentes (verde/amarillo/rojo) para estados inmediatos
4. **Accesibilidad:** Contraste mínimo 4.5:1, tamaño de texto mínimo 16px para body, enfoque de teclado
5. **Micro-interacciones:** Hover states, cambios sutiles, feedback visual en acciones

### 6.2 Estructura de Componentes (React/Compose Style)

```
<DashboardPage>
  <Header />
  <GridLayout columns={desktop: 5, tablet: 3, mobile: 1}>
    <Panel1 ... />
    <Panel2 ... />
    <Panel3 ... />
    <Panel4 ... />
    <Panel5 ... />
  </GridLayout>
</DashboardPage>
```

### 6.3 Estados de Carga y Error
```
LoadingState:
  - Skeleton loaders por cada panel
  - Texto "Cargando datos del sistema..." centralizado

ErrorState:
  - Banner rojo con mensaje de error
  - Botón "Reintentar" por panel
  - No afectar otros panels si uno falla

EmptyState:
  - Mensaje amigable cuando no hay datos aún
  - "Aún no hay ventas registradas para este periodo"
  - Botón "Primera venta" para guía onboarding
```