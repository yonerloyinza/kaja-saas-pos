package sync

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	"gorm.io/gorm"

	"kaja-backend/internal/models"
)

// HLC (Hybrid Logical Clock) implementation for event ordering
type HLC struct {
	Physical uint64
	Logical  uint32
	Node     uint16
}

func NewHLC(nodeID uint16) HLC {
	return HLC{
		Physical: uint64(time.Now().UnixMilli()),
		Logical:  0,
		Node:     nodeID,
	}
}

func ParseHLC(hlc int64) HLC {
	physical := uint64(hlc >> 16)
	logical := uint32(hlc >> 8 & 0xFF)
	node := uint16(hlc & 0xFF)
	return HLC{Physical: physical, Logical: logical, Node: node}
}

func (h HLC) ToInt64() int64 {
	return int64((h.Physical << 16) | (uint64(h.Logical) << 8) | uint64(h.Node))
}

func (h HLC) Compare(other HLC) int {
	if h.Physical != other.Physical {
		if h.Physical < other.Physical {
			return -1
		}
		return 1
	}
	if h.Logical != other.Logical {
		if h.Logical < other.Logical {
			return -1
		}
		return 1
	}
	if h.Node != other.Node {
		if h.Node < other.Node {
			return -1
		}
		return 1
	}
	return 0
}

func (h HLC) Increment() HLC {
	h.Logical++
	if h.Logical > math.MaxUint8 {
		h.Logical = 0
		h.Physical = uint64(time.Now().UnixMilli())
	}
	return h
}

func (h HLC) Update(other HLC) HLC {
	result := h
	if other.Compare(result) > 0 {
		result = other
	}
	result.Logical++
	if result.Logical > math.MaxUint8 {
		result.Logical = 0
		result.Physical = uint64(time.Now().UnixMilli())
	}
	return result
}

type P2PPacket struct {
	ID             string          `json:"id"`
	TenantID       string          `json:"tenant_id"`
	BranchID       string          `json:"branch_id,omitempty"`
	DeviceID       string          `json:"device_id"`
	SenderRole     string          `json:"sender_role"`
	EventType      string          `json:"event_type"`
	HLCTimestamp   int64           `json:"hlc_timestamp"`
	Payload        json.RawMessage `json:"payload"`
	Signature      string          `json:"signature"`
	PrevEventID    string          `json:"prev_event_id,omitempty"`
	DeviceTimestamp int64          `json:"device_timestamp,omitempty"`
}

type SyncResult struct {
	EventID    string `json:"event_id"`
	Status     string `json:"status"`
	Conflict   bool   `json:"conflict"`
	Message    string `json:"message"`
	ResolvedBy string `json:"resolved_by,omitempty"`
}

type SyncService struct {
	db         *gorm.DB
	nodeID     uint16
	publicKeys map[string]ed25519.PublicKey
}

func NewSyncService(db *gorm.DB, nodeID uint16) *SyncService {
	return &SyncService{
		db:         db,
		nodeID:     nodeID,
		publicKeys: make(map[string]ed25519.PublicKey),
	}
}

func (s *SyncService) RegisterPublicKey(deviceID string, publicKey ed25519.PublicKey) {
	s.publicKeys[deviceID] = publicKey
}

func (s *SyncService) ProcessEvent(packet P2PPacket) (*SyncResult, error) {
	log.Printf("[P2P] Processing event %s from device %s type %s", packet.ID, packet.DeviceID, packet.EventType)

	if err := s.verifySignature(packet); err != nil {
		log.Printf("[P2P] Signature validation failed for event %s: %v", packet.ID, err)
		return &SyncResult{
			EventID: packet.ID,
			Status:  "rejected",
			Message: fmt.Sprintf("invalid signature: %v", err),
		}, nil
	}

	if err := s.validatePermissions(packet); err != nil {
		log.Printf("[P2P] Permission validation failed for event %s: %v", packet.ID, err)
		return &SyncResult{
			EventID: packet.ID,
			Status:  "rejected",
			Message: fmt.Sprintf("permission denied: %v", err),
		}, nil
	}

	var existing models.SyncLog
	if err := s.db.Where("id = ?", hashToUint(packet.ID)).First(&existing).Error; err == nil {
		log.Printf("[P2P] Duplicate event %s already processed", packet.ID)
		return &SyncResult{
			EventID: packet.ID,
			Status:  "merged",
			Message: "event already processed",
		}, nil
	}

	tenantID := hashToUint(packet.TenantID)
	deviceID := hashToUint(packet.DeviceID)

	syncLog := models.SyncLog{
		Base: models.Base{
			ID: hashToUint(packet.ID),
		},
		TenantID:       tenantID,
		EventType:      packet.EventType,
		HLCTimestamp:   packet.HLCTimestamp,
		Payload:        string(packet.Payload),
		Signature:      packet.Signature,
		SourceDeviceID: &deviceID,
		Status:         "pending",
	}

	if packet.BranchID != "" {
		branchID := hashToUint(packet.BranchID)
		syncLog.BranchID = &branchID
	}

	conflict, err := s.detectConflict(syncLog)
	if err != nil {
		return nil, fmt.Errorf("conflict detection failed: %w", err)
	}

	if conflict {
		syncLog.Status = "conflicted"
		result := &SyncResult{
			EventID:  packet.ID,
			Status:   "conflicted",
			Conflict: true,
			Message:  "conflict detected, requires manual resolution",
		}
		if err := s.db.Create(&syncLog).Error; err != nil {
			return nil, fmt.Errorf("failed to save conflicted event: %w", err)
		}
		return result, nil
	}

	syncLog.Status = "validated"
	if err := s.db.Create(&syncLog).Error; err != nil {
		return nil, fmt.Errorf("failed to save validated event: %w", err)
	}

	if err := s.applyEvent(packet); err != nil {
		syncLog.Status = "conflicted"
		s.db.Model(&syncLog).Update("status", "conflicted")
		return &SyncResult{
			EventID:  packet.ID,
			Status:   "conflicted",
			Conflict: true,
			Message:  fmt.Sprintf("event application failed: %v", err),
		}, nil
	}

	syncLog.Status = "merged"
	s.db.Model(&syncLog).Update("status", "merged")

	log.Printf("[P2P] Event %s merged successfully", packet.ID)
	return &SyncResult{
		EventID: packet.ID,
		Status:  "merged",
		Message: "event processed and merged successfully",
	}, nil
}

func (s *SyncService) verifySignature(packet P2PPacket) error {
	pubKey, ok := s.publicKeys[packet.DeviceID]
	if !ok {
		return fmt.Errorf("no public key registered for device %s", packet.DeviceID)
	}

	message := s.buildSignatureMessage(packet)

	sigBytes := []byte(packet.Signature)
	if len(sigBytes) != ed25519.SignatureSize {
		if len(sigBytes) == ed25519.SignatureSize*2 {
			decoded := make([]byte, ed25519.SignatureSize)
			for i := 0; i < ed25519.SignatureSize; i++ {
				_, err := fmt.Sscanf(string(sigBytes[i*2:i*2+2]), "%02x", &decoded[i])
				if err != nil {
					return fmt.Errorf("invalid signature encoding")
				}
			}
			sigBytes = decoded
		} else {
			return fmt.Errorf("invalid signature length: %d", len(sigBytes))
		}
	}

	if !ed25519.Verify(pubKey, message, sigBytes) {
		return fmt.Errorf("signature verification failed")
	}

	return nil
}

func (s *SyncService) buildSignatureMessage(packet P2PPacket) []byte {
	return []byte(fmt.Sprintf(
		"%s|%s|%s|%s|%s|%d|%s",
		packet.ID,
		packet.TenantID,
		packet.BranchID,
		packet.DeviceID,
		packet.EventType,
		packet.HLCTimestamp,
		string(packet.Payload),
	))
}

func (s *SyncService) validatePermissions(packet P2PPacket) error {
	var device models.Device
	if err := s.db.Where("device_id = ? AND tenant_id = ?", packet.DeviceID, packet.TenantID).First(&device).Error; err != nil {
		return fmt.Errorf("device %s not found in tenant %s", packet.DeviceID, packet.TenantID)
	}

	if packet.BranchID != "" {
		if device.BranchID == nil || *device.BranchID != hashToUint(packet.BranchID) {
			if packet.SenderRole != "owner" && packet.SenderRole != "admin" {
				return fmt.Errorf("device %s not authorized for branch %s", packet.DeviceID, packet.BranchID)
			}
		}
	}

	return nil
}

func (s *SyncService) detectConflict(event models.SyncLog) (bool, error) {
	if event.EventType == "sale" {
		var count int64
		s.db.Model(&models.SyncLog{}).
			Where("tenant_id = ? AND event_type = 'sale' AND hlc_timestamp >= ? AND hlc_timestamp <= ?",
				event.TenantID, event.HLCTimestamp-1000, event.HLCTimestamp+1000).
			Count(&count)
		if count > 0 {
			return true, nil
		}
	}

	if event.EventType == "close_shift" {
		var count int64
		s.db.Model(&models.SyncLog{}).
			Where("tenant_id = ? AND event_type = 'close_shift' AND status = 'merged'",
				event.TenantID).
			Count(&count)
		if count > 0 {
			return true, nil
		}
	}

	return false, nil
}

func (s *SyncService) applyEvent(packet P2PPacket) error {
	switch packet.EventType {
	case "sale":
		return s.applySale(packet)
	case "return":
		return s.applyReturn(packet)
	case "adjustment":
		return s.applyAdjustment(packet)
	case "shift_swap":
		return s.applyShiftSwap(packet)
	case "inventory_transfer":
		return s.applyInventoryTransfer(packet)
	case "close_shift":
		return s.applyCloseShift(packet)
	default:
		return fmt.Errorf("unknown event type: %s", packet.EventType)
	}
}

func (s *SyncService) applySale(packet P2PPacket) error {
	var payload struct {
		BranchID    string  `json:"branch_id"`
		TotalAmount float64 `json:"total_amount"`
		Currency    string  `json:"currency"`
	}
	if err := json.Unmarshal(packet.Payload, &payload); err != nil {
		return fmt.Errorf("invalid sale payload: %w", err)
	}

	sale := models.Sale{
		Base: models.Base{
			ID: hashToUint(packet.ID),
		},
		BranchID:       hashToUint(payload.BranchID),
		TotalAmount:    payload.TotalAmount,
		Currency:       payload.Currency,
		PaymentMethod:  "p2p",
		Status:         "completed",
	}
	return s.db.Create(&sale).Error
}

func (s *SyncService) applyReturn(packet P2PPacket) error {
	var payload struct {
		BranchID    string  `json:"branch_id"`
		TotalAmount float64 `json:"total_amount"`
		Currency    string  `json:"currency"`
	}
	if err := json.Unmarshal(packet.Payload, &payload); err != nil {
		return fmt.Errorf("invalid return payload: %w", err)
	}

	sale := models.Sale{
		Base: models.Base{
			ID: hashToUint(packet.ID),
		},
		BranchID:       hashToUint(payload.BranchID),
		TotalAmount:    -payload.TotalAmount,
		Currency:       payload.Currency,
		PaymentMethod:  "return",
		Status:         "completed",
	}
	return s.db.Create(&sale).Error
}

func (s *SyncService) applyAdjustment(packet P2PPacket) error {
	var payload struct {
		BranchID string  `json:"branch_id"`
		SKU      string  `json:"sku"`
		Quantity int     `json:"quantity"`
		Reason   string  `json:"reason"`
	}
	if err := json.Unmarshal(packet.Payload, &payload); err != nil {
		return fmt.Errorf("invalid adjustment payload: %w", err)
	}

	var inventory models.Inventory
	if err := s.db.Where("branch_id = ? AND sku = ?", hashToUint(payload.BranchID), payload.SKU).First(&inventory).Error; err != nil {
		inventory = models.Inventory{
			BranchID:         hashToUint(payload.BranchID),
			SKU:              payload.SKU,
			CurrentStock:     payload.Quantity,
			AverageCost:      0,
			MinStockAlert:    5,
			MaxStockCapacity: 1000,
		}
		if err := s.db.Create(&inventory).Error; err != nil {
			return err
		}
	} else {
		inventory.CurrentStock += payload.Quantity
		if err := s.db.Save(&inventory).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *SyncService) applyShiftSwap(packet P2PPacket) error {
	var payload struct {
		BranchID   string `json:"branch_id"`
		FromDevice string `json:"from_device_id"`
		ToDevice   string `json:"to_device_id"`
		Reason     string `json:"reason"`
	}
	if err := json.Unmarshal(packet.Payload, &payload); err != nil {
		return fmt.Errorf("invalid shift_swap payload: %w", err)
	}
	_ = payload
	return nil
}

func (s *SyncService) applyInventoryTransfer(packet P2PPacket) error {
	var payload struct {
		FromBranchID string  `json:"from_branch_id"`
		ToBranchID   string  `json:"to_branch_id"`
		SKU          string  `json:"sku"`
		Quantity     int     `json:"quantity"`
	}
	if err := json.Unmarshal(packet.Payload, &payload); err != nil {
		return fmt.Errorf("invalid inventory_transfer payload: %w", err)
	}

	var sourceInv models.Inventory
	if err := s.db.Where("branch_id = ? AND sku = ?", hashToUint(payload.FromBranchID), payload.SKU).First(&sourceInv).Error; err != nil {
		return fmt.Errorf("insufficient stock in source branch for SKU %s", payload.SKU)
	}
	if sourceInv.CurrentStock < payload.Quantity {
		return fmt.Errorf("insufficient stock: have %d, need %d", sourceInv.CurrentStock, payload.Quantity)
	}
	sourceInv.CurrentStock -= payload.Quantity
	if err := s.db.Save(&sourceInv).Error; err != nil {
		return err
	}

	var destInv models.Inventory
	if err := s.db.Where("branch_id = ? AND sku = ?", hashToUint(payload.ToBranchID), payload.SKU).First(&destInv).Error; err != nil {
		destInv = models.Inventory{
			BranchID:         hashToUint(payload.ToBranchID),
			SKU:              payload.SKU,
			CurrentStock:     payload.Quantity,
			AverageCost:      sourceInv.AverageCost,
			MinStockAlert:    5,
			MaxStockCapacity: 1000,
		}
		if err := s.db.Create(&destInv).Error; err != nil {
			return err
		}
	} else {
		destInv.CurrentStock += payload.Quantity
		if err := s.db.Save(&destInv).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *SyncService) applyCloseShift(packet P2PPacket) error {
	var payload struct {
		BranchID          string  `json:"branch_id"`
		FinalCashAmount   float64 `json:"final_cash_amount"`
		DiscrepancyAmount float64 `json:"discrepancy_amount"`
		BlindClose        bool    `json:"blind_close"`
	}
	if err := json.Unmarshal(packet.Payload, &payload); err != nil {
		return fmt.Errorf("invalid close_shift payload: %w", err)
	}

	var shift models.Shift
	if err := s.db.Where("branch_id = ? AND status = 'open'", hashToUint(payload.BranchID)).First(&shift).Error; err != nil {
		return fmt.Errorf("no open shift found for branch %s", payload.BranchID)
	}

	shift.Status = "closed"
	shift.FinalCashAmount = &payload.FinalCashAmount
	shift.DiscrepancyAmount = &payload.DiscrepancyAmount
	shift.BlindClose = payload.BlindClose
	now := time.Now()
	shift.ClosedAt = &now

	return s.db.Save(&shift).Error
}

func (s *SyncService) GetPendingEvents(tenantID string) ([]models.SyncLog, error) {
	var events []models.SyncLog
	if err := s.db.Where("tenant_id = ? AND status = 'pending'", hashToUint(tenantID)).
		Order("hlc_timestamp ASC").
		Find(&events).Error; err != nil {
		return nil, err
	}
	return events, nil
}

func (s *SyncService) GetConflicts(tenantID string) ([]models.SyncLog, error) {
	var conflicts []models.SyncLog
	if err := s.db.Where("tenant_id = ? AND status = 'conflicted'", hashToUint(tenantID)).
		Order("hlc_timestamp ASC").
		Find(&conflicts).Error; err != nil {
		return nil, err
	}
	return conflicts, nil
}

func (s *SyncService) ResolveConflict(eventID string, resolution string) error {
	var event models.SyncLog
	if err := s.db.Where("id = ?", hashToUint(eventID)).First(&event).Error; err != nil {
		return fmt.Errorf("event not found: %w", err)
	}

	event.Status = resolution
	now := time.Now()
	event.ResolvedAt = &now

	return s.db.Save(&event).Error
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

func SortEventsByHLC(events []models.SyncLog) {
	sort.Slice(events, func(i, j int) bool {
		return events[i].HLCTimestamp < events[j].HLCTimestamp
	})
}

func (s *SyncService) GetNextHLC(deviceID string) int64 {
	var lastEvent models.SyncLog
	if err := s.db.Where("source_device_id = ?", hashToUint(deviceID)).
		Order("hlc_timestamp DESC").
		First(&lastEvent).Error; err != nil {
		return NewHLC(s.nodeID).ToInt64()
	}

	lastHLC := ParseHLC(lastEvent.HLCTimestamp)
	nextHLC := lastHLC.Increment()
	return nextHLC.ToInt64()
}

type SyncStatus struct {
	TenantID        string     `json:"tenant_id"`
	PendingCount    int64      `json:"pending_count"`
	ConflictedCount int64      `json:"conflicted_count"`
	MergedCount     int64      `json:"merged_count"`
	LastSync        *time.Time `json:"last_sync,omitempty"`
}

func (s *SyncService) GetSyncStatus(tenantID string) (*SyncStatus, error) {
	status := &SyncStatus{TenantID: tenantID}

	var pendingCount int64
	s.db.Model(&models.SyncLog{}).Where("tenant_id = ? AND status = 'pending'", hashToUint(tenantID)).Count(&pendingCount)
	status.PendingCount = pendingCount

	var conflictedCount int64
	s.db.Model(&models.SyncLog{}).Where("tenant_id = ? AND status = 'conflicted'", hashToUint(tenantID)).Count(&conflictedCount)
	status.ConflictedCount = conflictedCount

	var mergedCount int64
	s.db.Model(&models.SyncLog{}).Where("tenant_id = ? AND status = 'merged'", hashToUint(tenantID)).Count(&mergedCount)
	status.MergedCount = mergedCount

	var lastEvent models.SyncLog
	if err := s.db.Where("tenant_id = ?", hashToUint(tenantID)).
		Order("hlc_timestamp DESC").
		First(&lastEvent).Error; err == nil {
		now := time.Unix(0, lastEvent.HLCTimestamp*1000000)
		status.LastSync = &now
	}

	return status, nil
}
