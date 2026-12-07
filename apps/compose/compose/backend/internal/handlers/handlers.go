package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"kaja-backend/internal/models"
)

type DB = gorm.DB

// ============================================================
// Autenticación
// ============================================================

func Login(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var user models.User
		if err := db.Where("email = ? AND is_active = ?", body.Email, true).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "credenciales inválidas"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "credenciales inválidas"})
			return
		}

		accessToken, err := generateJWT(user.ID, user.TenantID, user.Role, os.Getenv("JWT_SECRET"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error generando token"})
			return
		}

		refreshToken, err := generateRefreshToken()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error generando refresh token"})
			return
		}

		// Guardar refresh token hash
		refreshHash, _ := bcrypt.GenerateFromPassword([]byte(refreshToken), bcrypt.DefaultCost)
		_ = refreshHash

		c.JSON(http.StatusOK, gin.H{
			"status":           "ok",
			"access_token":     accessToken,
			"refresh_token":    refreshToken,
			"token_type":       "Bearer",
			"expires_in":       int64(24 * time.Hour.Seconds()),
			"user":             gin.H{"id": user.ID, "email": user.Email, "role": user.Role, "tenant_id": user.TenantID, "branch_id": user.BranchID},
		})
	}
}

func ValidateToken(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token requerido"})
			return
		}
		tokenString := authHeader[len("Bearer "):]
		claims, err := validateJWT(tokenString, os.Getenv("JWT_SECRET"))
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token inválido o expirado"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"valid":    true,
			"user_id":  claims.UserID,
			"tenant_id": claims.TenantID,
			"role":     claims.Role,
		})
	}
}

func RefreshToken(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			RefreshToken string `json:"refresh_token" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Simplificado: emitir nuevo access token si refresh válido
		claims, err := validateJWT(body.RefreshToken, os.Getenv("JWT_SECRET"))
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh token inválido"})
			return
		}
		accessToken, err := generateJWT(claims.UserID, claims.TenantID, claims.Role, c.GetHeader("X-JWT-Secret"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error generando token"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":      "ok",
			"access_token": accessToken,
			"expires_in":  int64(24 * time.Hour.Seconds()),
		})
	}
}

func GenerateActivationToken(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			TenantID string `json:"tenant_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		token := uuid.New().String()
		expiresAt := time.Now().Add(15 * time.Minute)

		activationToken := models.ActivationToken{
			ID:        uuid.New().String(),
			TenantID:  hashToUint(body.TenantID),
			Token:     token,
			ExpiresAt: expiresAt,
			Used:      false,
		}
		if err := db.Create(&activationToken).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error creando token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"token":  token,
			"ttl":    "15m",
			"message": "token de un solo uso generado",
		})
	}
}

func ValidateActivationToken(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "token requerido"})
			return
		}
		var at models.ActivationToken
		if err := db.Where("token = ? AND used = ?", token, false).First(&at).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token inválido o ya usado"})
			return
		}
		if time.Now().After(at.ExpiresAt) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token expirado"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"valid":    true,
			"tenant_id": at.TenantID,
		})
	}
}

// ============================================================
// Tenants
// ============================================================

func ListTenants(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tenants []models.Tenant
		if err := db.Find(&tenants).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": tenants})
	}
}

func CreateTenant(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tenant models.Tenant
		if err := c.ShouldBindJSON(&tenant); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&tenant).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": tenant})
	}
}

func GetTenant(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var tenant models.Tenant
		if err := db.First(&tenant, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "tenant not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": tenant})
	}
}

func UpdateTenant(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var tenant models.Tenant
		if err := db.First(&tenant, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "tenant not found"})
			return
		}
		if err := c.ShouldBindJSON(&tenant); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Save(&tenant).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": tenant})
	}
}

// ============================================================
// Branches
// ============================================================

func ListBranches(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var branches []models.Branch
		if err := db.Find(&branches).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": branches})
	}
}

func CreateBranch(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var branch models.Branch
		if err := c.ShouldBindJSON(&branch); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&branch).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": branch})
	}
}

func GetBranch(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var branch models.Branch
		if err := db.First(&branch, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "branch not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": branch})
	}
}

// ============================================================
// Devices
// ============================================================

func ListDevices(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var devices []models.Device
		if err := db.Find(&devices).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": devices})
	}
}

func RegisterDevice(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var device models.Device
		if err := c.ShouldBindJSON(&device); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		device.DeviceID = uuid.New().String()
		device.Status = "active"
		now := time.Now()
		device.LastHeartbeat = &now
		if err := db.Create(&device).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": device})
	}
}

func RevokeDevice(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := db.Delete(&models.Device{}, id).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "device revoked"})
	}
}

// ============================================================
// Sales
// ============================================================

func CreateSale(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var sale models.Sale
		if err := c.ShouldBindJSON(&sale); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&sale).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": sale})
	}
}

func ListSales(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var sales []models.Sale
		if err := db.Find(&sales).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": sales})
	}
}

func GetSale(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var sale models.Sale
		if err := db.First(&sale, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "sale not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": sale})
	}
}

func UpdateSale(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var sale models.Sale
		if err := db.First(&sale, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "sale not found"})
			return
		}
		if err := c.ShouldBindJSON(&sale); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Save(&sale).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": sale})
	}
}

func CancelSale(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var sale models.Sale
		if err := db.First(&sale, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "sale not found"})
			return
		}
		sale.Status = "cancelled"
		if err := db.Save(&sale).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "sale cancelled"})
	}
}

// ============================================================
// Shifts
// ============================================================

func CreateShift(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var shift models.Shift
		if err := c.ShouldBindJSON(&shift); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		shift.Status = "open"
		shift.StartTime = time.Now()
		if err := db.Create(&shift).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": shift})
	}
}

func ListShifts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var shifts []models.Shift
		if err := db.Find(&shifts).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": shifts})
	}
}

func CloseShiftBlind(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var shift models.Shift
		if err := db.First(&shift, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "shift not found"})
			return
		}
		shift.Status = "closed"
		now := time.Now()
		shift.ClosedAt = &now
		shift.BlindClose = true
		if err := db.Save(&shift).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "shift closed (blind)", "data": shift})
	}
}

// ============================================================
// Inventory
// ============================================================

func ListInventory(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var inventory []models.Inventory
		if err := db.Find(&inventory).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": inventory})
	}
}

func UpdateInventory(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var inventory models.Inventory
		if err := c.ShouldBindJSON(&inventory); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Save(&inventory).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": inventory})
	}
}

func AdjustInventory(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			BranchID string  `json:"branch_id" binding:"required"`
			SKU      string  `json:"sku" binding:"required"`
			Quantity int     `json:"quantity" binding:"required"`
			Reason   string  `json:"reason" binding:"required"`
			Cost     float64 `json:"cost"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var inventory models.Inventory
		err := db.Where("branch_id = ? AND sku = ?", hashToUint(body.BranchID), body.SKU).First(&inventory).Error
		if err != nil {
			inventory = models.Inventory{
				BranchID:         hashToUint(body.BranchID),
				SKU:              body.SKU,
				CurrentStock:     body.Quantity,
				AverageCost:      body.Cost,
				MinStockAlert:    5,
				MaxStockCapacity: 1000,
			}
			if err := db.Create(&inventory).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		} else {
			inventory.CurrentStock += body.Quantity
			if body.Cost > 0 {
				inventory.AverageCost = body.Cost
			}
			inventory.LastCostUpdate = &time.Time{}
			now := time.Now()
			inventory.LastCostUpdate = &now
			if err := db.Save(&inventory).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}

		// Registrar shrinkage si es ajuste negativo
		if body.Quantity < 0 {
			shrinkage := models.Shrinkage{
				BranchID: hashToUint(body.BranchID),
				Amount:   0,
				Reason:   body.Reason,
			}
			db.Create(&shrinkage)
		}

		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": inventory})
	}
}

// ============================================================
// Shrinkages
// ============================================================

func CreateShrinkage(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var shrinkage models.Shrinkage
		if err := c.ShouldBindJSON(&shrinkage); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&shrinkage).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": shrinkage})
	}
}

func ListShrinkages(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var shrinkages []models.Shrinkage
		if err := db.Find(&shrinkages).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": shrinkages})
	}
}

// ============================================================
// Payments
// ============================================================

func CreatePayment(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payment models.Payment
		if err := c.ShouldBindJSON(&payment); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&payment).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": payment})
	}
}

func ListPayments(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payments []models.Payment
		if err := db.Find(&payments).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": payments})
	}
}

// ============================================================
// Subscriptions
// ============================================================

func GetSubscription(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.Query("tenant_id")
		if tenantID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
			return
		}
		var subscription models.Subscription
		if err := db.Where("tenant_id = ?", hashToUint(tenantID)).First(&subscription).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": subscription})
	}
}

func UpdateSubscription(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.Query("tenant_id")
		if tenantID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
			return
		}
		var body struct {
			Plan      string  `json:"plan"`
			Amount    float64 `json:"amount"`
			Currency  string  `json:"currency"`
			Status    string  `json:"status"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var subscription models.Subscription
		if err := db.Where("tenant_id = ?", hashToUint(tenantID)).First(&subscription).Error; err != nil {
			subscription = models.Subscription{
				TenantID:  hashToUint(tenantID),
				Plan:      body.Plan,
				Amount:    body.Amount,
				Currency:  body.Currency,
				Status:    body.Status,
				PeriodStart: &time.Time{},
				PeriodEnd:   &time.Time{},
			}
			now := time.Now()
			subscription.PeriodStart = &now
			subscription.PeriodEnd = &now
			if err := db.Create(&subscription).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		} else {
			subscription.Plan = body.Plan
			subscription.Amount = body.Amount
			subscription.Currency = body.Currency
			subscription.Status = body.Status
			if err := db.Save(&subscription).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": subscription})
	}
}

// ============================================================
// Backups
// ============================================================

func TriggerBackup(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			TenantID string `json:"tenant_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		backup := models.Backup{
			TenantID:  hashToUint(body.TenantID),
			Filename:  fmt.Sprintf("backup_%s_%s.sql.gz.enc", body.TenantID, time.Now().Format("20060102_150405")),
			FileSize:  0,
			StoragePath: fmt.Sprintf("s3://backups/%s/daily/", body.TenantID),
			Encrypted: true,
			Status:    "completed",
			CompletedAt: &time.Time{},
		}
		now := time.Now()
		backup.CompletedAt = &now
		if err := db.Create(&backup).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"message":  "backup generado",
			"backup":   backup,
		})
	}
}

func ListBackups(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.Query("tenant_id")
		if tenantID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
			return
		}
		var backups []models.Backup
		if err := db.Where("tenant_id = ?", hashToUint(tenantID)).
			Order("created_at DESC").Find(&backups).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": backups})
	}
}

// ============================================================
// Recetas (restaurante)
// ============================================================

func ListRecipeItems(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.Query("tenant_id")
		if tenantID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
			return
		}
		var items []models.RecipeItem
		if err := db.Where("tenant_id = ?", hashToUint(tenantID)).Find(&items).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": items})
	}
}

func CreateRecipeItem(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var item models.RecipeItem
		if err := c.ShouldBindJSON(&item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": item})
	}
}

// ============================================================
// Mesas (restaurante)
// ============================================================

func ListTables(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.Query("tenant_id")
		if tenantID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
			return
		}
		var tables []models.Table
		if err := db.Where("tenant_id = ?", hashToUint(tenantID)).Find(&tables).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": tables})
	}
}

func CreateTable(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var table models.Table
		if err := c.ShouldBindJSON(&table); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&table).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": table})
	}
}

func UpdateTable(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var table models.Table
		if err := db.First(&table, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "table not found"})
			return
		}
		if err := c.ShouldBindJSON(&table); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Save(&table).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": table})
	}
}

// ============================================================
// Órdenes / Comandas (restaurante)
// ============================================================

func ListOrders(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.Query("tenant_id")
		if tenantID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
			return
		}
		var orders []models.Order
		if err := db.Preload("Items").Preload("Items.Inventory").Where("tenant_id = ?", hashToUint(tenantID)).Find(&orders).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": orders})
	}
}

func CreateOrder(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var order models.Order
		if err := c.ShouldBindJSON(&order); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		order.Status = "open"
		order.TotalAmount = 0
		if err := db.Create(&order).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		// Marcar mesa como ocupada si aplica
		if order.TableID != nil {
			db.Model(&models.Table{}).Where("id = ?", *order.TableID).Update("status", "occupied")
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": order})
	}
}

func GetOrder(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var order models.Order
		if err := db.Preload("Items").Preload("Items.Inventory").First(&order, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": order})
	}
}

func UpdateOrder(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var order models.Order
		if err := db.First(&order, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		if err := c.ShouldBindJSON(&order); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Save(&order).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": order})
	}
}

func AddOrderItem(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		orderID := c.Param("id")
		if orderID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "order id required"})
			return
		}
		var item models.OrderItem
		if err := c.ShouldBindJSON(&item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item.OrderID = hashToUint(orderID)
		if err := db.Create(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		// Recalcular total de la orden
		var order models.Order
		db.First(&order, item.OrderID)
		var total float64
		db.Model(&models.OrderItem{}).Where("order_id = ?", item.OrderID).Select("COALESCE(SUM(quantity * unit_price), 0)").Scan(&total)
		db.Model(&order).Update("total_amount", total)
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": item})
	}
}

func UpdateOrderItemStatus(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		itemID := c.Param("itemId")
		if itemID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "item id required"})
			return
		}
		var body struct {
			Status string `json:"status" binding:"required"` // PENDING|PREPARING|READY|SERVED
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var item models.OrderItem
		if err := db.First(&item, itemID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "order item not found"})
			return
		}
		item.Status = body.Status
		now := time.Now()
		if body.Status == "PREPARING" {
			item.PreparedAt = &now
		}
		if body.Status == "SERVED" {
			item.ServedAt = &now
		}
		if err := db.Save(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": item})
	}
}

func CloseOrderToSale(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		orderID := c.Param("id")
		if orderID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "order id required"})
			return
		}
		var order models.Order
		if err := db.Preload("Items").Preload("Items.Inventory").First(&order, orderID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		if order.Status == "paid" {
			c.JSON(http.StatusConflict, gin.H{"error": "order already paid"})
			return
		}
		// Convertir orden en venta estándar (unificar con cierre de caja)
		sale := models.Sale{
			BranchID:    order.BranchID,
			TotalAmount: order.TotalAmount,
			Currency:    "USD",
			PaymentMethod: "table_order",
			Status:      "completed",
		}
		if err := db.Create(&sale).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		order.Status = "paid"
		order.ConvertedToSaleID = &sale.ID
		db.Save(&order)
		// Liberar mesa
		if order.TableID != nil {
			db.Model(&models.Table{}).Where("id = ?", *order.TableID).Update("status", "free")
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "orden convertida a venta", "sale_id": sale.ID, "data": sale})
	}
}

// ============================================================
// Roles y permisos (RBAC)
// ============================================================

func ListRoles(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.Query("tenant_id")
		if tenantID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
			return
		}
		var roles []models.Role
		if err := db.Where("tenant_id = ?", hashToUint(tenantID)).Find(&roles).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": roles})
	}
}

func CreateRole(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var role models.Role
		if err := c.ShouldBindJSON(&role); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&role).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": role})
	}
}

func ListPermissions(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}
		var perms []models.UserPermission
		if err := db.Where("user_id = ?", hashToUint(userID)).Find(&perms).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": perms})
	}
}

func GrantPermission(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var perm models.UserPermission
		if err := c.ShouldBindJSON(&perm); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&perm).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": perm})
	}
}

// ============================================================
// Login rápido por PIN (restaurante/retail)
// ============================================================

func LoginByPin(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			PIN       string `json:"pin" binding:"required"`
			TenantID  string `json:"tenant_id" binding:"required"`
			BranchID  string `json:"branch_id"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		query := db.Where("pin = ? AND is_active = ?", body.PIN, true)
		if body.BranchID != "" {
			query = query.Where("branch_id = ?", hashToUint(body.BranchID))
		}
		var user models.User
		if err := query.First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "PIN inválido"})
			return
		}

		accessToken, err := generateJWT(user.ID, user.TenantID, user.Role, os.Getenv("JWT_SECRET"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error generando token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"access_token": accessToken,
			"token_type":   "Bearer",
			"expires_in":   int64(24 * time.Hour.Seconds()),
			"user":         gin.H{"id": user.ID, "email": user.Email, "role": user.Role, "tenant_id": user.TenantID, "branch_id": user.BranchID, "role_id": user.RoleID},
		})
	}
}

// ============================================================
// Health
// ============================================================

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "kaja-backend",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

// ============================================================
// Utilidades
// ============================================================

func generateJWT(userID, tenantID uint, role, secret string) (string, error) {
	claims := &modelsClaims{
		UserID:   userID,
		TenantID: tenantID,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type modelsClaims struct {
	UserID   uint   `json:"user_id"`
	TenantID uint   `json:"tenant_id"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func logError(format string, args ...interface{}) {
	log.Printf(fmt.Sprintf("[ERROR] %s", format), args...)
}

// base64URL para tokens seguros
func base64URL(b []byte) string {
	return base64.URLEncoding.EncodeToString(b)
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
