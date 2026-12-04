package damage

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
	StoreID     uint   `json:"store_id" binding:"required"`
	Reason      string `json:"reason" binding:"required"`
	EvidenceURL string `json:"evidence_url"`
	Items       []struct {
		ProductID uint  `json:"product_id" binding:"required"`
		BatchID   uint  `json:"batch_id" binding:"required"`
		Quantity  int64 `json:"quantity" binding:"required,gt=0"`
	} `json:"items" binding:"required,min=1"`
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	uid := c.GetUint("user_id")
	row := database.DamageReport{DamageNo: fmt.Sprintf("DMG-%d", time.Now().UnixMilli()), StoreID: req.StoreID, Reason: req.Reason, EvidenceURL: req.EvidenceURL, Status: "PENDING_APPROVAL", CreatedBy: uid}
	for _, it := range req.Items {
		row.Items = append(row.Items, database.DamageReportItem{ProductID: it.ProductID, BatchID: it.BatchID, Quantity: it.Quantity})
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if _, err := approval.CreateForEntity(tx, "DAMAGE_REPORT", row.ID, "Damage Report "+row.DamageNo, 0, uid); err != nil {
			return err
		}
		return audit.Write(tx, uid, "DAMAGE_REPORTED", "damage_report", row.ID, map[string]any{"damage_no": row.DamageNo, "approval_engine": true})
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, row)
}
func (h *Handler) List(c *gin.Context) {
	var rows []database.DamageReport
	h.db.Preload("Items").Order("id desc").Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) Approve(c *gin.Context) {
	uid := c.GetUint("user_id")
	var row database.DamageReport
	if err := h.db.Preload("Items").First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "damage report tidak ditemukan")
		return
	}
	if row.Status != "PENDING_APPROVAL" {
		httpx.Error(c, 409, "status damage tidak valid")
		return
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		for _, it := range row.Items {
			if err := h.inv.ChangeStock(tx, "STORE", row.StoreID, it.ProductID, it.BatchID, -it.Quantity, "DAMAGE", "damage_report", row.ID, uid); err != nil {
				return err
			}
		}
		if err := tx.Model(&row).Updates(map[string]any{"status": "COMPLETED", "approved_by": uid}).Error; err != nil {
			return err
		}
		return audit.Write(tx, uid, "DAMAGE_APPROVED", "damage_report", row.ID, nil)
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	row.Status = "COMPLETED"
	row.ApprovedBy = &uid
	httpx.OK(c, row)
}
