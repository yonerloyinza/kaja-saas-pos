package sync

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"kaja-backend/internal/models"
	"gorm.io/gorm"
)

// Handlers handles HTTP requests for P2P synchronization
type Handlers struct {
	service *SyncService
}

// NewHandlers creates new sync handlers
func NewHandlers(service *SyncService) *Handlers {
	return &Handlers{service: service}
}

// IngestEvent handles incoming P2P events from KMP devices
func (h *Handlers) IngestEvent(c *gin.Context) {
	var packet P2PPacket
	if err := c.ShouldBindJSON(&packet); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	result, err := h.service.ProcessEvent(packet)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal server error",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"data":   result,
	})
}

// GetPendingEvents returns pending events for a tenant
func (h *Handlers) GetPendingEvents(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	if tenantID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	events, err := h.service.GetPendingEvents(tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to get pending events",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"data":   events,
		"count":  len(events),
	})
}

// GetConflicts returns conflicted events for a tenant
func (h *Handlers) GetConflicts(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	if tenantID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	conflicts, err := h.service.GetConflicts(tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to get conflicts",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"data":   conflicts,
		"count":  len(conflicts),
	})
}

// ResolveConflict manually resolves a conflicted event
func (h *Handlers) ResolveConflict(c *gin.Context) {
	eventID := c.Param("eventID")
	if eventID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "eventID is required"})
		return
	}

	var body struct {
		Resolution string `json:"resolution"` // validated|rejected
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if body.Resolution != "validated" && body.Resolution != "rejected" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "resolution must be 'validated' or 'rejected'"})
		return
	}

	if err := h.service.ResolveConflict(eventID, body.Resolution); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to resolve conflict",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": fmt.Sprintf("event %s resolved as %s", eventID, body.Resolution),
	})
}

// GetSyncStatus returns synchronization status for a tenant
func (h *Handlers) GetSyncStatus(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	if tenantID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	status, err := h.service.GetSyncStatus(tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to get sync status",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"data":   status,
	})
}

// GetNextHLC returns the next HLC timestamp for a device
func (h *Handlers) GetNextHLC(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "device_id is required"})
		return
	}

	nextHLC := h.service.GetNextHLC(deviceID)

	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"device_id": deviceID,
		"hlc":       nextHLC,
	})
}

// RegisterDeviceKey registers a device's public key for signature verification
func (h *Handlers) RegisterDeviceKey(c *gin.Context) {
	var body struct {
		DeviceID  string `json:"device_id"`
		PublicKey string `json:"public_key"` // hex encoded ed25519 public key
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Decode hex public key
	keyBytes := make([]byte, 32)
	if len(body.PublicKey) != 64 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "public_key must be 64 hex characters"})
		return
	}
	for i := 0; i < 32; i++ {
		_, err := fmt.Sscanf(body.PublicKey[i*2:i*2+2], "%02x", &keyBytes[i])
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid public key encoding"})
			return
		}
	}

	pubKey := ed25519.PublicKey(keyBytes)
	h.service.RegisterPublicKey(body.DeviceID, pubKey)

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": fmt.Sprintf("public key registered for device %s", body.DeviceID),
	})
}

// RegisterRoutes registers sync routes on the Gin engine
func RegisterRoutes(r *gin.RouterGroup, service *SyncService) {
	h := NewHandlers(service)

	sync := r.Group("/sync")
	{
		sync.POST("/ingest", h.IngestEvent)
		sync.GET("/pending", h.GetPendingEvents)
		sync.GET("/conflicts", h.GetConflicts)
		sync.POST("/resolve/:eventID", h.ResolveConflict)
		sync.GET("/status", h.GetSyncStatus)
		sync.GET("/next-hlc", h.GetNextHLC)
		sync.POST("/device-key", h.RegisterDeviceKey)
	}
}

// Ensure imports are used
var _ = log.Println
var _ = models.SyncLog{}
var _ = gorm.Model{}
var _ = json.Unmarshal
