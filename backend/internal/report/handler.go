package report

import (
	"encoding/csv"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"strconv"
	"time"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }
func (h *Handler) Movement(c *gin.Context) {
	type Row struct {
		MovementType string `json:"movement_type"`
		Quantity     int64  `json:"quantity"`
		Transactions int64  `json:"transactions"`
	}
	var rows []Row
	q := h.db.Table("inventory_movements").Select("movement_type, COALESCE(SUM(quantity),0) AS quantity, COUNT(*) AS transactions").Group("movement_type").Order("movement_type")
	if v := c.Query("from"); v != "" {
		q = q.Where("created_at >= ?", v)
	}
	if v := c.Query("to"); v != "" {
		q = q.Where("created_at < (?::date + interval '1 day')", v)
	}
	q.Scan(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) Stock(c *gin.Context) {
	type Row struct {
		LocationType string `json:"location_type"`
		LocationID   uint   `json:"location_id"`
		ProductID    uint   `json:"product_id"`
		Quantity     int64  `json:"quantity"`
	}
	var rows []Row
	h.db.Table("inventory_stocks").Select("location_type, location_id, product_id, SUM(quantity) AS quantity").Group("location_type,location_id,product_id").Order("location_type,location_id,product_id").Scan(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) Expiring(c *gin.Context) {
	type Row struct {
		BatchID   uint   `json:"batch_id"`
		ProductID uint   `json:"product_id"`
		BatchNo   string `json:"batch_no"`
		ExpiredAt string `json:"expired_at"`
		Quantity  int64  `json:"quantity"`
	}
	var rows []Row
	h.db.Table("inventory_stocks s").Select("s.batch_id,s.product_id,b.batch_no,b.expired_at, SUM(s.quantity) quantity").Joins("JOIN product_batches b ON b.id=s.batch_id").Where("b.expired_at IS NOT NULL AND b.expired_at <= NOW() + interval '90 day' AND s.quantity > 0").Group("s.batch_id,s.product_id,b.batch_no,b.expired_at").Order("b.expired_at ASC").Scan(&rows)
	httpx.OK(c, rows)
}

func (h *Handler) MovementCSV(c *gin.Context) {
	var rows []database.InventoryMovement
	q := h.db.Order("created_at desc")
	if v := c.Query("location_type"); v != "" {
		q = q.Where("location_type=?", v)
	}
	if v := c.Query("location_id"); v != "" {
		q = q.Where("location_id=?", v)
	}
	if v := c.Query("from"); v != "" {
		q = q.Where("created_at >= ?", v)
	}
	if v := c.Query("to"); v != "" {
		q = q.Where("created_at < (?::date + interval '1 day')", v)
	}
	q.Limit(10000).Find(&rows)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=stock-movements.csv")
	w := csv.NewWriter(c.Writer)
	defer w.Flush()
	_ = w.Write([]string{"id", "created_at", "location_type", "location_id", "product_id", "batch_id", "movement_type", "quantity", "before", "after", "reference_type", "reference_id"})
	for _, r := range rows {
		_ = w.Write([]string{strconv.FormatUint(uint64(r.ID), 10), r.CreatedAt.Format(time.RFC3339), r.LocationType, strconv.FormatUint(uint64(r.LocationID), 10), strconv.FormatUint(uint64(r.ProductID), 10), strconv.FormatUint(uint64(r.BatchID), 10), r.MovementType, strconv.FormatInt(r.Quantity, 10), strconv.FormatInt(r.BeforeStock, 10), strconv.FormatInt(r.AfterStock, 10), r.ReferenceType, strconv.FormatUint(uint64(r.ReferenceID), 10)})
	}
}
