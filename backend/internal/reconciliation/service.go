package reconciliation

import (
	"fmt"
	"time"

	"gorm.io/gorm"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
)

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

// RunInventory compares the materialized current-stock table against the immutable movement ledger.
// This is a detector, not an automatic fixer: discrepancies are stored for explicit review.
func (s *Service) RunInventory() (*database.ReconciliationRun, error) {
	run := &database.ReconciliationRun{RunType: "INVENTORY_LEDGER", Status: "RUNNING", StartedAt: time.Now()}
	if err := s.db.Create(run).Error; err != nil {
		return nil, err
	}

	type row struct {
		LocationType                   string
		LocationID, ProductID, BatchID uint
		CurrentStock, LedgerExpected   int64
	}
	var rows []row
	err := s.db.Raw(`
SELECT s.location_type, s.location_id, s.product_id, s.batch_id,
       s.quantity AS current_stock,
       COALESCE(m.ledger_expected,0) AS ledger_expected
FROM inventory_stocks s
LEFT JOIN (
  SELECT location_type, location_id, product_id, batch_id, SUM(quantity) AS ledger_expected
  FROM inventory_movements
  GROUP BY location_type, location_id, product_id, batch_id
) m ON m.location_type=s.location_type AND m.location_id=s.location_id
   AND m.product_id=s.product_id AND m.batch_id=s.batch_id
UNION ALL
SELECT m.location_type, m.location_id, m.product_id, m.batch_id,
       0 AS current_stock, m.ledger_expected
FROM (
  SELECT location_type, location_id, product_id, batch_id, SUM(quantity) AS ledger_expected
  FROM inventory_movements
  GROUP BY location_type, location_id, product_id, batch_id
) m
LEFT JOIN inventory_stocks s ON s.location_type=m.location_type AND s.location_id=m.location_id
   AND s.product_id=m.product_id AND s.batch_id=m.batch_id
WHERE s.id IS NULL`).Scan(&rows).Error
	if err != nil {
		return s.fail(run, err)
	}

	var bad int64
	for _, r := range rows {
		if r.CurrentStock == r.LedgerExpected {
			continue
		}
		bad++
		issue := database.ReconciliationIssue{RunID: run.ID, LocationType: r.LocationType, LocationID: r.LocationID, ProductID: r.ProductID, BatchID: r.BatchID, CurrentStock: r.CurrentStock, LedgerExpected: r.LedgerExpected, Difference: r.CurrentStock - r.LedgerExpected}
		if err := s.db.Create(&issue).Error; err != nil {
			return s.fail(run, err)
		}
	}
	now := time.Now()
	run.Status = "COMPLETED"
	run.CheckedRows = int64(len(rows))
	run.DiscrepancyRows = bad
	run.FinishedAt = &now
	if err := s.db.Save(run).Error; err != nil {
		return nil, err
	}
	return run, nil
}

func (s *Service) SnapshotToday() (int64, error) {
	day := time.Now().In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
	var rows []database.InventoryStock
	if err := s.db.Find(&rows).Error; err != nil {
		return 0, err
	}
	var count int64
	for _, r := range rows {
		snap := database.InventorySnapshot{SnapshotDate: day, LocationType: r.LocationType, LocationID: r.LocationID, ProductID: r.ProductID, BatchID: r.BatchID, Quantity: r.Quantity}
		res := s.db.Where("snapshot_date=? AND location_type=? AND location_id=? AND product_id=? AND batch_id=?", day, r.LocationType, r.LocationID, r.ProductID, r.BatchID).Assign(database.InventorySnapshot{Quantity: r.Quantity}).FirstOrCreate(&snap)
		if res.Error != nil {
			return count, res.Error
		}
		count++
	}
	return count, nil
}

func (s *Service) RunAuditIntegrity() (*database.AuditIntegrityRun, error) {
	run := &database.AuditIntegrityRun{Status: "RUNNING", StartedAt: time.Now()}
	if err := s.db.Create(run).Error; err != nil {
		return nil, err
	}
	var rows []database.AuditLog
	if err := s.db.Order("id asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	var invalid int64
	prev := ""
	for _, row := range rows {
		// Legacy rows from <=v10 may not have hashes; report them so operators can distinguish old data from verified chain data.
		if row.Hash == "" || row.PrevHash != prev || row.Hash != audit.CalculateHash(row.PrevHash, row.ActorID, row.Action, row.EntityType, row.EntityID, row.Metadata, row.CreatedAt) {
			invalid++
		}
		if row.Hash != "" {
			prev = row.Hash
		}
	}
	now := time.Now()
	run.Status = "COMPLETED"
	run.CheckedRows = int64(len(rows))
	run.InvalidRows = invalid
	run.FinishedAt = &now
	if err := s.db.Save(run).Error; err != nil {
		return nil, err
	}
	return run, nil
}

func (s *Service) fail(run *database.ReconciliationRun, err error) (*database.ReconciliationRun, error) {
	now := time.Now()
	run.Status = "FAILED"
	run.ErrorMessage = err.Error()
	run.FinishedAt = &now
	_ = s.db.Save(run).Error
	return run, fmt.Errorf("reconciliation: %w", err)
}
