package discrepancy

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"strconv"
	"time"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }
func (h *Handler) List(c *gin.Context) {
	var rows []database.TransferDiscrepancy
	h.db.Order("created_at desc").Find(&rows)
	httpx.OK(c, rows)
}

type resolveReq struct {
	Resolution string `json:"resolution" binding:"required,oneof=ACCEPT_RECEIVED INVESTIGATED CLOSED"`
	Notes      string `json:"notes"`
}

func (h *Handler) Resolve(c *gin.Context) {
	id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	uid := c.GetUint("user_id")
	var req resolveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	var d database.TransferDiscrepancy
	if err := h.db.First(&d, uint(id64)).Error; err != nil {
		httpx.Error(c, 404, "discrepancy tidak ditemukan")
		return
	}
	if d.Status == "RESOLVED" {
		httpx.Error(c, 409, "discrepancy sudah resolved")
		return
	}
	now := time.Now()
	err := h.db.Transaction(func(tx *gorm.DB) error {
		d.Status = "RESOLVED"
		d.Resolution = req.Resolution
		d.Notes = req.Notes
		d.ResolvedBy = &uid
		d.ResolvedAt = &now
		if err := tx.Save(&d).Error; err != nil {
			return err
		}
		if err := tx.Model(&database.StockTransfer{}).Where("id=?", d.StockTransferID).Update("status", "RECEIVED").Error; err != nil {
			return err
		}
		return audit.Write(tx, uid, "TRANSFER_DISCREPANCY_RESOLVED", "transfer_discrepancy", d.ID, map[string]any{"resolution": req.Resolution})
	})
	if err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.OK(c, d)
}
