package health

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"net/http"
	"time"
)

type Handler struct {
	db    *gorm.DB
	redis *redis.Client
}

func New(db *gorm.DB, redisAddr string) *Handler {
	return &Handler{db: db, redis: redis.NewClient(&redis.Options{Addr: redisAddr})}
}
func (h *Handler) Live(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "alive"}) }
func (h *Handler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "postgres": "down"})
		return
	}
	if err := h.redis.Ping(ctx).Err(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "postgres": "ok", "redis": "down"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready", "postgres": "ok", "redis": "ok"})
}
