package transfer

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"stock-distribution/backend/internal/inventory"
	"stock-distribution/backend/internal/outbox"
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

type CreateTransfer struct {
	StockRequestID uint `json:"stock_request_id" binding:"required"`
	WarehouseID    uint `json:"warehouse_id" binding:"required"`
	StoreID        uint `json:"store_id" binding:"required"`
	Items          []struct {
		ProductID uint  `json:"product_id" binding:"required"`
		BatchID   uint  `json:"batch_id"`
		Quantity  int64 `json:"quantity" binding:"required,gt=0"`
	} `json:"items" binding:"required,min=1"`
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateTransfer
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	uid := c.GetUint("user_id")
	var sr database.StockRequest
	if err := h.db.First(&sr, req.StockRequestID).Error; err != nil || sr.Status != "APPROVED" {
		httpx.Error(c, 409, "stock request harus APPROVED")
		return
	}
	if sr.StoreID != req.StoreID {
		httpx.Error(c, 409, "store transfer harus sama dengan stock request")
		return
	}
	tr := database.StockTransfer{TransferNo: fmt.Sprintf("TRF-%d", time.Now().UnixMilli()), StockRequestID: req.StockRequestID, WarehouseID: req.WarehouseID, StoreID: req.StoreID, Status: "IN_TRANSIT", CreatedBy: uid}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&tr).Error; err != nil {
			return err
		}
		for _, it := range req.Items {
			allocations := []inventory.Allocation{{BatchID: it.BatchID, Quantity: it.Quantity}}
			if it.BatchID == 0 {
				var err error
				allocations, err = h.inv.AllocateFEFO(tx, "WAREHOUSE", req.WarehouseID, it.ProductID, it.Quantity)
				if err != nil {
					return err
				}
			}
			for _, a := range allocations {
				row := database.StockTransferItem{StockTransferID: tr.ID, ProductID: it.ProductID, BatchID: a.BatchID, Quantity: a.Quantity}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
				if err := h.inv.ChangeStock(tx, "WAREHOUSE", req.WarehouseID, it.ProductID, a.BatchID, -a.Quantity, "TRANSFER_OUT", "stock_transfer", tr.ID, uid); err != nil {
					return err
				}
				tr.Items = append(tr.Items, row)
			}
		}
		if err := tx.Model(&sr).Update("status", "IN_TRANSIT").Error; err != nil {
			return err
		}
		return audit.Write(tx, uid, "TRANSFER_SENT", "stock_transfer", tr.ID, map[string]any{"transfer_no": tr.TransferNo, "store_id": tr.StoreID})
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	h.notifier.Publish("transfer.sent", tr)
	httpx.Created(c, tr)
}
func (h *Handler) List(c *gin.Context) {
	var rows []database.StockTransfer
	h.db.Preload("Items").Order("id desc").Find(&rows)
	httpx.OK(c, rows)
}

type ReceiveRequest struct {
	Items []struct {
		ItemID      uint  `json:"item_id" binding:"required"`
		ReceivedQty int64 `json:"received_qty" binding:"gte=0"`
	} `json:"items" binding:"required,min=1"`
}

func (h *Handler) Receive(c *gin.Context) {
	uid := c.GetUint("user_id")
	var req ReceiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	var tr database.StockTransfer
	if err := h.db.Preload("Items").First(&tr, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "transfer tidak ditemukan")
		return
	}
	if tr.Status != "IN_TRANSIT" {
		httpx.Error(c, 409, "transfer bukan IN_TRANSIT")
		return
	}
	received := map[uint]int64{}
	for _, it := range req.Items {
		received[it.ItemID] = it.ReceivedQty
	}
	discrepancy := false
	err := h.db.Transaction(func(tx *gorm.DB) error {
		for i := range tr.Items {
			item := &tr.Items[i]
			qty, ok := received[item.ID]
			if !ok {
				qty = 0
			}
			if qty > item.Quantity {
				return fmt.Errorf("received qty item %d melebihi qty kirim", item.ID)
			}
			item.ReceivedQty = qty
			if qty != item.Quantity {
				discrepancy = true
			}
			if err := tx.Model(item).Update("received_qty", qty).Error; err != nil {
				return err
			}
			if qty > 0 {
				if err := h.inv.ChangeStock(tx, "STORE", tr.StoreID, item.ProductID, item.BatchID, qty, "TRANSFER_IN", "stock_transfer", tr.ID, uid); err != nil {
					return err
				}
			}
		}
		status := "RECEIVED"
		if discrepancy {
			status = "DISCREPANCY"
		}
		if err := tx.Model(&tr).Update("status", status).Error; err != nil {
			return err
		}
		if discrepancy {
			var d database.TransferDiscrepancy
			err := tx.Where("stock_transfer_id=?", tr.ID).First(&d).Error
			if err == gorm.ErrRecordNotFound {
				if err := tx.Create(&database.TransferDiscrepancy{StockTransferID: tr.ID, Status: "OPEN"}).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			}
		}
		action := "TRANSFER_RECEIVED"
		if discrepancy {
			action = "TRANSFER_DISCREPANCY"
		}
		if err := audit.Write(tx, uid, action, "stock_transfer", tr.ID, map[string]any{"transfer_no": tr.TransferNo}); err != nil {
			return err
		}
		return outbox.Add(tx, "transfer.received", map[string]any{"transfer_id": tr.ID, "transfer_no": tr.TransferNo, "store_id": tr.StoreID, "status": status, "discrepancy": discrepancy})
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	if discrepancy {
		tr.Status = "DISCREPANCY"
	} else {
		tr.Status = "RECEIVED"
	}
	httpx.OK(c, tr)
}

func (h *Handler) Detail(c *gin.Context) {
	var tr database.StockTransfer
	q := h.db.Preload("Items")
	if v := c.Param("id"); v != "" {
		q = q.First(&tr, v)
	} else {
		q = q.Where("transfer_no=?", c.Param("transferNo")).First(&tr)
	}
	if q.Error != nil {
		httpx.Error(c, 404, "transfer tidak ditemukan")
		return
	}
	httpx.OK(c, gin.H{"transfer": tr, "qr_payload": "stockcontrol://transfer/" + tr.TransferNo})
}
func (h *Handler) Scan(c *gin.Context) {
	var tr database.StockTransfer
	if err := h.db.Preload("Items").Where("transfer_no=?", c.Param("transferNo")).First(&tr).Error; err != nil {
		httpx.Error(c, 404, "transfer tidak ditemukan")
		return
	}
	httpx.OK(c, gin.H{"transfer": tr, "qr_payload": "stockcontrol://transfer/" + tr.TransferNo})
}
