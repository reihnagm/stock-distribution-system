package approval

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/inventory"
	"stock-distribution/backend/internal/notification"
)

// CreateForEntity creates the reusable approval workflow inside the caller's DB transaction.
func CreateForEntity(tx *gorm.DB, entityType string, entityID uint, title string, amount int64, requestedBy uint) (*database.ApprovalRequest, error) {
	var policy database.ApprovalPolicy
	if err := tx.Preload("Steps", func(q *gorm.DB) *gorm.DB { return q.Order("step_order asc") }).Where("entity_type=? AND is_active=true", entityType).First(&policy).Error; err != nil {
		return nil, fmt.Errorf("approval policy %s: %w", entityType, err)
	}
	if len(policy.Steps) == 0 {
		return nil, fmt.Errorf("approval policy %s belum memiliki step", entityType)
	}
	var existing database.ApprovalRequest
	err := tx.Where("entity_type=? AND entity_id=? AND status='PENDING'", entityType, entityID).First(&existing).Error
	if err == nil {
		return nil, errors.New("entity masih memiliki approval aktif")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	row := database.ApprovalRequest{
		ApprovalNo: fmt.Sprintf("APR-%d", time.Now().UnixNano()), ApprovalPolicyID: policy.ID,
		EntityType: entityType, EntityID: entityID, Title: title, Amount: amount,
		Status: "PENDING", CurrentStep: 1, RequestedBy: requestedBy,
	}
	if err := tx.Create(&row).Error; err != nil {
		return nil, err
	}
	if err := notification.Create(tx, policy.Steps[0].Role, "APPROVAL", "Approval baru", row.Title, "approval_request", row.ID); err != nil {
		return nil, err
	}
	if err := audit.Write(tx, requestedBy, "APPROVAL_REQUESTED", "approval_request", row.ID, map[string]any{"entity_type": entityType, "entity_id": entityID}); err != nil {
		return nil, err
	}
	return &row, nil
}

// ApplyEntityDecision synchronizes the generic approval result back to the business entity.
// It is called in the same transaction that finishes/rejects the approval request.
func ApplyEntityDecision(tx *gorm.DB, inv *inventory.Service, req database.ApprovalRequest, actor uint, approved bool) error {
	switch req.EntityType {
	case "STOCK_ADJUSTMENT":
		var row database.StockAdjustment
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&row, req.EntityID).Error; err != nil {
			return err
		}
		if row.Status != "PENDING_APPROVAL" {
			return fmt.Errorf("adjustment status %s tidak dapat diproses", row.Status)
		}
		if !approved {
			return tx.Model(&row).Update("status", "REJECTED").Error
		}
		for _, it := range row.Items {
			typ := "ADJUSTMENT_PLUS"
			if it.QuantityDelta < 0 {
				typ = "ADJUSTMENT_MINUS"
			}
			if err := inv.ChangeStock(tx, row.LocationType, row.LocationID, it.ProductID, it.BatchID, it.QuantityDelta, typ, "stock_adjustment", row.ID, actor); err != nil {
				return err
			}
		}
		return tx.Model(&row).Updates(map[string]any{"status": "COMPLETED", "approved_by": actor}).Error

	case "DAMAGE_REPORT":
		var row database.DamageReport
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&row, req.EntityID).Error; err != nil {
			return err
		}
		if row.Status != "PENDING_APPROVAL" {
			return fmt.Errorf("damage status %s tidak dapat diproses", row.Status)
		}
		if !approved {
			return tx.Model(&row).Update("status", "REJECTED").Error
		}
		for _, it := range row.Items {
			if err := inv.ChangeStock(tx, "STORE", row.StoreID, it.ProductID, it.BatchID, -it.Quantity, "DAMAGE", "damage_report", row.ID, actor); err != nil {
				return err
			}
		}
		return tx.Model(&row).Updates(map[string]any{"status": "COMPLETED", "approved_by": actor}).Error

	case "EMERGENCY_STOCK":
		var row database.EmergencyStock
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&row, req.EntityID).Error; err != nil {
			return err
		}
		if row.Status != "PENDING_VERIFICATION" {
			return fmt.Errorf("emergency status %s tidak dapat diproses", row.Status)
		}
		if approved {
			return tx.Model(&row).Updates(map[string]any{"status": "VERIFIED", "verified_by": actor}).Error
		}
		for _, it := range row.Items {
			if err := inv.ChangeStock(tx, "STORE", row.StoreID, it.ProductID, it.BatchID, -it.Quantity, "EMERGENCY_REJECT_OUT", "emergency_stock", row.ID, actor); err != nil {
				return fmt.Errorf("stok store sudah terpakai, rollback gagal: %w", err)
			}
			if err := inv.ChangeStock(tx, "WAREHOUSE", row.WarehouseID, it.ProductID, it.BatchID, it.Quantity, "EMERGENCY_REJECT_IN", "emergency_stock", row.ID, actor); err != nil {
				return err
			}
		}
		return tx.Model(&row).Updates(map[string]any{"status": "REJECTED", "verified_by": actor}).Error
	}
	return nil
}
