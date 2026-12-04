package notification

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"stock-distribution/backend/internal/outbox"
	"strconv"
	"time"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }
func (h *Handler) List(c *gin.Context) {
	uid := c.GetUint("user_id")
	role := c.GetString("role")
	var rows []database.Notification
	h.db.Where("user_id = ? OR (user_id IS NULL AND role = ?) OR (user_id IS NULL AND role = '')", uid, role).Order("created_at desc").Limit(100).Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) UnreadCount(c *gin.Context) {
	uid := c.GetUint("user_id")
	role := c.GetString("role")
	var count int64
	h.db.Model(&database.Notification{}).Where("read_at IS NULL AND (user_id = ? OR (user_id IS NULL AND role = ?) OR (user_id IS NULL AND role = ''))", uid, role).Count(&count)
	httpx.OK(c, gin.H{"count": count})
}
func (h *Handler) ReadAll(c *gin.Context) {
	uid := c.GetUint("user_id")
	role := c.GetString("role")
	now := time.Now()
	res := h.db.Model(&database.Notification{}).Where("read_at IS NULL AND (user_id = ? OR (user_id IS NULL AND role = ?) OR (user_id IS NULL AND role = ''))", uid, role).Update("read_at", &now)
	httpx.OK(c, gin.H{"updated": res.RowsAffected})
}
func (h *Handler) Read(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	uid := c.GetUint("user_id")
	role := c.GetString("role")
	now := time.Now()
	res := h.db.Model(&database.Notification{}).Where("id=? AND (user_id=? OR (user_id IS NULL AND (role=? OR role='')))", id, uid, role).Update("read_at", &now)
	if res.RowsAffected == 0 {
		httpx.Error(c, 404, "notification tidak ditemukan")
		return
	}
	httpx.OK(c, gin.H{"read": true})
}

func Create(db *gorm.DB, role, typ, title, message, entityType string, entityID uint) error {
	row := database.Notification{Role: role, Type: typ, Title: title, Message: message, EntityType: entityType, EntityID: entityID}
	if err := db.Create(&row).Error; err != nil {
		return err
	}
	return outbox.Add(db, "NOTIFICATION_CREATED", map[string]any{
		"notification_id": row.ID, "role": role, "type": typ, "title": title, "message": message,
	})
}

func CreateForUser(db *gorm.DB, userID uint, typ, title, message, entityType string, entityID uint) error {
	row := database.Notification{UserID: &userID, Type: typ, Title: title, Message: message, EntityType: entityType, EntityID: entityID}
	if err := db.Create(&row).Error; err != nil {
		return err
	}
	return outbox.Add(db, "NOTIFICATION_CREATED", map[string]any{
		"notification_id": row.ID, "user_id": userID, "type": typ, "title": title, "message": message,
	})
}
