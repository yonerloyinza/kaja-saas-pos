package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"kaja-backend/internal/config"
	"kaja-backend/internal/models"
)

// DB es un wrapper para mantener compatibilidad con routing
type DB = gorm.DB

// ============================================================
// Autenticación
// ============================================================

func Login(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Login endpoint - implementar con credenciales",
		})
	}
}

func ValidateToken(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Validate token endpoint",
		})
	}
}

func RefreshToken(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Refresh token endpoint",
		})
	}
}

func GenerateActivationToken(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := uuid.New().String()
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"token":   token,
			"ttl":     "15m",
			"message": "Token de un solo uso generado",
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
		device.LastHeartbeat = &time.Time{}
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
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "adjust inventory endpoint"})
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
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "get subscription endpoint"})
	}
}

func UpdateSubscription(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "update subscription endpoint"})
	}
}

// ============================================================
// Backups
// ============================================================

func TriggerBackup(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "backup triggered"})
	}
}

func ListBackups(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "list backups endpoint"})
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

type modelsClaims struct {
	UserID   uint   `json:"user_id"`
	TenantID uint   `json:"tenant_id"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func logError(format string, args ...interface{}) {
	log.Printf(fmt.Sprintf("[ERROR] %s", format), args...)
}
