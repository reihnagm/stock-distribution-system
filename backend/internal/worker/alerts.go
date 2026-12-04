package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/notification"
	"stock-distribution/backend/internal/queue"
	"stock-distribution/backend/internal/realtime"
	"stock-distribution/backend/internal/reconciliation"
	"stock-distribution/backend/internal/webhook"
)

const alertsJob = "CHECK_INVENTORY_ALERTS"

func StartQueuedAlerts(ctx context.Context, db *gorm.DB, q *queue.RedisQueue, notifier *realtime.Notifier, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			if err := q.Enqueue(ctx, queue.Job{Type: alertsJob}); err != nil && ctx.Err() == nil {
				log.Printf("queue enqueue alert job: %v", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	go consume(ctx, db, q, notifier)
}

func StartConsumers(ctx context.Context, db *gorm.DB, q *queue.RedisQueue, notifier *realtime.Notifier) {
	if n, err := q.RecoverProcessing(ctx); err != nil {
		log.Printf("queue recover processing: %v", err)
	} else if n > 0 {
		log.Printf("queue recovered %d in-flight jobs", n)
	}
	go consume(ctx, db, q, notifier)
}

func consume(ctx context.Context, db *gorm.DB, q *queue.RedisQueue, notifier *realtime.Notifier) {
	for {
		job, err := q.Consume(ctx, 5*time.Second)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			if err != redis.Nil {
				log.Printf("queue consume: %v", err)
			}
			continue
		}
		processed := false
		switch job.Type {
		case alertsJob:
			runAlerts(db)
			processed = true
		case "OUTBOX_EVENT":
			if err := handleOutbox(ctx, db, q, job, notifier); err != nil {
				_ = q.RetryOrDeadLetter(ctx, job, err)
			} else {
				processed = true
			}
		case "INVENTORY_RECONCILIATION":
			_, err := reconciliation.New(db).RunInventory()
			if err != nil {
				_ = q.RetryOrDeadLetter(ctx, job, err)
			} else {
				processed = true
			}
		case "DAILY_INVENTORY_SNAPSHOT":
			_, err := reconciliation.New(db).SnapshotToday()
			if err != nil {
				_ = q.RetryOrDeadLetter(ctx, job, err)
			} else {
				processed = true
			}
		case "AUDIT_INTEGRITY_CHECK":
			_, err := reconciliation.New(db).RunAuditIntegrity()
			if err != nil {
				_ = q.RetryOrDeadLetter(ctx, job, err)
			} else {
				processed = true
			}
		case "WEBHOOK_DELIVERY":
			if err := webhook.ProcessJob(ctx, db, job); err != nil {
				_ = q.RetryOrDeadLetter(ctx, job, err)
			} else {
				processed = true
			}
		default:
			_ = q.RetryOrDeadLetter(ctx, job, fmt.Errorf("unknown job type %s", job.Type))
		}
		if processed {
			_ = q.Ack(ctx, job)
		}
	}
}

func runAlerts(db *gorm.DB) {
	var low int64
	db.Table("inventory_stocks s").Joins("JOIN products p ON p.id=s.product_id").Where("s.location_type='STORE' AND s.quantity <= p.min_stock").Count(&low)
	if low > 0 {
		ensureRecent(db, "LOW_STOCK", "OWNER", fmt.Sprintf("%d stock store berada di bawah minimum", low))
	}
	limit := time.Now().Add(30 * 24 * time.Hour)
	var exp int64
	db.Table("product_batches b").Joins("JOIN inventory_stocks s ON s.batch_id=b.id").Where("s.quantity > 0 AND b.expired_at IS NOT NULL AND b.expired_at <= ? AND b.expired_at >= ?", limit, time.Now()).Count(&exp)
	if exp > 0 {
		ensureRecent(db, "EXPIRY_ALERT", "OWNER", fmt.Sprintf("%d batch akan expired dalam 30 hari", exp))
	}
}

func ensureRecent(db *gorm.DB, typ, role, msg string) {
	var count int64
	db.Model(&database.Notification{}).Where("type=? AND created_at > ?", typ, time.Now().Add(-6*time.Hour)).Count(&count)
	if count == 0 {
		_ = notification.Create(db, role, typ, typ, msg, "", 0)
	}
}

func handleOutbox(ctx context.Context, db *gorm.DB, q *queue.RedisQueue, job queue.Job, notifier *realtime.Notifier) error {
	topic, _ := job.Data["topic"].(string)
	payloadRaw, _ := job.Data["payload"].(string)
	if topic == "" {
		return fmt.Errorf("outbox topic kosong")
	}

	if topic == "NOTIFICATION_CREATED" {
		var payload struct {
			NotificationID uint   `json:"notification_id"`
			UserID         uint   `json:"user_id"`
			Role           string `json:"role"`
			Type           string `json:"type"`
			Title          string `json:"title"`
			Message        string `json:"message"`
		}
		if err := json.Unmarshal([]byte(payloadRaw), &payload); err != nil {
			return err
		}
		data := map[string]any{"notification_id": payload.NotificationID, "type": payload.Type, "title": payload.Title, "message": payload.Message}
		if payload.UserID > 0 {
			notifier.PublishUser(payload.UserID, "notification.created", data)
		} else if payload.Role != "" {
			notifier.PublishRole(payload.Role, "notification.created", data)
		} else {
			notifier.Publish("notification.created", data)
		}
	} else {
		var data any
		if err := json.Unmarshal([]byte(payloadRaw), &data); err != nil {
			data = map[string]any{"raw": payloadRaw}
		}
		notifier.Publish(topic, data)
	}
	var outboxID uint
	if id, ok := job.Data["outbox_id"].(float64); ok {
		outboxID = uint(id)
	}
	if err := webhook.EnqueueSubscribers(ctx, db, q, outboxID, topic, payloadRaw); err != nil {
		return err
	}
	if outboxID > 0 {
		if err := db.Model(&database.OutboxEvent{}).Where("id=?", outboxID).Updates(map[string]any{"status": "DELIVERED", "last_error": ""}).Error; err != nil {
			return err
		}
	}
	return nil
}
