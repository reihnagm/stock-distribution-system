package audit

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }
func (h *Handler) List(c *gin.Context) {
	var rows []database.AuditLog
	q := h.db.Order("id desc").Limit(200)
	if v := c.Query("action"); v != "" {
		q = q.Where("action=?", v)
	}
	q.Find(&rows)
	httpx.OK(c, rows)
}
