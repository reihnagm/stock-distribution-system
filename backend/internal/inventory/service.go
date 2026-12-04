package inventory

import (
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/outbox"
)

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

type Allocation struct {
	BatchID  uint  `json:"batch_id"`
	Quantity int64 `json:"quantity"`
}

func (s *Service) ChangeStock(tx *gorm.DB, locationType string, locationID, productID, batchID uint, delta int64, movementType, refType string, refID, actorID uint) error {
	var stock database.InventoryStock
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("location_type=? AND location_id=? AND product_id=? AND batch_id=?", locationType, locationID, productID, batchID).First(&stock).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		stock = database.InventoryStock{LocationType: locationType, LocationID: locationID, ProductID: productID, BatchID: batchID, Quantity: 0}
		if err := tx.Create(&stock).Error; err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	before := stock.Quantity
	after := before + delta
	if after < 0 {
		return errors.New("stock tidak mencukupi")
	}
	if err := tx.Model(&stock).Update("quantity", after).Error; err != nil {
		return err
	}
	mv := database.InventoryMovement{LocationType: locationType, LocationID: locationID, ProductID: productID, BatchID: batchID, MovementType: movementType, Quantity: delta, BeforeStock: before, AfterStock: after, ReferenceType: refType, ReferenceID: refID, CreatedBy: actorID}
	if err := tx.Create(&mv).Error; err != nil {
		return err
	}
	return outbox.Add(tx, "stock.updated", map[string]any{"movement_id": mv.ID, "location_type": locationType, "location_id": locationID, "product_id": productID, "batch_id": batchID, "delta": delta, "before_stock": before, "after_stock": after, "movement_type": movementType, "reference_type": refType, "reference_id": refID})
}

// AllocateFEFO memilih batch yang expired paling dekat terlebih dahulu.
// Batch tanpa expiry diletakkan paling akhir.
func (s *Service) AllocateFEFO(tx *gorm.DB, locationType string, locationID, productID uint, qty int64) ([]Allocation, error) {
	var rows []struct {
		BatchID  uint
		Quantity int64
	}
	err := tx.Table("inventory_stocks s").
		Select("s.batch_id, s.quantity").
		Joins("LEFT JOIN product_batches b ON b.id = s.batch_id").
		Where("s.location_type=? AND s.location_id=? AND s.product_id=? AND s.quantity > 0", locationType, locationID, productID).
		Order("CASE WHEN b.expired_at IS NULL THEN 1 ELSE 0 END, b.expired_at ASC, s.batch_id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	remaining := qty
	out := make([]Allocation, 0)
	for _, r := range rows {
		if remaining <= 0 {
			break
		}
		take := r.Quantity
		if take > remaining {
			take = remaining
		}
		out = append(out, Allocation{BatchID: r.BatchID, Quantity: take})
		remaining -= take
	}
	if remaining > 0 {
		return nil, errors.New("stock FEFO tidak mencukupi")
	}
	return out, nil
}
