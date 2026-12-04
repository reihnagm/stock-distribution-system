package attendance

import (
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"strconv"
	"time"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

type checkInReq struct {
	StoreID   uint    `json:"store_id" binding:"required"`
	ShiftID   uint    `json:"shift_id" binding:"required"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Notes     string  `json:"notes"`
}

func (h *Handler) Shifts(c *gin.Context) {
	var rows []database.Shift
	h.db.Order("start_time").Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) CheckIn(c *gin.Context) {
	var req checkInReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	uid := c.GetUint("user_id")
	var active database.Attendance
	if err := h.db.Where("user_id=? AND check_out_at IS NULL", uid).First(&active).Error; err == nil {
		httpx.Error(c, 409, "masih ada shift aktif")
		return
	}
	row := database.Attendance{UserID: uid, StoreID: req.StoreID, ShiftID: req.ShiftID, CheckInAt: time.Now(), Latitude: req.Latitude, Longitude: req.Longitude, Notes: req.Notes}
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return audit.Write(tx, uid, "ATTENDANCE_CHECK_IN", "attendance", row.ID, map[string]any{"store_id": req.StoreID, "shift_id": req.ShiftID})
	}); err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.Created(c, row)
}
func (h *Handler) CheckOut(c *gin.Context) {
	uid := c.GetUint("user_id")
	var row database.Attendance
	if err := h.db.Where("user_id=? AND check_out_at IS NULL", uid).Order("check_in_at desc").First(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		httpx.Error(c, 404, "tidak ada shift aktif")
		return
	} else if err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	now := time.Now()
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&row).Update("check_out_at", &now).Error; err != nil {
			return err
		}
		return audit.Write(tx, uid, "ATTENDANCE_CHECK_OUT", "attendance", row.ID, nil)
	}); err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	row.CheckOutAt = &now
	httpx.OK(c, row)
}
func (h *Handler) Mine(c *gin.Context) {
	uid := c.GetUint("user_id")
	var rows []database.Attendance
	h.db.Where("user_id=?", uid).Order("check_in_at desc").Limit(50).Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) List(c *gin.Context) {
	var rows []database.Attendance
	q := h.db.Order("check_in_at desc")
	if v := c.Query("user_id"); v != "" {
		if id, err := strconv.Atoi(v); err == nil {
			q = q.Where("user_id=?", id)
		}
	}
	q.Limit(200).Find(&rows)
	httpx.OK(c, rows)
}
