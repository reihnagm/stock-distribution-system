package receiving

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

type CreateRequest struct {
	SupplierID  uint   `json:"supplier_id" binding:"required"`
	WarehouseID uint   `json:"warehouse_id" binding:"required"`
	PONumber    string `json:"po_number"`
	DONumber    string `json:"do_number"`
	Items       []struct {
		ProductID uint       `json:"product_id" binding:"required"`
		Quantity  int64      `json:"quantity" binding:"required,gt=0"`
		UnitID    uint       `json:"unit_id"`
		BatchNo   string     `json:"batch_no" binding:"required"`
		ExpiredAt *time.Time `json:"expired_at"`
	} `json:"items" binding:"required,min=1"`
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	uid := c.GetUint("user_id")
	rec := database.SupplierReceiving{ReceivingNo: fmt.Sprintf("RCV-%d", time.Now().UnixMilli()), SupplierID: req.SupplierID, WarehouseID: req.WarehouseID, PONumber: req.PONumber, DONumber: req.DONumber, Status: "RECEIVED", ReceivedBy: uid}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&rec).Error; err != nil {
			return err
		}
		for _, it := range req.Items {
			var batch database.ProductBatch
			err := tx.Where("product_id=? AND batch_no=?", it.ProductID, it.BatchNo).First(&batch).Error
			if err == gorm.ErrRecordNotFound {
				batch = database.ProductBatch{ProductID: it.ProductID, BatchNo: it.BatchNo, ExpiredAt: it.ExpiredAt}
				if err := tx.Create(&batch).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			}
			baseQty := it.Quantity
			if it.UnitID != 0 {
				var unit database.ProductUnit
				if err := tx.Where("id=? AND product_id=?", it.UnitID, it.ProductID).First(&unit).Error; err != nil {
					return fmt.Errorf("unit product tidak valid: %w", err)
				}
				baseQty = it.Quantity * unit.Multiplier
			}
			row := database.SupplierReceivingItem{SupplierReceivingID: rec.ID, ProductID: it.ProductID, BatchID: batch.ID, Quantity: baseQty}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			if err := h.inv.ChangeStock(tx, "WAREHOUSE", req.WarehouseID, it.ProductID, batch.ID, baseQty, "SUPPLIER_RECEIVING", "supplier_receiving", rec.ID, uid); err != nil {
				return err
			}
			rec.Items = append(rec.Items, row)
		}
		return audit.Write(tx, uid, "SUPPLIER_RECEIVING_CREATED", "supplier_receiving", rec.ID, map[string]any{"receiving_no": rec.ReceivingNo, "warehouse_id": req.WarehouseID})
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	h.notifier.Publish("receiving.created", rec)
	httpx.Created(c, rec)
}
func (h *Handler) List(c *gin.Context) {
	var rows []database.SupplierReceiving
	h.db.Preload("Items").Order("id desc").Find(&rows)
	httpx.OK(c, rows)
}
