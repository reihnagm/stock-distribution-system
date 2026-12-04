package database

import "time"

type User struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Name         string     `json:"name"`
	Email        string     `gorm:"uniqueIndex" json:"email"`
	PasswordHash string     `json:"-"`
	Role         string     `gorm:"index;default:STORE_STAFF" json:"role"`
	StoreID      *uint      `gorm:"index" json:"store_id"`
	IsActive     bool       `gorm:"default:true;index" json:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type Role struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"uniqueIndex" json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type Permission struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Code        string    `gorm:"uniqueIndex" json:"code"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type RolePermission struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RoleID       uint      `gorm:"uniqueIndex:ux_role_permission" json:"role_id"`
	PermissionID uint      `gorm:"uniqueIndex:ux_role_permission" json:"permission_id"`
	CreatedAt    time.Time `json:"created_at"`
}

type Warehouse struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	Code      string    `gorm:"uniqueIndex" json:"code"`
	CreatedAt time.Time `json:"created_at"`
}
type Store struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	Code      string    `gorm:"uniqueIndex" json:"code"`
	CreatedAt time.Time `json:"created_at"`
}
type Supplier struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
type Product struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	SKU       string    `gorm:"uniqueIndex" json:"sku"`
	Name      string    `json:"name"`
	BaseUnit  string    `json:"base_unit"`
	MinStock  int64     `json:"min_stock"`
	CreatedAt time.Time `json:"created_at"`
}

type ProductUnit struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ProductID  uint      `gorm:"index" json:"product_id"`
	Name       string    `json:"name"`
	Multiplier int64     `json:"multiplier"`
	CreatedAt  time.Time `json:"created_at"`
}

type ProductBatch struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	ProductID uint       `gorm:"index" json:"product_id"`
	BatchNo   string     `gorm:"index" json:"batch_no"`
	ExpiredAt *time.Time `gorm:"index" json:"expired_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type InventoryStock struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	LocationType string    `gorm:"uniqueIndex:ux_stock_loc" json:"location_type"`
	LocationID   uint      `gorm:"uniqueIndex:ux_stock_loc" json:"location_id"`
	ProductID    uint      `gorm:"uniqueIndex:ux_stock_loc" json:"product_id"`
	BatchID      uint      `gorm:"uniqueIndex:ux_stock_loc" json:"batch_id"`
	Quantity     int64     `json:"quantity"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type InventoryMovement struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	LocationType  string    `gorm:"index" json:"location_type"`
	LocationID    uint      `gorm:"index" json:"location_id"`
	ProductID     uint      `gorm:"index" json:"product_id"`
	BatchID       uint      `gorm:"index" json:"batch_id"`
	MovementType  string    `gorm:"index" json:"movement_type"`
	Quantity      int64     `json:"quantity"`
	BeforeStock   int64     `json:"before_stock"`
	AfterStock    int64     `json:"after_stock"`
	ReferenceType string    `json:"reference_type"`
	ReferenceID   uint      `json:"reference_id"`
	CreatedBy     uint      `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
}

type SupplierReceiving struct {
	ID          uint                    `gorm:"primaryKey" json:"id"`
	ReceivingNo string                  `gorm:"uniqueIndex" json:"receiving_no"`
	SupplierID  uint                    `gorm:"index" json:"supplier_id"`
	WarehouseID uint                    `gorm:"index" json:"warehouse_id"`
	PONumber    string                  `json:"po_number"`
	DONumber    string                  `json:"do_number"`
	Status      string                  `gorm:"index" json:"status"`
	ReceivedBy  uint                    `json:"received_by"`
	CreatedAt   time.Time               `json:"created_at"`
	Items       []SupplierReceivingItem `json:"items"`
}
type SupplierReceivingItem struct {
	ID                  uint  `gorm:"primaryKey" json:"id"`
	SupplierReceivingID uint  `gorm:"index" json:"supplier_receiving_id"`
	ProductID           uint  `json:"product_id"`
	BatchID             uint  `json:"batch_id"`
	Quantity            int64 `json:"quantity"`
}

type StockRequest struct {
	ID         uint               `gorm:"primaryKey" json:"id"`
	RequestNo  string             `gorm:"uniqueIndex" json:"request_no"`
	StoreID    uint               `gorm:"index" json:"store_id"`
	Status     string             `gorm:"index" json:"status"`
	Reason     string             `json:"reason"`
	CreatedBy  uint               `json:"created_by"`
	ApprovedBy *uint              `json:"approved_by"`
	CreatedAt  time.Time          `json:"created_at"`
	Items      []StockRequestItem `json:"items"`
}
type StockRequestItem struct {
	ID             uint  `gorm:"primaryKey" json:"id"`
	StockRequestID uint  `gorm:"index" json:"stock_request_id"`
	ProductID      uint  `json:"product_id"`
	BatchID        uint  `json:"batch_id"`
	Quantity       int64 `json:"quantity"`
}

type StockTransfer struct {
	ID             uint                `gorm:"primaryKey" json:"id"`
	TransferNo     string              `gorm:"uniqueIndex" json:"transfer_no"`
	StockRequestID uint                `gorm:"index" json:"stock_request_id"`
	WarehouseID    uint                `json:"warehouse_id"`
	StoreID        uint                `json:"store_id"`
	Status         string              `gorm:"index" json:"status"`
	CreatedBy      uint                `json:"created_by"`
	CreatedAt      time.Time           `json:"created_at"`
	Items          []StockTransferItem `json:"items"`
}
type StockTransferItem struct {
	ID              uint  `gorm:"primaryKey" json:"id"`
	StockTransferID uint  `gorm:"index" json:"stock_transfer_id"`
	ProductID       uint  `json:"product_id"`
	BatchID         uint  `json:"batch_id"`
	Quantity        int64 `json:"quantity"`
	ReceivedQty     int64 `json:"received_qty"`
}

type StockAdjustment struct {
	ID           uint                  `gorm:"primaryKey" json:"id"`
	AdjustmentNo string                `gorm:"uniqueIndex" json:"adjustment_no"`
	LocationType string                `gorm:"index" json:"location_type"`
	LocationID   uint                  `gorm:"index" json:"location_id"`
	Reason       string                `json:"reason"`
	Status       string                `gorm:"index" json:"status"`
	CreatedBy    uint                  `json:"created_by"`
	ApprovedBy   *uint                 `json:"approved_by"`
	CreatedAt    time.Time             `json:"created_at"`
	Items        []StockAdjustmentItem `json:"items"`
}
type StockAdjustmentItem struct {
	ID                uint  `gorm:"primaryKey" json:"id"`
	StockAdjustmentID uint  `gorm:"index" json:"stock_adjustment_id"`
	ProductID         uint  `json:"product_id"`
	BatchID           uint  `json:"batch_id"`
	QuantityDelta     int64 `json:"quantity_delta"`
}

type StockOpname struct {
	ID           uint              `gorm:"primaryKey" json:"id"`
	OpnameNo     string            `gorm:"uniqueIndex" json:"opname_no"`
	LocationType string            `gorm:"index" json:"location_type"`
	LocationID   uint              `gorm:"index" json:"location_id"`
	Status       string            `gorm:"index" json:"status"`
	CreatedBy    uint              `json:"created_by"`
	CreatedAt    time.Time         `json:"created_at"`
	Items        []StockOpnameItem `json:"items"`
}
type StockOpnameItem struct {
	ID            uint  `gorm:"primaryKey" json:"id"`
	StockOpnameID uint  `gorm:"index" json:"stock_opname_id"`
	ProductID     uint  `json:"product_id"`
	BatchID       uint  `json:"batch_id"`
	SystemQty     int64 `json:"system_qty"`
	PhysicalQty   int64 `json:"physical_qty"`
	Difference    int64 `json:"difference"`
}

type DamageReport struct {
	ID          uint               `gorm:"primaryKey" json:"id"`
	DamageNo    string             `gorm:"uniqueIndex" json:"damage_no"`
	StoreID     uint               `gorm:"index" json:"store_id"`
	Reason      string             `json:"reason"`
	EvidenceURL string             `json:"evidence_url"`
	Status      string             `gorm:"index" json:"status"`
	CreatedBy   uint               `json:"created_by"`
	ApprovedBy  *uint              `json:"approved_by"`
	CreatedAt   time.Time          `json:"created_at"`
	Items       []DamageReportItem `json:"items"`
}
type DamageReportItem struct {
	ID             uint  `gorm:"primaryKey" json:"id"`
	DamageReportID uint  `gorm:"index" json:"damage_report_id"`
	ProductID      uint  `json:"product_id"`
	BatchID        uint  `json:"batch_id"`
	Quantity       int64 `json:"quantity"`
}

type AuditLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ActorID    uint      `gorm:"index" json:"actor_id"`
	Action     string    `gorm:"index" json:"action"`
	EntityType string    `gorm:"index" json:"entity_type"`
	EntityID   uint      `gorm:"index" json:"entity_id"`
	Metadata   string    `gorm:"type:jsonb" json:"metadata"`
	PrevHash   string    `gorm:"size:64;index" json:"prev_hash"`
	Hash       string    `gorm:"size:64;index" json:"hash"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

type EmergencyStock struct {
	ID          uint                 `gorm:"primaryKey" json:"id"`
	EmergencyNo string               `gorm:"uniqueIndex" json:"emergency_no"`
	WarehouseID uint                 `gorm:"index" json:"warehouse_id"`
	StoreID     uint                 `gorm:"index" json:"store_id"`
	Reason      string               `json:"reason"`
	Status      string               `gorm:"index" json:"status"`
	CreatedBy   uint                 `json:"created_by"`
	VerifiedBy  *uint                `json:"verified_by"`
	CreatedAt   time.Time            `json:"created_at"`
	Items       []EmergencyStockItem `json:"items"`
}

type EmergencyStockItem struct {
	ID               uint  `gorm:"primaryKey" json:"id"`
	EmergencyStockID uint  `gorm:"index" json:"emergency_stock_id"`
	ProductID        uint  `json:"product_id"`
	BatchID          uint  `json:"batch_id"`
	Quantity         int64 `json:"quantity"`
}

type Sale struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	ExternalID  string     `gorm:"uniqueIndex" json:"external_id"`
	Source      string     `gorm:"index" json:"source"`
	StoreID     uint       `gorm:"index" json:"store_id"`
	InvoiceNo   string     `gorm:"index" json:"invoice_no"`
	TotalAmount int64      `json:"total_amount"`
	Status      string     `gorm:"index" json:"status"`
	SoldAt      time.Time  `gorm:"index" json:"sold_at"`
	CreatedAt   time.Time  `json:"created_at"`
	Items       []SaleItem `json:"items"`
}

type SaleItem struct {
	ID        uint  `gorm:"primaryKey" json:"id"`
	SaleID    uint  `gorm:"index" json:"sale_id"`
	ProductID uint  `json:"product_id"`
	BatchID   uint  `json:"batch_id"`
	Quantity  int64 `json:"quantity"`
	UnitPrice int64 `json:"unit_price"`
}

type WebhookEvent struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Provider   string    `gorm:"index:ux_webhook,unique" json:"provider"`
	ExternalID string    `gorm:"index:ux_webhook,unique" json:"external_id"`
	Payload    string    `gorm:"type:jsonb" json:"payload"`
	CreatedAt  time.Time `json:"created_at"`
}

type RefreshToken struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"index" json:"user_id"`
	TokenHash string     `gorm:"uniqueIndex" json:"-"`
	ExpiresAt time.Time  `gorm:"index" json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type Shift struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	CreatedAt time.Time `json:"created_at"`
}

type Attendance struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	UserID     uint       `gorm:"index" json:"user_id"`
	StoreID    uint       `gorm:"index" json:"store_id"`
	ShiftID    uint       `gorm:"index" json:"shift_id"`
	CheckInAt  time.Time  `gorm:"index" json:"check_in_at"`
	CheckOutAt *time.Time `json:"check_out_at"`
	Latitude   float64    `json:"latitude"`
	Longitude  float64    `json:"longitude"`
	Notes      string     `json:"notes"`
	CreatedAt  time.Time  `json:"created_at"`
}

type Notification struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	UserID     *uint      `gorm:"index" json:"user_id"`
	Role       string     `gorm:"index" json:"role"`
	Type       string     `gorm:"index" json:"type"`
	Title      string     `json:"title"`
	Message    string     `json:"message"`
	EntityType string     `json:"entity_type"`
	EntityID   uint       `json:"entity_id"`
	ReadAt     *time.Time `gorm:"index" json:"read_at"`
	CreatedAt  time.Time  `gorm:"index" json:"created_at"`
}

type TransferDiscrepancy struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	StockTransferID uint       `gorm:"uniqueIndex" json:"stock_transfer_id"`
	Status          string     `gorm:"index" json:"status"`
	Resolution      string     `json:"resolution"`
	Notes           string     `json:"notes"`
	ResolvedBy      *uint      `json:"resolved_by"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

// ApprovalPolicy mendefinisikan workflow approval reusable per tipe transaksi.
type ApprovalPolicy struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `json:"name"`
	EntityType  string         `gorm:"uniqueIndex" json:"entity_type"`
	Description string         `json:"description"`
	IsActive    bool           `gorm:"default:true;index" json:"is_active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	Steps       []ApprovalStep `json:"steps"`
}

type ApprovalStep struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	ApprovalPolicyID uint      `gorm:"index;uniqueIndex:ux_approval_step" json:"approval_policy_id"`
	StepOrder        int       `gorm:"uniqueIndex:ux_approval_step" json:"step_order"`
	Role             string    `gorm:"index" json:"role"`
	Name             string    `json:"name"`
	CreatedAt        time.Time `json:"created_at"`
}

type ApprovalRequest struct {
	ID               uint             `gorm:"primaryKey" json:"id"`
	ApprovalNo       string           `gorm:"uniqueIndex" json:"approval_no"`
	ApprovalPolicyID uint             `gorm:"index" json:"approval_policy_id"`
	EntityType       string           `gorm:"index" json:"entity_type"`
	EntityID         uint             `gorm:"index" json:"entity_id"`
	Title            string           `json:"title"`
	Amount           int64            `json:"amount"`
	Status           string           `gorm:"index" json:"status"`
	CurrentStep      int              `json:"current_step"`
	RequestedBy      uint             `gorm:"index" json:"requested_by"`
	CreatedAt        time.Time        `gorm:"index" json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
	Actions          []ApprovalAction `json:"actions"`
}

type ApprovalAction struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	ApprovalRequestID uint      `gorm:"index" json:"approval_request_id"`
	StepOrder         int       `json:"step_order"`
	Role              string    `json:"role"`
	ActorID           uint      `gorm:"index" json:"actor_id"`
	Action            string    `gorm:"index" json:"action"`
	Notes             string    `json:"notes"`
	CreatedAt         time.Time `gorm:"index" json:"created_at"`
}

// WorkActivity mencatat aktivitas operasional selama shift aktif.
type WorkActivity struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	AttendanceID uint      `gorm:"index" json:"attendance_id"`
	UserID       uint      `gorm:"index" json:"user_id"`
	StoreID      uint      `gorm:"index" json:"store_id"`
	Type         string    `gorm:"index" json:"type"`
	EntityType   string    `gorm:"index" json:"entity_type"`
	EntityID     uint      `gorm:"index" json:"entity_id"`
	Points       int       `gorm:"default:1" json:"points"`
	Notes        string    `json:"notes"`
	CreatedAt    time.Time `gorm:"index" json:"created_at"`
}

type IdempotencyRecord struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	UserID         uint      `gorm:"uniqueIndex:ux_idempotency_user_key" json:"user_id"`
	IdempotencyKey string    `gorm:"uniqueIndex:ux_idempotency_user_key" json:"idempotency_key"`
	RequestHash    string    `gorm:"size:64" json:"request_hash"`
	Method         string    `json:"method"`
	Path           string    `json:"path"`
	StatusCode     int       `json:"status_code"`
	ContentType    string    `json:"content_type"`
	ResponseBody   string    `gorm:"type:text" json:"response_body"`
	ExpiresAt      time.Time `gorm:"index" json:"expires_at"`
	CreatedAt      time.Time `json:"created_at"`
}

type OutboxEvent struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Topic       string     `gorm:"index" json:"topic"`
	Payload     string     `gorm:"type:jsonb" json:"payload"`
	Status      string     `gorm:"index;default:PENDING" json:"status"`
	Attempts    int        `json:"attempts"`
	LastError   string     `json:"last_error"`
	NextRetryAt *time.Time `gorm:"index" json:"next_retry_at"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `gorm:"index" json:"created_at"`
}

type WebhookEndpoint struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Secret    string    `json:"-"`
	IsActive  bool      `gorm:"default:true;index" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WebhookDelivery struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	EndpointID   uint       `gorm:"index" json:"endpoint_id"`
	OutboxID     uint       `gorm:"index" json:"outbox_id"`
	EventType    string     `gorm:"index" json:"event_type"`
	Payload      string     `gorm:"type:jsonb" json:"payload"`
	Status       string     `gorm:"index;default:PENDING" json:"status"`
	Attempts     int        `json:"attempts"`
	LastError    string     `json:"last_error"`
	ResponseCode int        `json:"response_code"`
	DeliveredAt  *time.Time `json:"delivered_at"`
	NextRetryAt  *time.Time `gorm:"index" json:"next_retry_at"`
	CreatedAt    time.Time  `gorm:"index" json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type WebhookSubscription struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	EndpointID uint      `gorm:"index;uniqueIndex:ux_webhook_subscription" json:"endpoint_id"`
	EventType  string    `gorm:"index;uniqueIndex:ux_webhook_subscription" json:"event_type"`
	CreatedAt  time.Time `json:"created_at"`
}

type InventorySnapshot struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	SnapshotDate string    `gorm:"index;uniqueIndex:ux_inventory_snapshot" json:"snapshot_date"`
	LocationType string    `gorm:"uniqueIndex:ux_inventory_snapshot" json:"location_type"`
	LocationID   uint      `gorm:"uniqueIndex:ux_inventory_snapshot" json:"location_id"`
	ProductID    uint      `gorm:"uniqueIndex:ux_inventory_snapshot" json:"product_id"`
	BatchID      uint      `gorm:"uniqueIndex:ux_inventory_snapshot" json:"batch_id"`
	Quantity     int64     `json:"quantity"`
	CreatedAt    time.Time `json:"created_at"`
}

type ReconciliationRun struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	RunType         string     `gorm:"index" json:"run_type"`
	Status          string     `gorm:"index" json:"status"`
	CheckedRows     int64      `json:"checked_rows"`
	DiscrepancyRows int64      `json:"discrepancy_rows"`
	StartedAt       time.Time  `gorm:"index" json:"started_at"`
	FinishedAt      *time.Time `json:"finished_at"`
	ErrorMessage    string     `json:"error_message"`
}

type ReconciliationIssue struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	RunID          uint      `gorm:"index" json:"run_id"`
	LocationType   string    `gorm:"index" json:"location_type"`
	LocationID     uint      `gorm:"index" json:"location_id"`
	ProductID      uint      `gorm:"index" json:"product_id"`
	BatchID        uint      `gorm:"index" json:"batch_id"`
	CurrentStock   int64     `json:"current_stock"`
	LedgerExpected int64     `json:"ledger_expected"`
	Difference     int64     `json:"difference"`
	CreatedAt      time.Time `json:"created_at"`
}

type AuditIntegrityRun struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Status       string     `gorm:"index" json:"status"`
	CheckedRows  int64      `json:"checked_rows"`
	InvalidRows  int64      `json:"invalid_rows"`
	StartedAt    time.Time  `gorm:"index" json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	ErrorMessage string     `json:"error_message"`
}
