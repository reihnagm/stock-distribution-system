package opname

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/approval"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"time"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

type CreateRequest struct {
	LocationType string `json:"location_type" binding:"required,oneof=WAREHOUSE STORE"`
	LocationID   uint   `json:"location_id" binding:"required"`
	Items        []struct {
		ProductID   uint  `json:"product_id" binding:"required"`
		BatchID     uint  `json:"batch_id" binding:"required"`
		PhysicalQty int64 `json:"physical_qty" binding:"gte=0"`
	} `json:"items" binding:"required,min=1"`
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	uid := c.GetUint("user_id")
	op := database.StockOpname{OpnameNo: fmt.Sprintf("OPN-%d", time.Now().UnixMilli()), LocationType: req.LocationType, LocationID: req.LocationID, Status: "COMPLETED", CreatedBy: uid}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&op).Error; err != nil {
			return err
		}
		var adjItems []database.StockAdjustmentItem
		for _, it := range req.Items {
			var stock database.InventoryStock
			systemQty := int64(0)
			if err := tx.Where("location_type=? AND location_id=? AND product_id=? AND batch_id=?", req.LocationType, req.LocationID, it.ProductID, it.BatchID).First(&stock).Error; err == nil {
				systemQty = stock.Quantity
			} else if err != gorm.ErrRecordNotFound {
				return err
			}
			diff := it.PhysicalQty - systemQty
			row := database.StockOpnameItem{StockOpnameID: op.ID, ProductID: it.ProductID, BatchID: it.BatchID, SystemQty: systemQty, PhysicalQty: it.PhysicalQty, Difference: diff}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			op.Items = append(op.Items, row)
			if diff != 0 {
				adjItems = append(adjItems, database.StockAdjustmentItem{ProductID: it.ProductID, BatchID: it.BatchID, QuantityDelta: diff})
			}
		}
		if len(adjItems) > 0 {
			adj := database.StockAdjustment{AdjustmentNo: fmt.Sprintf("ADJ-OPN-%d", time.Now().UnixMilli()), LocationType: req.LocationType, LocationID: req.LocationID, Reason: "Selisih Stock Opname " + op.OpnameNo, Status: "PENDING_APPROVAL", CreatedBy: uid, Items: adjItems}
			if err := tx.Create(&adj).Error; err != nil {
				return err
			}
			if _, err := approval.CreateForEntity(tx, "STOCK_ADJUSTMENT", adj.ID, "Adjustment dari Stock Opname "+op.OpnameNo, 0, uid); err != nil {
				return err
			}
		}
		return audit.Write(tx, uid, "STOCK_OPNAME_COMPLETED", "stock_opname", op.ID, map[string]any{"opname_no": op.OpnameNo})
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, op)
}
func (h *Handler) List(c *gin.Context) {
	var rows []database.StockOpname
	h.db.Preload("Items").Order("id desc").Find(&rows)
	httpx.OK(c, rows)
}
