package emergency

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/approval"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"stock-distribution/backend/internal/inventory"
	"stock-distribution/backend/internal/realtime"
	"time"
)

type Handler struct {
	db       *gorm.DB
	inv      *inventory.Service
	notifier *realtime.Notifier
}

func NewHandler(db *gorm.DB, inv *inventory.Service, notifier *realtime.Notifier) *Handler {
	return &Handler{db: db, inv: inv, notifier: notifier}
}

type createRequest struct {
	WarehouseID uint   `json:"warehouse_id" binding:"required"`
	StoreID     uint   `json:"store_id" binding:"required"`
	Reason      string `json:"reason" binding:"required"`
	Items       []struct {
		ProductID uint  `json:"product_id" binding:"required"`
		Quantity  int64 `json:"quantity" binding:"required,gt=0"`
	} `json:"items" binding:"required,min=1"`
}

func (h *Handler) List(c *gin.Context) {
	var rows []database.EmergencyStock
	h.db.Preload("Items").Order("id desc").Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) Create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	uid := c.GetUint("user_id")
	row := database.EmergencyStock{EmergencyNo: fmt.Sprintf("EMG-%d", time.Now().UnixMilli()), WarehouseID: req.WarehouseID, StoreID: req.StoreID, Reason: req.Reason, Status: "PENDING_VERIFICATION", CreatedBy: uid}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		for _, it := range req.Items {
			allocs, err := h.inv.AllocateFEFO(tx, "WAREHOUSE", req.WarehouseID, it.ProductID, it.Quantity)
			if err != nil {
				return err
			}
			for _, a := range allocs {
				i := database.EmergencyStockItem{EmergencyStockID: row.ID, ProductID: it.ProductID, BatchID: a.BatchID, Quantity: a.Quantity}
				if err := tx.Create(&i).Error; err != nil {
					return err
				}
				if err := h.inv.ChangeStock(tx, "WAREHOUSE", req.WarehouseID, it.ProductID, a.BatchID, -a.Quantity, "EMERGENCY_OUT", "emergency_stock", row.ID, uid); err != nil {
					return err
				}
				if err := h.inv.ChangeStock(tx, "STORE", req.StoreID, it.ProductID, a.BatchID, a.Quantity, "EMERGENCY_IN", "emergency_stock", row.ID, uid); err != nil {
					return err
				}
				row.Items = append(row.Items, i)
			}
		}
		if _, err := approval.CreateForEntity(tx, "EMERGENCY_STOCK", row.ID, "Emergency Stock "+row.EmergencyNo, 0, uid); err != nil {
			return err
		}
		return audit.Write(tx, uid, "EMERGENCY_STOCK_CREATED", "emergency_stock", row.ID, map[string]any{"emergency_no": row.EmergencyNo, "store_id": row.StoreID, "approval_engine": true})
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	h.notifier.Publish("emergency.created", row)
	httpx.Created(c, row)
}
func (h *Handler) Verify(c *gin.Context) {
	uid := c.GetUint("user_id")
	var row database.EmergencyStock
	if err := h.db.Preload("Items").First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "emergency stock tidak ditemukan")
		return
	}
	if row.Status != "PENDING_VERIFICATION" {
		httpx.Error(c, 409, "status bukan PENDING_VERIFICATION")
		return
	}
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&row).Updates(map[string]any{"status": "VERIFIED", "verified_by": uid}).Error; err != nil {
			return err
		}
		return audit.Write(tx, uid, "EMERGENCY_STOCK_VERIFIED", "emergency_stock", row.ID, nil)
	}); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	row.Status = "VERIFIED"
	row.VerifiedBy = &uid
	h.notifier.Publish("emergency.verified", row)
	httpx.OK(c, row)
}
func (h *Handler) Reject(c *gin.Context) {
	uid := c.GetUint("user_id")
	var row database.EmergencyStock
	if err := h.db.Preload("Items").First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "emergency stock tidak ditemukan")
		return
	}
	if row.Status != "PENDING_VERIFICATION" {
		httpx.Error(c, 409, "status bukan PENDING_VERIFICATION")
		return
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		for _, it := range row.Items {
			if err := h.inv.ChangeStock(tx, "STORE", row.StoreID, it.ProductID, it.BatchID, -it.Quantity, "EMERGENCY_REJECT_OUT", "emergency_stock", row.ID, uid); err != nil {
				return fmt.Errorf("stok store sudah terpakai, reject tidak dapat dibalik: %w", err)
			}
			if err := h.inv.ChangeStock(tx, "WAREHOUSE", row.WarehouseID, it.ProductID, it.BatchID, it.Quantity, "EMERGENCY_REJECT_IN", "emergency_stock", row.ID, uid); err != nil {
				return err
			}
		}
		if err := tx.Model(&row).Updates(map[string]any{"status": "REJECTED", "verified_by": uid}).Error; err != nil {
			return err
		}
		return audit.Write(tx, uid, "EMERGENCY_STOCK_REJECTED", "emergency_stock", row.ID, nil)
	})
	if err != nil {
		httpx.Error(c, 409, err.Error())
		return
	}
	row.Status = "REJECTED"
	row.VerifiedBy = &uid
	h.notifier.Publish("emergency.rejected", row)
	httpx.OK(c, row)
}
