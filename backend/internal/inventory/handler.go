package inventory

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"strconv"
)

type Handler struct {
	db      *gorm.DB
	service *Service
}

func NewHandler(db *gorm.DB, s *Service) *Handler { return &Handler{db: db, service: s} }
func (h *Handler) List(c *gin.Context) {
	var rows []database.InventoryStock
	q := h.db.Order("product_id")
	if role := c.GetString("role"); role == "STORE_STAFF" || role == "EMPLOYEE" {
		if scoped, ok := c.Get("store_id"); ok && scoped != nil {
			q = q.Where("location_type = ? AND location_id = ?", "STORE", *(scoped.(*uint)))
		}
	}
	if v := c.Query("location_type"); v != "" {
		q = q.Where("location_type=?", v)
	}
	if v := c.Query("location_id"); v != "" {
		if id, e := strconv.Atoi(v); e == nil {
			q = q.Where("location_id=?", id)
		}
	}
	q.Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) Movements(c *gin.Context) {
	var rows []database.InventoryMovement
	q := h.db.Order("id desc").Limit(200)
	if role := c.GetString("role"); role == "STORE_STAFF" || role == "EMPLOYEE" {
		if scoped, ok := c.Get("store_id"); ok && scoped != nil {
			q = q.Where("location_type = ? AND location_id = ?", "STORE", *(scoped.(*uint)))
		}
	}
	if v := c.Query("location_type"); v != "" {
		q = q.Where("location_type=?", v)
	}
	if v := c.Query("location_id"); v != "" {
		q = q.Where("location_id=?", v)
	}
	if v := c.Query("product_id"); v != "" {
		q = q.Where("product_id=?", v)
	}
	q.Find(&rows)
	httpx.OK(c, rows)
}
