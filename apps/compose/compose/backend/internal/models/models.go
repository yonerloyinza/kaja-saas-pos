package models

import (
	"time"

	"gorm.io/gorm"
)

// Base model con campos comunes
type Base struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// Tenant - Empresa/negocio
type Tenant struct {
	Base
	Name               string     `gorm:"size:255;not null" json:"name"`
	SubscriptionPlan   string     `gorm:"size:50;default:'basic'" json:"subscription_plan"`
	BusinessMode       string     `gorm:"size:20;default:'RETAIL'" json:"business_mode"` // RETAIL | RESTAURANT | HYBRID
	Branches           []Branch   `gorm:"foreignKey:TenantID" json:"branches,omitempty"`
	Devices            []Device   `gorm:"foreignKey:TenantID" json:"devices,omitempty"`
	Subscriptions      []Subscription `gorm:"foreignKey:TenantID" json:"subscriptions,omitempty"`
	Backups            []Backup   `gorm:"foreignKey:TenantID" json:"backups,omitempty"`
	Roles              []Role     `gorm:"foreignKey:TenantID" json:"roles,omitempty"`
	UserPermissions    []UserPermission `gorm:"foreignKey:TenantID" json:"user_permissions,omitempty"`
	Tables             []Table    `gorm:"foreignKey:TenantID" json:"tables,omitempty"`
	Orders             []Order    `gorm:"foreignKey:TenantID" json:"orders,omitempty"`
	RecipeItems        []RecipeItem `gorm:"foreignKey:TenantID" json:"recipe_items,omitempty"`
}

// Branch - Sucursal
type Branch struct {
	Base
	TenantID   uint   `gorm:"not null;index" json:"tenant_id"`
	Name       string `gorm:"size:255;not null" json:"name"`
	Address    string `gorm:"type:text" json:"address"`
	Timezone   string `gorm:"size:50;not null" json:"timezone"`
	Tenant     Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	Devices    []Device `gorm:"foreignKey:BranchID" json:"devices,omitempty"`
	Shifts     []Shift  `gorm:"foreignKey:BranchID" json:"shifts,omitempty"`
	Inventory  []Inventory `gorm:"foreignKey:BranchID" json:"inventory,omitempty"`
	Sales      []Sale   `gorm:"foreignKey:BranchID" json:"sales,omitempty"`
	Shrinkages []Shrinkage `gorm:"foreignKey:BranchID" json:"shrinkages,omitempty"`
}

// Device - Dispositivo cliente KMP
type Device struct {
	Base
	TenantID    uint    `gorm:"not null;index" json:"tenant_id"`
	BranchID    *uint   `gorm:"index" json:"branch_id,omitempty"`
	DeviceID    string  `gorm:"size:255;not null;uniqueIndex" json:"device_id"`
	PublicKey   string  `gorm:"type:text;not null" json:"public_key"`
	LastHeartbeat *time.Time `json:"last_heartbeat,omitempty"`
	Status      string  `gorm:"size:50;default:'offline'" json:"status"` // online|offline|syncing|suspicious
	OfflineEventCount int  `gorm:"default:0" json:"offline_event_count"`
	LastOfflineSync   *time.Time `json:"last_offline_sync,omitempty"`
	Tenant    Tenant   `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	Branch    *Branch  `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
}

// Shift - Turno de caja
type Shift struct {
	Base
	BranchID          uint    `gorm:"not null;index" json:"branch_id"`
	CashierDeviceID   *uint   `gorm:"index" json:"cashier_device_id,omitempty"`
	StartTime         time.Time `gorm:"not null" json:"start_time"`
	EndTime           *time.Time `json:"end_time,omitempty"`
	Status            string   `gorm:"size:50;default:'open'" json:"status"` // open|closed|discrepancy
	InitialCashAmount float64  `gorm:"not null" json:"initial_cash_amount"`
	FinalCashAmount   *float64 `json:"final_cash_amount,omitempty"`
	DiscrepancyAmount *float64 `json:"discrepancy_amount,omitempty"`
	ClosedByDeviceID  *uint    `gorm:"index" json:"closed_by_device_id,omitempty"`
	ClosedAt          *time.Time `json:"closed_at,omitempty"`
	BlindClose        bool     `gorm:"default:false" json:"blind_close"`
	Branch            Branch   `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	Sales             []Sale   `gorm:"foreignKey:ShiftID" json:"sales,omitempty"`
}

// Sale - Transacción de venta
type Sale struct {
	Base
	BranchID    uint    `gorm:"not null;index" json:"branch_id"`
	ShiftID     *uint   `gorm:"index" json:"shift_id,omitempty"`
	DeviceID    *uint   `gorm:"index" json:"device_id,omitempty"`
	TotalAmount float64 `gorm:"not null" json:"total_amount"`
	Currency    string  `gorm:"size:3;default:'USD'" json:"currency"`
	PaymentMethod string `gorm:"size:50" json:"payment_method"`
	Status      string  `gorm:"size:50;default:'completed'" json:"status"` // completed|refunded|cancelled
	Branch      Branch  `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	Payments    []Payment `gorm:"foreignKey:SaleID" json:"payments,omitempty"`
}

// Payment - Pago (multi-moneda)
type Payment struct {
	Base
	SaleID        uint    `gorm:"not null;index" json:"sale_id"`
	Amount        float64 `gorm:"not null" json:"amount"`
	Currency      string  `gorm:"size:3;not null" json:"currency"`
	ExchangeRate  *float64 `json:"exchange_rate,omitempty"`
	PaymentMethod string  `gorm:"size:50;not null" json:"payment_method"`
	DeviceID      *uint   `gorm:"index" json:"device_id,omitempty"`
}

// Inventory - Stock por sucursal
type Inventory struct {
	Base
	BranchID        uint    `gorm:"not null;index" json:"branch_id"`
	SKU             string  `gorm:"size:100;not null;uniqueIndex:idx_inventory_branch_sku" json:"sku"`
	ProductType     string  `gorm:"size:20;default:'SIMPLE'" json:"product_type"` // SIMPLE | INGREDIENT | RECIPE
	CurrentStock    int     `gorm:"not null;default:0" json:"current_stock"`
	AverageCost     float64 `gorm:"not null;default:0" json:"average_cost"`
	LastCostUpdate  *time.Time `json:"last_cost_update,omitempty"`
	MinStockAlert   int     `gorm:"default:5" json:"min_stock_alert"`
	MaxStockCapacity int    `gorm:"default:1000" json:"max_stock_capacity"`
	Branch          Branch  `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
}

// RecipeItem - Relación de receta: producto RECIPE -> ingrediente (cantidad decimal)
type RecipeItem struct {
	Base
	TenantID   uint    `gorm:"not null;index" json:"tenant_id"`
	RecipeID   uint    `gorm:"not null;index" json:"recipe_id"`      // ID del producto RECIPE en inventory
	IngredientID uint   `gorm:"not null;index" json:"ingredient_id"` // ID del producto INGREDIENT/SIMPLE en inventory
	Quantity   float64 `gorm:"not null;default:0" json:"quantity"`   // cantidad a descontar (gramos, ml, unidades)
	Unit       string  `gorm:"size:20;default:'unit'" json:"unit"`   // unit|gram|ml|oz
}

// Table - Mesa/Zona del restaurante
type Table struct {
	Base
	TenantID   uint   `gorm:"not null;index" json:"tenant_id"`
	BranchID   uint   `gorm:"not null;index" json:"branch_id"`
	Number     string `gorm:"size:50;not null" json:"number"`  // número o nombre de la mesa
	Zone       string `gorm:"size:50" json:"zone"`             // zona/salón
	Capacity   int    `gorm:"default:4" json:"capacity"`
	Status     string `gorm:"size:20;default:'free'" json:"status"` // free|occupied|cleaning|reserved
	Tenant     Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	Branch     Branch `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	Orders     []Order `gorm:"foreignKey:TableID" json:"orders,omitempty"`
}

// Order - Orden abierta de mesa/comanda
type Order struct {
	Base
	TenantID   uint    `gorm:"not null;index" json:"tenant_id"`
	BranchID   uint    `gorm:"not null;index" json:"branch_id"`
	TableID    *uint   `gorm:"index" json:"table_id,omitempty"`
	WaiterID   *uint   `gorm:"index" json:"waiter_id,omitempty"` // usuario que tomó la orden
	Status     string  `gorm:"size:20;default:'open'" json:"status"` // open|paid|closed|voided
	TotalAmount float64 `gorm:"not null;default:0" json:"total_amount"`
	ConvertedToSaleID *uint `gorm:"index" json:"converted_to_sale_id,omitempty"` // Sale generada al cobrar
	Tenant     Tenant  `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	Branch     Branch  `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	Table      *Table  `gorm:"foreignKey:TableID" json:"table,omitempty"`
	Items      []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

// OrderItem - Ítem de una orden/comanda
type OrderItem struct {
	Base
	OrderID        uint    `gorm:"not null;index" json:"order_id"`
	InventoryID    uint    `gorm:"not null;index" json:"inventory_id"`
	Quantity       float64 `gorm:"not null;default:1" json:"quantity"`
	UnitPrice      float64 `gorm:"not null;default:0" json:"unit_price"`
	Notes          string  `gorm:"size:255" json:"notes"` // modificadores ej. "sin cebolla"
	Status         string  `gorm:"size:20;default:'PENDING'" json:"status"` // PENDING|PREPARING|READY|SERVED
	PreparedAt     *time.Time `json:"prepared_at,omitempty"`
	ServedAt       *time.Time `json:"served_at,omitempty"`
	Order          Order   `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	Inventory      Inventory `gorm:"foreignKey:InventoryID" json:"inventory,omitempty"`
}

// Role - Rol de usuario con permisos atómicos
type Role struct {
	Base
	TenantID   uint   `gorm:"not null;index" json:"tenant_id"`
	Name       string `gorm:"size:50;not null" json:"name"` // ADMIN|CASHIER|WAITER|KITCHEN|WAREHOUSE
	Permissions string `gorm:"size:255;not null" json:"permissions"` // lista separada por comas de permisos atómicos
	Tenant     Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	Users      []User `gorm:"foreignKey:RoleID" json:"users,omitempty"`
}

// UserPermission - Permiso atómico asignado a un usuario (sobrescribe rol)
type UserPermission struct {
	Base
	TenantID   uint   `gorm:"not null;index" json:"tenant_id"`
	UserID     uint   `gorm:"not null;index" json:"user_id"`
	Permission string `gorm:"size:100;not null" json:"permission"` // ej. CAN_CHARGE, CAN_TAKE_ORDERS
	Granted    bool   `gorm:"default:true" json:"granted"`
	Tenant     Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
}

// User - Usuario del sistema
type User struct {
	Base
	TenantID   uint    `gorm:"not null;index" json:"tenant_id"`
	BranchID   *uint   `gorm:"index" json:"branch_id,omitempty"`
	RoleID     *uint   `gorm:"index" json:"role_id,omitempty"`
	Email      string  `gorm:"size:255;not null;uniqueIndex" json:"email"`
	Password   string  `gorm:"size:255;not null" json:"-"` // never expose
	PIN        string  `gorm:"size:10" json:"-"` // PIN numérico de 4-6 dígitos (hash)
	Role       string  `gorm:"size:50;not null" json:"role"` // owner|administrativo|cashier (legacy) / ADMIN|CASHIER|WAITER|KITCHEN|WAREHOUSE
	DeviceID   *uint   `gorm:"index" json:"device_id,omitempty"`
	IsActive   bool    `gorm:"default:true" json:"is_active"`
	Tenant     Tenant  `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	Branch     *Branch `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	RoleRel    *Role   `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

// Shrinkage - Mermas y roturas
type Shrinkage struct {
	Base
	BranchID   uint    `gorm:"not null;index" json:"branch_id"`
	Amount     float64 `gorm:"not null" json:"amount"`
	Reason     string  `gorm:"size:100" json:"reason"` // rotura, hurto, mermas, etc.
	DeviceID   *uint   `gorm:"index" json:"device_id,omitempty"`
	ShiftID    *uint   `gorm:"index" json:"shift_id,omitempty"`
}

// AuditLog - Bitácora inmutable (append-only)
type AuditLog struct {
	Base
	TenantID      uint      `gorm:"not null;index" json:"tenant_id"`
	Action        string    `gorm:"size:50;not null" json:"action"` // create|update|delete|login|logout|sync|sale|return|adjustment|shift_swap|close_shift
	EntityType    string    `gorm:"size:50;not null" json:"entity_type"`
	EntityID      uint      `gorm:"not null" json:"entity_id"`
	OldValues     string    `gorm:"type:text" json:"old_values,omitempty"`
	NewValues     string    `gorm:"type:text" json:"new_values,omitempty"`
	UserDeviceID  *uint     `gorm:"index" json:"user_device_id,omitempty"`
	HLCTimestamp  int64     `gorm:"not null" json:"hlc_timestamp"`
	IPAddress     string    `gorm:"size:45" json:"ip_address,omitempty"`
	UserAgent     string    `gorm:"type:text" json:"user_agent,omitempty"`
	SessionToken  string    `gorm:"size:255" json:"session_token,omitempty"`
	Purpose       string    `gorm:"size:100" json:"purpose"`
}

// SyncLog - Event Sourcing / Sync Log con HLC
type SyncLog struct {
	Base
	TenantID       uint    `gorm:"not null;index" json:"tenant_id"`
	BranchID       *uint   `gorm:"index" json:"branch_id,omitempty"`
	DeviceID       *uint   `gorm:"index" json:"device_id,omitempty"`
	EventType      string  `gorm:"size:50;not null" json:"event_type"` // sale|return|adjustment|shift_swap|inventory_transfer|close_shift
	HLCTimestamp   int64   `gorm:"not null;index" json:"hlc_timestamp"`
	Payload        string  `gorm:"type:text;not null" json:"payload"`
	Signature      string  `gorm:"type:text;not null" json:"signature"`
	SourceDeviceID *uint   `gorm:"index" json:"source_device_id,omitempty"`
	Status         string  `gorm:"size:50;default:'pending'" json:"status"` // pending|validated|conflicted|merged
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
}

// Backup - Backups programados
type Backup struct {
	Base
	TenantID      uint    `gorm:"not null;index" json:"tenant_id"`
	Filename      string  `gorm:"size:255;not null" json:"filename"`
	FileSize      int64   `gorm:"not null" json:"file_size"`
	StoragePath   string  `gorm:"type:text;not null" json:"storage_path"`
	Encrypted     bool    `gorm:"default:true" json:"encrypted"`
	Status        string  `gorm:"size:50;default:'pending'" json:"status"` // pending|completed|failed
	DueDate       *time.Time `json:"due_date,omitempty"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
}

// Subscription - Suscripciones SaaS
type Subscription struct {
	Base
	TenantID   uint    `gorm:"not null;index" json:"tenant_id"`
	Plan       string  `gorm:"size:50;not null" json:"plan"`
	Amount     float64 `gorm:"not null" json:"amount"`
	Currency   string  `gorm:"size:3;default:'USD'" json:"currency"`
	Status     string  `gorm:"size:50;default:'active'" json:"status"` // active|paused|cancelled|expired
	PeriodStart *time.Time `json:"period_start,omitempty"`
	PeriodEnd   *time.Time `json:"period_end,omitempty"`
	PaymentID   *uint   `gorm:"index" json:"payment_id,omitempty"`
}

// ActivationToken - Token de vinculación de un solo uso (TTL 15 min)
type ActivationToken struct {
	Base
	Token     string     `gorm:"size:255;not null;uniqueIndex" json:"token"`
	TenantID  uint       `gorm:"not null;index" json:"tenant_id"`
	ExpiresAt time.Time  `gorm:"not null" json:"expires_at"`
	Used      bool       `gorm:"default:false" json:"used"`
}

// User - Usuario del sistema
type User struct {
	Base
	TenantID   uint    `gorm:"not null;index" json:"tenant_id"`
	BranchID   *uint   `gorm:"index" json:"branch_id,omitempty"`
	Email      string  `gorm:"size:255;not null;uniqueIndex" json:"email"`
	Password   string  `gorm:"size:255;not null" json:"-"` // never expose
	Role       string  `gorm:"size:50;not null" json:"role"` // owner|administrativo|cashier
	PINHash    string  `gorm:"size:255" json:"-"` // PIN offline de 6 dígitos
	DeviceID   *uint   `gorm:"index" json:"device_id,omitempty"`
	IsActive   bool    `gorm:"default:true" json:"is_active"`
}
