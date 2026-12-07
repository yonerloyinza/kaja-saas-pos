package reports

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"kaja-backend/internal/models"
)

// Reportes y estadísticas para dashboards

// DashboardService maneja los reportes y métricas
type DashboardService struct {
	db *gorm.DB
}

// NewDashboardService crea una nueva instancia del servicio de reportes
func NewDashboardService(db *gorm.DB) *DashboardService {
	return &DashboardService{db: db}
}

// DashboardEstrategico representa los datos del dashboard estratégico
type DashboardEstrategico struct {
	TenantID           string    `json:"tenant_id"`
	Periodo            string    `json:"periodo"`
	VentasBrutas       float64   `json:"ventas_brutas"`
	GananciaNeta       float64   `json:"ganancia_neta"`
	SaldoPorMoneda     []SaldoMoneda `json:"saldo_por_moneda"`
	MonitorLocales     []MonitorLocal `json:"monitor_locales"`
	CapitalInvertido   float64   `json:"capital_invertido"`
	ProductosEstrella  []ProductoInfo `json:"productos_estrella"`
	ProductosHueso     []ProductoInfo `json:"productos_hueso"`
	RadarAntifraude    RadarAntifraude `json:"radar_antifraude"`
	Sincronizacion     EstadoSincronizacion `json:"sincronizacion"`
}

// SaldoMoneda representa el saldo en una moneda específica
type SaldoMoneda struct {
	Moneda  string  `json:"moneda"`
	Saldo   float64 `json:"saldo"`
	Porcentaje float64 `json:"porcentaje"`
}

// MonitorLocal representa el estado de una sucursal
type MonitorLocal struct {
	BranchID           string    `json:"branch_id"`
	Nombre             string    `json:"nombre"`
	Abierta            bool      `json:"abierta"`
	TurnosActivos      int       `json:"turnos_activos"`
	DescuadreActual    float64   `json:"descuadre_actual"`
	Sincronizacion     string    `json:"sincronizacion"` // Nube Sync / P2P Local Sync / Pendientes
	UltimaActualizacion time.Time `json:"ultima_actualizacion"`
}

// ProductoInfo representa información de un producto
type ProductoInfo struct {
	SKU         string  `json:"sku"`
	Nombre      string  `json:"nombre"`
	Cantidad    int     `json:"cantidad"`
	Porcentaje  float64 `json:"porcentaje"`
	ValorTotal  float64 `json:"valor_total"`
}

// RadarAntifraude representa los indicadores de fraude
type RadarAntifraude struct {
	AnulacionesPorcentaje  float64 `json:"anulaciones_porcentaje"`
	DevolucionesPorcentaje float64 `json:"devoluciones_porcentaje"`
	DescuentosPorcentaje   float64 `json:"descuentos_porcentaje"`
	MermasTotal            float64 `json:"mermas_total"`
	OperacionesSospechosas int     `json:"operaciones_sospechosas"`
	NivelRiesgo            string  `json:"nivel_riesgo"` // bajo / medio / alto
}

// EstadoSincronizacion representa el estado de sincronización del sistema
type EstadoSincronizacion struct {
	NubeSync         bool   `json:"nube_sync"`
	P2PLocalSync     bool   `json:"p2p_local_sync"`
	PendientesSSOT   int    `json:"pendientes_ssot"`
	DispositivosOnline int  `json:"dispositivos_online"`
	UltimaSincronizacion time.Time `json:"ultima_sincronizacion"`
}

// DashboardOperativo representa los datos del dashboard operativo
type DashboardOperativo struct {
	DeviceID           string    `json:"device_id"`
	TurnoActual        TurnoInfo `json:"turno_actual"`
	MétricasTurno      MétricasTurno `json:"metricas_turno"`
	AlertasStock       []AlertaStock `json:"alertas_stock"`
	EstadoSincronizacion string    `json:"estado_sincronizacion"`
	PendientesSubir    int       `json:"pendientes_subir"`
	ProximosActos      []ActoProximo `json:"proximos_actos"`
}

// TurnoInfo representa información del turno actual
type TurnoInfo struct {
	ID             string    `json:"id"`
	Tipo           string    `json:"tipo"` // Mañana / Tarde / Completo
	Inicio         time.Time `json:"inicio"`
	FinEstimado    time.Time `json:"fin_estimado"`
	Estado         string    `json:"estado"` // En curso / Pausa / Cerrado
	Sincronizacion   string    `json:"sincronizacion"`
}

// MétricasTurno representa métricas del turno actual
type MétricasTurno struct {
	VentasTotales      float64 `json:"ventas_totales"`
	ClientesAtendidos  int     `json:"clientes_atendidos"`
	TicketPromedio     float64 `json:"ticket_promedio"`
	DescuentosOtorgados int     `json:"descuentos_otorgados"`
}

// AlertaStock representa una alerta de stock bajo
type AlertaStock struct {
	SKU         string `json:"sku"`
	Nombre      string `json:"nombre"`
	StockActual int    `json:"stock_actual"`
	Minimo      int    `json:"minimo"`
	Sucursal    string `json:"sucursal"`
}

// ActoProximo representa una acción próxima
type ActoProximo struct {
	Tipo       string    `json:"tipo"` // Pausa / Cambio de turno / Reunión
	Hora       time.Time `json:"hora"`
	Descripcion string   `json:"descripcion"`
}

// GetDashboardEstrategico retorna los datos del dashboard estratégico
func (s *DashboardService) GetDashboardEstrategico(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	if tenantID == "" {
		c.JSON(400, gin.H{"error": "tenant_id is required"})
		return
	}

	periodo := c.DefaultQuery("periodo", "dia") // dia / semana / mes

	dashboard := DashboardEstrategico{
		TenantID: tenantID,
		Periodo:  periodo,
	}

	tenantUint := hashToUint(tenantID)

	// Ventas brutas del periodo
	var ventasBrutas float64
	s.db.Model(&models.Sale{}).
		Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).
		Where("status = 'completed'").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -1)).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&ventasBrutas)
	dashboard.VentasBrutas = ventasBrutas

	// Ganancia neta (ventas - mermas)
	var gananciaNeta float64
	s.db.Model(&models.Sale{}).
		Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).
		Where("status = 'completed'").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -1)).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&gananciaNeta)

	var mermasTotal float64
	s.db.Model(&models.Shrinkage{}).
		Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).
		Where("created_at >= ?", time.Now().AddDate(0, 0, -1)).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&mermasTotal)

	gananciaNeta = gananciaNeta - mermasTotal
	dashboard.GananciaNeta = gananciaNeta

	// Saldo por moneda (agrupado por currency)
	type MonedaSaldo struct {
		Moneda  string
		Saldo   float64
	}
	var saldos []MonedaSaldo
	s.db.Model(&models.Sale{}).
		Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).
		Where("status = 'completed'").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -1)).
		Select("currency as moneda, COALESCE(SUM(total_amount), 0) as saldo").
		Group("currency").
		Scan(&saldos)
	totalVentas := ventasBrutas
	for _, sm := range saldos {
		pct := 0.0
		if totalVentas > 0 {
			pct = sm.Saldo / totalVentas * 100
		}
		dashboard.SaldoPorMoneda = append(dashboard.SaldoPorMoneda, SaldoMoneda{
			Moneda:    sm.Moneda,
			Saldo:     sm.Saldo,
			Porcentaje: pct,
		})
	}

	// Monitor de locales (branches del tenant con turno abierto)
	var branches []models.Branch
	s.db.Where("tenant_id = ?", tenantUint).Find(&branches)
	for _, b := range branches {
		var turnosActivos int64
		s.db.Model(&models.Shift{}).Where("branch_id = ? AND status = 'open'", b.ID).Count(&turnosActivos)
		var abierta bool
		if turnosActivos > 0 {
			abierta = true
		}
		dashboard.MonitorLocales = append(dashboard.MonitorLocales, MonitorLocal{
			BranchID:           fmt.Sprintf("%d", b.ID),
			Nombre:             b.Name,
			Abierta:            abierta,
			TurnosActivos:      int(turnosActivos),
			DescuadreActual:    0.0,
			Sincronizacion:     "Nube Sync",
			UltimaActualizacion: time.Now(),
		})
	}

	// Capital invertido (inventario: stock * costo promedio)
	var capitalInvertido float64
	var inventarios []models.Inventory
	s.db.Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).Find(&inventarios)
	for _, inv := range inventarios {
		capitalInvertido += float64(inv.CurrentStock) * inv.AverageCost
	}
	dashboard.CapitalInvertido = capitalInvertido

	// Productos estrella y hueso (por cantidad en inventario)
	type SKUInfo struct {
		SKU       string
		Nombre    string
		Cantidad  int
		ValorTotal float64
	}
	var topSKUs []SKUInfo
	s.db.Model(&models.Inventory{}).
		Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).
		Select("sku, current_stock as cantidad, average_cost").
		Order("current_stock DESC").
		Limit(5).
		Scan(&topSKUs)
	for _, sku := range topSKUs {
		dashboard.ProductosEstrella = append(dashboard.ProductosEstrella, ProductoInfo{
			SKU:        sku.SKU,
			Nombre:     sku.Nombre,
			Cantidad:   sku.Cantidad,
			Porcentaje: 0.0,
			ValorTotal: float64(sku.Cantidad) * sku.ValorTotal,
		})
	}

	var lowSKUs []SKUInfo
	s.db.Model(&models.Inventory{}).
		Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).
		Where("current_stock <= min_stock_alert").
		Order("current_stock ASC").
		Limit(5).
		Scan(&lowSKUs)
	for _, sku := range lowSKUs {
		dashboard.ProductosHueso = append(dashboard.ProductosHueso, ProductoInfo{
			SKU:        sku.SKU,
			Nombre:     sku.Nombre,
			Cantidad:   sku.Cantidad,
			Porcentaje: 0.0,
			ValorTotal: float64(sku.Cantidad) * sku.ValorTotal,
		})
	}

	// Radar antifraude (anulaciones, devoluciones, descuentos, mermas)
	var anulaciones int64
	s.db.Model(&models.Sale{}).Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).Where("status = 'cancelled'").Count(&anulaciones)
	var totalVentasCount int64
	s.db.Model(&models.Sale{}).Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).Count(&totalVentasCount)
	anulPct := 0.0
	if totalVentasCount > 0 {
		anulPct = float64(anulaciones) / float64(totalVentasCount) * 100
	}
	var devoluciones float64
	s.db.Model(&models.Sale{}).Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).Where("status = 'refunded'").Select("COALESCE(SUM(total_amount), 0)").Scan(&devoluciones)
	var mermas float64
	s.db.Model(&models.Shrinkage{}).Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", tenantUint).Select("COALESCE(SUM(amount), 0)").Scan(&mermas)
	nivelRiesgo := "bajo"
	if anulPct > 5 {
		nivelRiesgo = "alto"
	} else if anulPct > 3 {
		nivelRiesgo = "medio"
	}
	dashboard.RadarAntifraude = RadarAntifraude{
		AnulacionesPorcentaje:  anulPct,
		DevolucionesPorcentaje: 0.0,
		DescuentosPorcentaje:   0.0,
		MermasTotal:            mermas,
		OperacionesSospechosas: 0,
		NivelRiesgo:            nivelRiesgo,
	}

	// Estado de sincronización
	var pendientes int64
	s.db.Model(&models.SyncLog{}).Where("tenant_id = ? AND status = 'pending'", tenantUint).Count(&pendientes)
	var dispositivos int64
	s.db.Model(&models.Device{}).Where("tenant_id = ? AND status = 'active'", tenantUint).Count(&dispositivos)
	dashboard.Sincronizacion = EstadoSincronizacion{
		NubeSync:             true,
		P2PLocalSync:         true,
		PendientesSSOT:       int(pendientes),
		DispositivosOnline:   int(dispositivos),
		UltimaSincronizacion: time.Now(),
	}

	c.JSON(200, gin.H{
		"status": "ok",
		"data":   dashboard,
	})
}

// GetDashboardOperativo retorna los datos del dashboard operativo
func (s *DashboardService) GetDashboardOperativo(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	var device models.Device
	if err := s.db.Where("device_id = ?", deviceID).First(&device).Error; err != nil {
		c.JSON(404, gin.H{"error": "device not found"})
		return
	}

	dashboard := DashboardOperativo{
		DeviceID: deviceID,
	}

	// Turno actual abierto del branch del dispositivo
	var shift models.Shift
	shiftErr := s.db.Where("branch_id = ? AND status = 'open'", device.BranchID).First(&shift).Error

	if shiftErr == nil {
		dashboard.TurnoActual = TurnoInfo{
			ID:             fmt.Sprintf("%d", shift.ID),
			Tipo:           "Mañana",
			Inicio:         shift.StartTime,
			FinEstimado:    shift.EndTime,
			Estado:         shift.Status,
			Sincronizacion: "Nube Sync",
		}
		// Métricas del turno (ventas del shift)
		var ventasTotales float64
		var clientes int64
		s.db.Model(&models.Sale{}).Where("shift_id = ? AND status = 'completed'", shift.ID).Select("COALESCE(SUM(total_amount), 0)").Scan(&ventasTotales)
		s.db.Model(&models.Sale{}).Where("shift_id = ? AND status = 'completed'", shift.ID).Count(&clientes)
		dashboard.MétricasTurno = MétricasTurno{
			VentasTotales:      ventasTotales,
			ClientesAtendidos:  int(clientes),
			TicketPromedio:     0.0,
			DescuentosOtorgados: 0,
		}
		if clientes > 0 {
			dashboard.MétricasTurno.TicketPromedio = ventasTotales / float64(clientes)
		}
	} else {
		dashboard.TurnoActual = TurnoInfo{
			ID:             "",
			Tipo:           "",
			Estado:         "cerrado",
			Sincronizacion: "Nube Sync",
		}
	}

	// Estado de sincronización y pendientes
	var pendientes int64
	s.db.Model(&models.SyncLog{}).Where("tenant_id = ? AND status = 'pending'", device.TenantID).Count(&pendientes)
	dashboard.EstadoSincronizacion = "Nube Sync"
	dashboard.PendientesSubir = int(pendientes)

	// Alertas de stock bajo del branch
	var inventarios []models.Inventory
	s.db.Where("branch_id = ? AND current_stock <= min_stock_alert", device.BranchID).Find(&inventarios)
	for _, inv := range inventarios {
		dashboard.AlertasStock = append(dashboard.AlertasStock, AlertaStock{
			SKU:         inv.SKU,
			Nombre:      inv.SKU,
			StockActual: inv.CurrentStock,
			Minimo:      inv.MinStockAlert,
			Sucursal:    "",
		})
	}

	// Próximos actos (vacío por ahora, se llena con turnos programados)
	dashboard.ProximosActos = []ActoProximo{}

	c.JSON(200, gin.H{
		"status": "ok",
		"data":   dashboard,
	})
}

// GetReporteVentas retorna un reporte de ventas filtrado
func (s *DashboardService) GetReporteVentas(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	fechaInicio := c.Query("fecha_inicio")
	fechaFin := c.Query("fecha_fin")
	branchID := c.Query("branch_id")

	if tenantID == "" {
		c.JSON(400, gin.H{"error": "tenant_id is required"})
		return
	}

	query := s.db.Model(&models.Sale{}).
		Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", hashToUint(tenantID))

	if fechaInicio != "" {
		query = query.Where("created_at >= ?", fechaInicio)
	}
	if fechaFin != "" {
		query = query.Where("created_at <= ?", fechaFin)
	}
	if branchID != "" {
		query = query.Where("branch_id = ?", hashToUint(branchID))
	}

	var ventas []models.Sale
	if err := query.Order("created_at DESC").Find(&ventas).Error; err != nil {
		c.JSON(500, gin.H{"error": "failed to get sales report", "details": err.Error()})
		return
	}

	var total float64
	for _, v := range ventas {
		total += v.TotalAmount
	}

	c.JSON(200, gin.H{
		"status":      "ok",
		"tenant_id":   tenantID,
		"periodo":     fmt.Sprintf("%s a %s", fechaInicio, fechaFin),
		"total_ventas": total,
		"cantidad":    len(ventas),
		"ventas":      ventas,
	})
}

// GetReporteInventario retorna un reporte de inventario
func (s *DashboardService) GetReporteInventario(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	if tenantID == "" {
		c.JSON(400, gin.H{"error": "tenant_id is required"})
		return
	}

	var inventario []models.Inventory
	if err := s.db.Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", hashToUint(tenantID)).
		Find(&inventario).Error; err != nil {
		c.JSON(500, gin.H{"error": "failed to get inventory report", "details": err.Error()})
		return
	}

	var capitalInvertido float64
	var stockBajo int
	for _, inv := range inventario {
		capitalInvertido += float64(inv.CurrentStock) * inv.AverageCost
		if inv.CurrentStock <= inv.MinStockAlert {
			stockBajo++
		}
	}

	c.JSON(200, gin.H{
		"status":          "ok",
		"tenant_id":       tenantID,
		"total_skus":      len(inventario),
		"capital_invertido": capitalInvertido,
		"stock_bajo":      stockBajo,
		"inventario":      inventario,
	})
}

// GetReporteMermas retorna un reporte de mermas
func (s *DashboardService) GetReporteMermas(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	if tenantID == "" {
		c.JSON(400, gin.H{"error": "tenant_id is required"})
		return
	}

	var mermas []models.Shrinkage
	if err := s.db.Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", hashToUint(tenantID)).
		Order("created_at DESC").
		Find(&mermas).Error; err != nil {
		c.JSON(500, gin.H{"error": "failed to get shrinkage report", "details": err.Error()})
		return
	}

	var total float64
	for _, m := range mermas {
		total += m.Amount
	}

	c.JSON(200, gin.H{
		"status":   "ok",
		"tenant_id": tenantID,
		"total_mermas": total,
		"cantidad":   len(mermas),
		"mermas":     mermas,
	})
}

// GetReporteCierresTurno retorna un reporte de cierres de turno
func (s *DashboardService) GetReporteCierresTurno(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	if tenantID == "" {
		c.JSON(400, gin.H{"error": "tenant_id is required"})
		return
	}

	var cierres []models.Shift
	if err := s.db.Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", hashToUint(tenantID)).
		Where("status = 'closed'").
		Order("closed_at DESC").
		Find(&cierres).Error; err != nil {
		c.JSON(500, gin.H{"error": "failed to get shifts report", "details": err.Error()})
		return
	}

	var totalDiscrepancia float64
	var cierresConDiscrepancia int
	for _, c := range cierres {
		if c.DiscrepancyAmount != nil {
			totalDiscrepancia += *c.DiscrepancyAmount
			if *c.DiscrepancyAmount != 0 {
				cierresConDiscrepancia++
			}
		}
	}

	c.JSON(200, gin.H{
		"status":               "ok",
		"tenant_id":            tenantID,
		"total_cierres":        len(cierres),
		"total_discrepancia":   totalDiscrepancia,
		"cierres_con_discrepancia": cierresConDiscrepancia,
		"cierres":              cierres,
	})
}

func hashToUint(s string) uint {
	var hash uint32
	for i := 0; i < len(s); i++ {
		hash = hash*31 + uint32(s[i])
	}
	if hash == 0 {
		hash = 1
	}
	return uint(hash)
}

// RegisterRoutes registra las rutas de reportes
func RegisterRoutes(r *gin.RouterGroup, service *DashboardService) {
	h := NewHandlers(service)

	reportes := r.Group("/reportes")
	{
		reportes.GET("/dashboard-estrategico", h.GetDashboardEstrategico)
		reportes.GET("/dashboard-operativo", h.GetDashboardOperativo)
		reportes.GET("/ventas", h.GetReporteVentas)
		reportes.GET("/inventario", h.GetReporteInventario)
		reportes.GET("/mermas", h.GetReporteMermas)
		reportes.GET("/cierres-turno", h.GetReporteCierresTurno)
	}
}

// Handlers para endpoints de reportes
type Handlers struct {
	service *DashboardService
}

func NewHandlers(s *DashboardService) *Handlers {
	return &Handlers{service: s}
}

func (h *Handlers) GetDashboardEstrategico(c *gin.Context) {
	h.service.GetDashboardEstrategico(c)
}

func (h *Handlers) GetDashboardOperativo(c *gin.Context) {
	h.service.GetDashboardOperativo(c)
}

func (h *Handlers) GetReporteVentas(c *gin.Context) {
	h.service.GetReporteVentas(c)
}

func (h *Handlers) GetReporteInventario(c *gin.Context) {
	h.service.GetReporteInventario(c)
}

func (h *Handlers) GetReporteMermas(c *gin.Context) {
	h.service.GetReporteMermas(c)
}

func (h *Handlers) GetReporteCierresTurno(c *gin.Context) {
	h.service.GetReporteCierresTurno(c)
}

// Ensure imports are used
var _ = json.Marshal
var _ = fmt.Sprintf
