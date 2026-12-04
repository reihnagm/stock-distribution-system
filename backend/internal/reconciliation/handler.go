package reconciliation

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
)

type Handler struct {
	db  *gorm.DB
	svc *Service
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db, svc: New(db)} }
func (h *Handler) Runs(c *gin.Context) {
	var rows []database.ReconciliationRun
	h.db.Order("id desc").Limit(50).Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) Issues(c *gin.Context) {
	var rows []database.ReconciliationIssue
	q := h.db.Order("id desc").Limit(500)
	if v := c.Query("run_id"); v != "" {
		q = q.Where("run_id=?", v)
	}
	q.Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) Run(c *gin.Context) {
	r, err := h.svc.RunInventory()
	if err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.Created(c, r)
}
func (h *Handler) Snapshots(c *gin.Context) {
	var rows []database.InventorySnapshot
	q := h.db.Order("snapshot_date desc,id desc").Limit(500)
	if v := c.Query("date"); v != "" {
		q = q.Where("snapshot_date=?", v)
	}
	q.Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) SnapshotNow(c *gin.Context) {
	n, err := h.svc.SnapshotToday()
	if err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.OK(c, gin.H{"snapshots": n})
}
func (h *Handler) AuditIntegrity(c *gin.Context) {
	r, err := h.svc.RunAuditIntegrity()
	if err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.Created(c, r)
}
func (h *Handler) AuditRuns(c *gin.Context) {
	var rows []database.AuditIntegrityRun
	h.db.Order("id desc").Limit(50).Find(&rows)
	httpx.OK(c, rows)
}
