package stockrequest

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"time"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

type CreateRequest struct {
	StoreID uint   `json:"store_id" binding:"required"`
	Reason  string `json:"reason"`
	Items   []struct {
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
	if role := c.GetString("role"); role == "STORE_STAFF" || role == "EMPLOYEE" {
		if scoped, ok := c.Get("store_id"); !ok || scoped == nil || *(scoped.(*uint)) != req.StoreID {
			httpx.Error(c, 403, "store scope violation")
			return
		}
	}
	sr := database.StockRequest{RequestNo: fmt.Sprintf("SR-%d", time.Now().UnixMilli()), StoreID: req.StoreID, Status: "REQUESTED", Reason: req.Reason, CreatedBy: uid}
	for _, it := range req.Items {
		var batch database.ProductBatch
		if err := h.db.Where("id = ? AND product_id = ?", it.BatchID, it.ProductID).First(&batch).Error; err != nil {
			httpx.Error(c, 400, "batch product tidak valid")
			return
		}
		sr.Items = append(sr.Items, database.StockRequestItem{ProductID: it.ProductID, BatchID: it.BatchID, Quantity: it.Quantity})
	}
	if err := h.db.Create(&sr).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, sr)
}
func (h *Handler) List(c *gin.Context) {
	var rows []database.StockRequest
	q := h.db.Preload("Items").Order("id desc")
	if role := c.GetString("role"); role == "STORE_STAFF" || role == "EMPLOYEE" {
		if scoped, ok := c.Get("store_id"); ok && scoped != nil {
			q = q.Where("store_id = ?", *(scoped.(*uint)))
		}
	}
	q.Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) Approve(c *gin.Context) {
	id := c.Param("id")
	uid := c.GetUint("user_id")
	var sr database.StockRequest
	if err := h.db.First(&sr, id).Error; err != nil {
		httpx.Error(c, 404, "request tidak ditemukan")
		return
	}
	if sr.Status != "REQUESTED" {
		httpx.Error(c, 409, "status request tidak valid")
		return
	}
	sr.Status = "APPROVED"
	sr.ApprovedBy = &uid
	h.db.Save(&sr)
	httpx.OK(c, sr)
}
func (h *Handler) Reject(c *gin.Context) {
	id := c.Param("id")
	var sr database.StockRequest
	if err := h.db.First(&sr, id).Error; err != nil {
		httpx.Error(c, 404, "request tidak ditemukan")
		return
	}
	sr.Status = "REJECTED"
	h.db.Save(&sr)
	httpx.OK(c, sr)
}
