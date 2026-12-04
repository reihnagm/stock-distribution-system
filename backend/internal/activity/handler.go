package activity

import (
	"errors"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"stock-distribution/backend/internal/pagination"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

type createReq struct {
	Type       string `json:"type" binding:"required"`
	EntityType string `json:"entity_type"`
	EntityID   uint   `json:"entity_id"`
	Points     int    `json:"points"`
	Notes      string `json:"notes"`
}

func (h *Handler) Create(c *gin.Context) {
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	uid := c.GetUint("user_id")
	var attendance database.Attendance
	if err := h.db.Where("user_id=? AND check_out_at IS NULL", uid).Order("check_in_at desc").First(&attendance).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		httpx.Error(c, 409, "check-in terlebih dahulu sebelum mencatat aktivitas")
		return
	} else if err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	points := req.Points
	if points <= 0 {
		points = 1
	}
	if points > 100 {
		points = 100
	}
	row := database.WorkActivity{AttendanceID: attendance.ID, UserID: uid, StoreID: attendance.StoreID, Type: req.Type, EntityType: req.EntityType, EntityID: req.EntityID, Points: points, Notes: req.Notes}
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return audit.Write(tx, uid, "WORK_ACTIVITY_CREATED", "work_activity", row.ID, map[string]any{"type": row.Type, "points": row.Points})
	}); err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.Created(c, row)
}

func (h *Handler) Mine(c *gin.Context) {
	page, limit := pagination.Params(c)
	q := h.db.Model(&database.WorkActivity{}).Where("user_id=?", c.GetUint("user_id"))
	if from := c.Query("from"); from != "" {
		q = q.Where("created_at >= ?", from)
	}
	if to := c.Query("to"); to != "" {
		q = q.Where("created_at < ?", to+" 23:59:59")
	}
	var total int64
	q.Count(&total)
	var rows []database.WorkActivity
	pagination.Apply(q.Order("created_at desc"), page, limit).Find(&rows)
	httpx.OK(c, pagination.NewResult(rows, total, page, limit))
}

type productivityRow struct {
	UserID         uint    `json:"user_id"`
	UserName       string  `json:"user_name"`
	StoreID        *uint   `json:"store_id"`
	AttendanceDays int64   `json:"attendance_days"`
	Activities     int64   `json:"activities"`
	Points         int64   `json:"points"`
	HoursWorked    float64 `json:"hours_worked"`
}

func (h *Handler) Productivity(c *gin.Context) {
	from := c.DefaultQuery("from", time.Now().AddDate(0, 0, -30).Format("2006-01-02"))
	to := c.DefaultQuery("to", time.Now().Format("2006-01-02"))
	q := `
WITH attendance_stats AS (
  SELECT user_id,
         COUNT(DISTINCT DATE(check_in_at)) attendance_days,
         COALESCE(SUM(EXTRACT(EPOCH FROM (COALESCE(check_out_at, NOW()) - check_in_at)))/3600.0,0) hours_worked
  FROM attendances
  WHERE check_in_at >= ?::date AND check_in_at < (?::date + INTERVAL '1 day')
  GROUP BY user_id
), activity_stats AS (
  SELECT user_id, COUNT(*) activities, COALESCE(SUM(points),0) points
  FROM work_activities
  WHERE created_at >= ?::date AND created_at < (?::date + INTERVAL '1 day')
  GROUP BY user_id
)
SELECT u.id user_id, u.name user_name, u.store_id,
       COALESCE(a.attendance_days,0) attendance_days,
       COALESCE(w.activities,0) activities,
       COALESCE(w.points,0) points,
       ROUND(COALESCE(a.hours_worked,0)::numeric,2)::float8 hours_worked
FROM users u
LEFT JOIN attendance_stats a ON a.user_id = u.id
LEFT JOIN activity_stats w ON w.user_id = u.id
WHERE u.is_active = true
ORDER BY points DESC, activities DESC, hours_worked DESC`
	var rows []productivityRow
	if err := h.db.Raw(q, from, to, from, to).Scan(&rows).Error; err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.OK(c, gin.H{"from": from, "to": to, "items": rows})
}

func (h *Handler) UserActivities(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("userID"), 10, 64)
	if err != nil {
		httpx.Error(c, 400, "invalid user id")
		return
	}
	page, limit := pagination.Params(c)
	q := h.db.Model(&database.WorkActivity{}).Where("user_id=?", uint(id))
	var total int64
	q.Count(&total)
	var rows []database.WorkActivity
	pagination.Apply(q.Order("created_at desc"), page, limit).Find(&rows)
	httpx.OK(c, pagination.NewResult(rows, total, page, limit))
}
