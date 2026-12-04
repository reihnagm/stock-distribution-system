package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/queue"
)

func Add(tx *gorm.DB, topic string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return tx.Create(&database.OutboxEvent{Topic: topic, Payload: string(b), Status: "PENDING"}).Error
}

func StartDispatcher(ctx context.Context, db *gorm.DB, q *queue.RedisQueue) {
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			if err := dispatchBatch(ctx, db, q); err != nil && ctx.Err() == nil {
				log.Printf("outbox dispatcher: %v", err)
			}
		}
	}()
}

func dispatchBatch(ctx context.Context, db *gorm.DB, q *queue.RedisQueue) error {
	for i := 0; i < 100; i++ {
		var row database.OutboxEvent
		err := db.Transaction(func(tx *gorm.DB) error {
			now := time.Now()
			qdb := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).Where("status IN ?", []string{"PENDING", "FAILED"}).Where("next_retry_at IS NULL OR next_retry_at <= ?", now).Order("id asc")
			if err := qdb.First(&row).Error; err != nil {
				return err
			}
			return tx.Model(&database.OutboxEvent{}).Where("id=?", row.ID).Updates(map[string]any{"status": "PROCESSING", "attempts": gorm.Expr("attempts + 1"), "last_error": ""}).Error
		})
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		if err != nil {
			return err
		}
		job := queue.Job{Type: "OUTBOX_EVENT", Data: map[string]any{"topic": row.Topic, "payload": row.Payload, "outbox_id": row.ID}}
		if err := q.Enqueue(ctx, job); err != nil {
			next := time.Now().Add(backoff(row.Attempts + 1))
			db.Model(&database.OutboxEvent{}).Where("id=?", row.ID).Updates(map[string]any{"status": "FAILED", "last_error": err.Error(), "next_retry_at": &next})
			continue
		}
		now := time.Now()
		if err := db.Model(&database.OutboxEvent{}).Where("id=? AND status='PROCESSING'", row.ID).Updates(map[string]any{"status": "QUEUED", "published_at": &now, "next_retry_at": nil}).Error; err != nil {
			return fmt.Errorf("mark queued: %w", err)
		}
	}
	return nil
}

func backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 6 {
		attempt = 6
	}
	return time.Duration(1<<uint(attempt-1)) * time.Second
}
