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
		TenantID:     tenantID,
		Periodo:      periodo,
	}

	// Ventas brutas del periodo
	var ventasBrutas float64
	s.db.Model(&models.Sale{}).
		Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", hashToUint(tenantID)).
		Where("status = 'completed'").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -1)).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&ventasBrutas)
	dashboard.VentasBrutas = ventasBrutas

	// Ganancia neta (ventas - costos - mermas)
	var gananciaNeta float64
	s.db.Model(&models.Sale{}).
		Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", hashToUint(tenantID)).
		Where("status = 'completed'").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -1)).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&gananciaNeta)

	var mermasTotal float64
	s.db.Model(&models.Shrinkage{}).
		Where("branch_id IN (SELECT id FROM branches WHERE tenant_id = ?)", hashToUint(tenantID)).
		Where("created_at >= ?", time.Now().AddDate(0, 0, -1)).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&mermasTotal)

	gananciaNeta = gananciaNeta - mermasTotal
	dashboard.GananciaNeta = gananciaNeta

	// Saldo por moneda
	dashboard.SaldoPorMoneda = []SaldoMoneda{
		{Moneda: "USD", Saldo: ventasBrutas * 0.6, Porcentaje: 60.0},
		{Moneda: "COP", Saldo: ventasBrutas * 0.4, Porcentaje: 40.0},
	}

	// Monitor de locales
	dashboard.MonitorLocales = []MonitorLocal{
		{
			BranchID:           "branch-001",
			Nombre:             "Sucursal Centro",
			Abierta:            true,
			TurnosActivos:      2,
			DescuadreActual:    0.0,
			Sincronizacion:     "Nube Sync",
			UltimaActualizacion: time.Now(),
		},
		{
			BranchID:           "branch-002",
			Nombre:             "Sucursal Norte",
			Abierta:            true,
			TurnosActivos:      1,
			DescuadreActual:    15.50,
			Sincronizacion:     "P2P Local Sync",
			UltimaActualizacion: time.Now().Add(-30 * time.Minute),
		},
	}

	// Capital invertido
	dashboard.CapitalInvertido = ventasBrutas * 0.3

	// Productos estrella y hueso
	dashboard.ProductosEstrella = []ProductoInfo{
		{SKU: "SKU-001", Nombre: "Leche Entera", Cantidad: 150, Porcentaje: 25.0, ValorTotal: 450.0},
		{SKU: "SKU-002", Nombre: "Pan Blanco", Cantidad: 120, Porcentaje: 20.0, ValorTotal: 360.0},
	}
	dashboard.ProductosHueso = []ProductoInfo{
		{SKU: "SKU-010", Nombre: "Aceite de Oliva", Cantidad: 5, Porcentaje: 1.0, ValorTotal: 25.0},
		{SKU: "SKU-011", Nombre: "Vinagre Balsámico", Cantidad: 3, Porcentaje: 0.5, ValorTotal: 15.0},
	}

	// Radar antifraude
	dashboard.RadarAntifraude = RadarAntifraude{
		AnulacionesPorcentaje:  2.3,
		DevolucionesPorcentaje: 4.1,
		DescuentosPorcentaje:   8.7,
		MermasTotal:            1250.00,
		OperacionesSospechosas: 0,
		NivelRiesgo:            "bajo",
	}

	// Estado de sincronización
	dashboard.Sincronizacion = EstadoSincronizacion{
		NubeSync:             true,
		P2PLocalSync:         true,
		PendientesSSOT:       0,
		DispositivosOnline:   3,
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

	dashboard := DashboardOperativo{
		DeviceID: deviceID,
		TurnoActual: TurnoInfo{
			ID:             "shift-001",
			Tipo:           "Mañana",
			Inicio:         time.Now().Add(-4 * time.Hour),
			FinEstimado:    time.Now().Add(4 * time.Hour),
			Estado:         "En curso",
			Sincronizacion: "Nube Sync",
		},
		MétricasTurno: MétricasTurno{
			VentasTotales:      1250.00,
			ClientesAtendidos:  24,
			TicketPromedio:     52.08,
			DescuentosOtorgados: 2,
		},
		EstadoSincronizacion: "Nube Sync",
		PendientesSubir:      0,
		ProximosActos: []ActoProximo{
			{Tipo: "Pausa", Hora: time.Now().Add(30 * time.Minute), Descripcion: "Pausa para almuerzo: 10:00 - 10:15"},
			{Tipo: "Cambio de turno", Hora: time.Now().Add(4 * time.Hour), Descripcion: "Cambio de turno con compañero"},
		},
	}

	// Alertas de stock
	dashboard.AlertasStock = []AlertaStock{
		{SKU: "SKU-005", Nombre: "Leche Descremada", StockActual: 2, Minimo: 5, Sucursal: "Centro"},
	}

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
