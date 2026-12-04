package operations

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"stock-distribution/backend/internal/httpx"
	"stock-distribution/backend/internal/queue"
)

type Handler struct{ q *queue.RedisQueue }

func New(q *queue.RedisQueue) *Handler { return &Handler{q: q} }

func (h *Handler) DLQ(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := h.q.ListDLQ(c.Request.Context(), int64(limit))
	if err != nil {
		httpx.Error(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	httpx.OK(c, gin.H{"items": rows, "count": len(rows)})
}
func (h *Handler) RequeueAll(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	n, err := h.q.RequeueDLQ(ctx)
	if err != nil {
		httpx.Error(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	httpx.OK(c, gin.H{"requeued": n})
}
func (h *Handler) RequeueOne(c *gin.Context) {
	if err := h.q.RequeueDLQJob(c.Request.Context(), c.Param("id")); err != nil {
		if err == redis.Nil {
			httpx.ErrorCode(c, 404, "OPS_DLQ_JOB_NOT_FOUND", "job DLQ tidak ditemukan", nil)
			return
		}
		httpx.Error(c, 503, err.Error())
		return
	}
	httpx.OK(c, gin.H{"requeued": true, "id": c.Param("id")})
}
func (h *Handler) DeleteOne(c *gin.Context) {
	if err := h.q.DeleteDLQJob(c.Request.Context(), c.Param("id")); err != nil {
		if err == redis.Nil {
			httpx.ErrorCode(c, 404, "OPS_DLQ_JOB_NOT_FOUND", "job DLQ tidak ditemukan", nil)
			return
		}
		httpx.Error(c, 503, err.Error())
		return
	}
	httpx.OK(c, gin.H{"deleted": true, "id": c.Param("id")})
}
