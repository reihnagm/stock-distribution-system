package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"stock-distribution/backend/internal/queue"
)

type Handler struct {
	db *gorm.DB
	q  *queue.RedisQueue
}

func NewHandler(db *gorm.DB, q *queue.RedisQueue) *Handler { return &Handler{db: db, q: q} }

type endpointRequest struct {
	Name   string   `json:"name" binding:"required"`
	URL    string   `json:"url" binding:"required"`
	Secret string   `json:"secret"`
	Events []string `json:"events"`
}

func (h *Handler) Endpoints(c *gin.Context) {
	var rows []database.WebhookEndpoint
	h.db.Order("id desc").Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) CreateEndpoint(c *gin.Context) {
	var req endpointRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	row := database.WebhookEndpoint{Name: req.Name, URL: req.URL, Secret: req.Secret, IsActive: true}
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		for _, eventType := range req.Events {
			if eventType == "" {
				continue
			}
			if err := tx.Create(&database.WebhookSubscription{EndpointID: row.ID, EventType: eventType}).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, gin.H{"endpoint": row, "events": req.Events})
}
func (h *Handler) Deliveries(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	if limit < 1 || limit > 500 {
		limit = 100
	}
	var rows []database.WebhookDelivery
	h.db.Order("id desc").Limit(limit).Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) Test(c *gin.Context) {
	var ep database.WebhookEndpoint
	if err := h.db.First(&ep, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "webhook endpoint tidak ditemukan")
		return
	}
	payload, _ := json.Marshal(map[string]any{"event": "webhook.test", "sent_at": time.Now().UTC(), "message": "Stock Distribution v11 test delivery"})
	d := database.WebhookDelivery{EndpointID: ep.ID, EventType: "webhook.test", Payload: string(payload), Status: "PENDING"}
	if err := h.db.Create(&d).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	_ = h.q.Enqueue(c.Request.Context(), queue.Job{Type: "WEBHOOK_DELIVERY", Data: map[string]any{"delivery_id": d.ID}})
	httpx.Created(c, d)
}
func (h *Handler) Retry(c *gin.Context) {
	var d database.WebhookDelivery
	if err := h.db.First(&d, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "delivery tidak ditemukan")
		return
	}
	h.db.Model(&d).Updates(map[string]any{"status": "PENDING", "last_error": "", "next_retry_at": nil})
	_ = h.q.Enqueue(c.Request.Context(), queue.Job{Type: "WEBHOOK_DELIVERY", Data: map[string]any{"delivery_id": d.ID}})
	httpx.OK(c, map[string]any{"queued": true, "id": d.ID})
}

func ProcessJob(ctx context.Context, db *gorm.DB, job queue.Job) error {
	id, err := numberToUint(job.Data["delivery_id"])
	if err != nil {
		return err
	}
	var d database.WebhookDelivery
	if err := db.First(&d, id).Error; err != nil {
		return err
	}
	var ep database.WebhookEndpoint
	if err := db.First(&ep, d.EndpointID).Error; err != nil {
		return err
	}
	if !ep.IsActive {
		return fmt.Errorf("webhook endpoint disabled")
	}
	db.Model(&d).Updates(map[string]any{"status": "PROCESSING", "attempts": gorm.Expr("attempts + 1")})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.URL, bytes.NewBufferString(d.Payload))
	if err != nil {
		return fail(db, &d, err, 0)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Event", d.EventType)
	req.Header.Set("X-Webhook-Delivery-ID", fmt.Sprint(d.ID))
	if ep.Secret != "" {
		mac := hmac.New(sha256.New, []byte(ep.Secret))
		mac.Write([]byte(d.Payload))
		req.Header.Set("X-Webhook-Signature", hex.EncodeToString(mac.Sum(nil)))
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fail(db, &d, err, 0)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fail(db, &d, fmt.Errorf("remote status %d", resp.StatusCode), resp.StatusCode)
	}
	now := time.Now()
	db.Model(&d).Updates(map[string]any{"status": "DELIVERED", "response_code": resp.StatusCode, "delivered_at": &now, "last_error": "", "next_retry_at": nil})
	return nil
}
func fail(db *gorm.DB, d *database.WebhookDelivery, err error, status int) error {
	next := time.Now().Add(time.Duration(d.Attempts+1) * time.Minute)
	db.Model(d).Updates(map[string]any{"status": "FAILED", "response_code": status, "last_error": err.Error(), "next_retry_at": &next})
	return err
}
func numberToUint(v any) (uint, error) {
	switch n := v.(type) {
	case float64:
		return uint(n), nil
	case int:
		return uint(n), nil
	case uint:
		return n, nil
	default:
		return 0, fmt.Errorf("invalid delivery_id")
	}
}

// EnqueueSubscribers fans a domain event out to webhook endpoints subscribed to that exact event or "*".
func EnqueueSubscribers(ctx context.Context, db *gorm.DB, q *queue.RedisQueue, outboxID uint, eventType, payload string) error {
	if eventType == "NOTIFICATION_CREATED" {
		return nil
	}
	var subs []database.WebhookSubscription
	if err := db.Where("event_type IN ?", []string{eventType, "*"}).Find(&subs).Error; err != nil {
		return err
	}
	seen := map[uint]bool{}
	for _, sub := range subs {
		if seen[sub.EndpointID] {
			continue
		}
		seen[sub.EndpointID] = true
		var ep database.WebhookEndpoint
		if err := db.First(&ep, sub.EndpointID).Error; err != nil || !ep.IsActive {
			continue
		}
		d := database.WebhookDelivery{EndpointID: ep.ID, OutboxID: outboxID, EventType: eventType, Payload: payload, Status: "PENDING"}
		if outboxID > 0 {
			var existing database.WebhookDelivery
			err := db.Where("endpoint_id=? AND outbox_id=?", ep.ID, outboxID).First(&existing).Error
			if err == nil {
				if existing.Status != "DELIVERED" {
					_ = q.Enqueue(ctx, queue.Job{Type: "WEBHOOK_DELIVERY", Data: map[string]any{"delivery_id": existing.ID}})
				}
				continue
			}
			if err != gorm.ErrRecordNotFound {
				return err
			}
		}
		if err := db.Create(&d).Error; err != nil {
			return err
		}
		if err := q.Enqueue(ctx, queue.Job{Type: "WEBHOOK_DELIVERY", Data: map[string]any{"delivery_id": d.ID}}); err != nil {
			return err
		}
	}
	return nil
}
