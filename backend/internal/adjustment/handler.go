package adjustment

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/approval"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"stock-distribution/backend/internal/inventory"
	"time"
)

type Handler struct {
	db  *gorm.DB
	inv *inventory.Service
}

func NewHandler(db *gorm.DB, inv *inventory.Service) *Handler { return &Handler{db: db, inv: inv} }

type CreateRequest struct {
	LocationType string `json:"location_type" binding:"required,oneof=WAREHOUSE STORE"`
	LocationID   uint   `json:"location_id" binding:"required"`
	Reason       string `json:"reason" binding:"required"`
	Items        []struct {
		ProductID     uint  `json:"product_id" binding:"required"`
		BatchID       uint  `json:"batch_id" binding:"required"`
		QuantityDelta int64 `json:"quantity_delta" binding:"required"`
	} `json:"items" binding:"required,min=1"`
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	uid := c.GetUint("user_id")
	row := database.StockAdjustment{AdjustmentNo: fmt.Sprintf("ADJ-%d", time.Now().UnixMilli()), LocationType: req.LocationType, LocationID: req.LocationID, Reason: req.Reason, Status: "PENDING_APPROVAL", CreatedBy: uid}
	for _, it := range req.Items {
		row.Items = append(row.Items, database.StockAdjustmentItem{ProductID: it.ProductID, BatchID: it.BatchID, QuantityDelta: it.QuantityDelta})
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if _, err := approval.CreateForEntity(tx, "STOCK_ADJUSTMENT", row.ID, "Stock Adjustment "+row.AdjustmentNo, 0, uid); err != nil {
			return err
		}
		return audit.Write(tx, uid, "ADJUSTMENT_REQUESTED", "stock_adjustment", row.ID, map[string]any{"adjustment_no": row.AdjustmentNo, "approval_engine": true})
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, row)
}
func (h *Handler) List(c *gin.Context) {
	var rows []database.StockAdjustment
	h.db.Preload("Items").Order("id desc").Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) Approve(c *gin.Context) {
	uid := c.GetUint("user_id")
	var row database.StockAdjustment
	if err := h.db.Preload("Items").First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "adjustment tidak ditemukan")
		return
	}
	if row.Status != "PENDING_APPROVAL" {
		httpx.Error(c, 409, "status adjustment tidak valid")
		return
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		for _, it := range row.Items {
			mtype := "ADJUSTMENT_PLUS"
			if it.QuantityDelta < 0 {
				mtype = "ADJUSTMENT_MINUS"
			}
			if err := h.inv.ChangeStock(tx, row.LocationType, row.LocationID, it.ProductID, it.BatchID, it.QuantityDelta, mtype, "stock_adjustment", row.ID, uid); err != nil {
				return err
			}
		}
		if err := tx.Model(&row).Updates(map[string]any{"status": "COMPLETED", "approved_by": uid}).Error; err != nil {
			return err
		}
		return audit.Write(tx, uid, "ADJUSTMENT_APPROVED", "stock_adjustment", row.ID, map[string]any{"adjustment_no": row.AdjustmentNo})
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	row.Status = "COMPLETED"
	row.ApprovedBy = &uid
	httpx.OK(c, row)
}
func (h *Handler) Reject(c *gin.Context) {
	uid := c.GetUint("user_id")
	var row database.StockAdjustment
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "adjustment tidak ditemukan")
		return
	}
	if row.Status != "PENDING_APPROVAL" {
		httpx.Error(c, 409, "status adjustment tidak valid")
		return
	}
	h.db.Model(&row).Update("status", "REJECTED")
	_ = audit.Write(h.db, uid, "ADJUSTMENT_REJECTED", "stock_adjustment", row.ID, nil)
	row.Status = "REJECTED"
	httpx.OK(c, row)
}
