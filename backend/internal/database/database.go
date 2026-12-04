package database

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/config"
)

func Connect(cfg config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta", cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{}, &Role{}, &Permission{}, &RolePermission{}, &Warehouse{}, &Store{}, &Supplier{}, &Product{}, &ProductUnit{}, &ProductBatch{},
		&InventoryStock{}, &InventoryMovement{}, &SupplierReceiving{}, &SupplierReceivingItem{},
		&StockRequest{}, &StockRequestItem{}, &StockTransfer{}, &StockTransferItem{},
		&StockAdjustment{}, &StockAdjustmentItem{}, &StockOpname{}, &StockOpnameItem{},
		&DamageReport{}, &DamageReportItem{}, &AuditLog{},
		&EmergencyStock{}, &EmergencyStockItem{}, &Sale{}, &SaleItem{}, &WebhookEvent{},
		&RefreshToken{}, &Shift{}, &Attendance{}, &Notification{}, &TransferDiscrepancy{},
		&ApprovalPolicy{}, &ApprovalStep{}, &ApprovalRequest{}, &ApprovalAction{}, &WorkActivity{},
		&IdempotencyRecord{}, &OutboxEvent{}, &WebhookEndpoint{}, &WebhookSubscription{}, &WebhookDelivery{},
		&InventorySnapshot{}, &ReconciliationRun{}, &ReconciliationIssue{}, &AuditIntegrityRun{},
	)
}
