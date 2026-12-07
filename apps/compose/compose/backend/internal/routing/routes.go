package routing

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"kaja-backend/internal/audit"
	"kaja-backend/internal/config"
	"kaja-backend/internal/handlers"
	"kaja-backend/internal/reports"
	"kaja-backend/internal/sync"
	"gorm.io/gorm"
)

// Claims para JWT
type Claims struct {
	UserID   uint   `json:"user_id"`
	TenantID uint   `json:"tenant_id"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// Setup configura todas las rutas y middleware de la aplicación
func Setup(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.New()

	// Middleware de recuperación
	r.Use(gin.Recovery())

	// Middleware de logging
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		log.Printf("[%s] %s %s %v | IP: %s | User-Agent: %s",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			latency,
			c.ClientIP(),
			c.Request.UserAgent(),
		)
	})

	// Middleware de contexto (tenant/branch)
	r.Use(func(c *gin.Context) {
		// Aquí se podría inyectar el tenant_id y branch_id del header o JWT
		c.Set("tenant_id", c.GetHeader("X-Tenant-ID"))
		c.Set("branch_id", c.GetHeader("X-Branch-ID"))
		c.Next()
	})

	// Middleware de auditoría automática (append-only, inmutable)
	auditService := audit.NewAuditService(db)
	r.Use(auditService.Middleware())

	// Rutas de salud
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":      "ok",
			"service":     "kaja-backend",
			"timestamp":   time.Now().UTC().Format(time.RFC3339),
		})
	})

	// Rutas de autenticación y activación
	auth := r.Group("/auth")
	{
		auth.POST("/login", handlers.Login(db))
		auth.POST("/validate-token", handlers.ValidateToken(db))
		auth.POST("/refresh-token", handlers.RefreshToken(db))

		// Endpoint para generar token de vinculación (Dueño)
		auth.POST("/generate-token", handlers.GenerateActivationToken(db))
		// Endpoint para validar token de vinculación
		auth.GET("/validate-activation-token", handlers.ValidateActivationToken(db))
	}

	// API REST principal (requiere auth)
	api := r.Group("/api/v1", authRequired())
	{
		// Tenants
		api.GET("/tenants", handlers.ListTenants(db))
		api.POST("/tenants", handlers.CreateTenant(db))
		api.GET("/tenants/:id", handlers.GetTenant(db))
		api.PUT("/tenants/:id", handlers.UpdateTenant(db))

		// Branches/Sucursales
		api.GET("/branches", handlers.ListBranches(db))
		api.POST("/branches", handlers.CreateBranch(db))
		api.GET("/branches/:id", handlers.GetBranch(db))

		// Devices
		api.GET("/devices", handlers.ListDevices(db))
		api.POST("/devices", handlers.RegisterDevice(db))
		api.DELETE("/devices/:id", handlers.RevokeDevice(db))

		// Ventas
		api.POST("/sales", handlers.CreateSale(db))
		api.GET("/sales", handlers.ListSales(db))
		api.GET("/sales/:id", handlers.GetSale(db))
		api.PUT("/sales/:id", handlers.UpdateSale(db))
		api.DELETE("/sales/:id", handlers.CancelSale(db))

		// Turnos
		api.POST("/shifts", handlers.CreateShift(db))
		api.GET("/shifts", handlers.ListShifts(db))
		api.POST("/shifts/:id/close", handlers.CloseShiftBlind(db))

		// Inventario
		api.GET("/inventory", handlers.ListInventory(db))
		api.PUT("/inventory", handlers.UpdateInventory(db))
		api.POST("/inventory/adjustment", handlers.AdjustInventory(db))

		// Recetas (restaurante)
		api.GET("/recipes", handlers.ListRecipeItems(db))
		api.POST("/recipes", handlers.CreateRecipeItem(db))

		// Mesas (restaurante)
		api.GET("/tables", handlers.ListTables(db))
		api.POST("/tables", handlers.CreateTable(db))
		api.PUT("/tables/:id", handlers.UpdateTable(db))

		// Órdenes/Comandas (restaurante)
		api.GET("/orders", handlers.ListOrders(db))
		api.POST("/orders", handlers.CreateOrder(db))
		api.GET("/orders/:id", handlers.GetOrder(db))
		api.PUT("/orders/:id", handlers.UpdateOrder(db))
		api.POST("/orders/:id/items", handlers.AddOrderItem(db))
		api.PUT("/orders/items/:itemId/status", handlers.UpdateOrderItemStatus(db))
		api.POST("/orders/:id/close", handlers.CloseOrderToSale(db))

		// Roles y permisos (RBAC)
		api.GET("/roles", handlers.ListRoles(db))
		api.POST("/roles", handlers.CreateRole(db))
		api.GET("/permissions", handlers.ListPermissions(db))
		api.POST("/permissions", handlers.GrantPermission(db))

		// Login rápido por PIN
		auth.POST("/login-pin", handlers.LoginByPin(db))

		// Mermas
		api.POST("/shrinkages", handlers.CreateShrinkage(db))
		api.GET("/shrinkages", handlers.ListShrinkages(db))

		// Pagos
		api.POST("/payments", handlers.CreatePayment(db))
		api.GET("/payments", handlers.ListPayments(db))

		// Suscripciones
		api.GET("/subscriptions", handlers.GetSubscription(db))
		api.POST("/subscriptions", handlers.UpdateSubscription(db))

		// Backups
		api.POST("/backups/trigger", handlers.TriggerBackup(db))
		api.GET("/backups", handlers.ListBackups(db))

		// Sincronización P2P (Offline-First)
		sync.RegisterRoutes(api, sync.NewSyncService(db, 1))

		// Auditoría y seguridad (Fase 4)
		audit.RegisterRoutes(api, audit.NewAuditService(db))

		// Reportes y Dashboards (Fase 5)
		reports.RegisterRoutes(api, reports.NewDashboardService(db))
	}

	// Rutas públicas (sin auth requerida pero con headers opcionales)
	public := r.Group("/public")
	{
		public.GET("/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "healthy"})
		})
	}

	return r
}

// authRequired es un middleware que requiere autenticación JWT
func authRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token de autorización requerido"})
			c.Abort()
			return
		}

		// Extraer token del header "Bearer <token>"
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Formato de token inválido, use Bearer <token>"})
			c.Abort()
			return
		}

		// Validar token
		claims, err := validateJWT(tokenString, os.Getenv("JWT_SECRET"))
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token inválido o expirado"})
			c.Abort()
			return
		}

		// Inyectar información del usuario en el contexto
		c.Set("user_id", claims.UserID)
		c.Set("tenant_id", claims.TenantID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// validateJWT valida un token JWT
func validateJWT(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}
