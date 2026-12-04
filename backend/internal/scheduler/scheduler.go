package scheduler

import (
	"context"
	"fmt"
	"log"
	"time"

	"stock-distribution/backend/internal/lock"
	"stock-distribution/backend/internal/queue"
)

// Start publishes maintenance jobs. A Redis distributed lock prevents duplicate scheduling
// when multiple worker replicas are running.
func Start(ctx context.Context, q *queue.RedisQueue, locker *lock.Service) {
	go every(ctx, 15*time.Minute, func() {
		enqueueOnce(ctx, q, locker, "alerts", 2*time.Minute, queue.Job{Type: "CHECK_INVENTORY_ALERTS"})
	})
	go every(ctx, 1*time.Hour, func() {
		enqueueOnce(ctx, q, locker, "reconciliation", 10*time.Minute, queue.Job{Type: "INVENTORY_RECONCILIATION"})
	})
	go every(ctx, 6*time.Hour, func() {
		enqueueOnce(ctx, q, locker, "audit-integrity", 10*time.Minute, queue.Job{Type: "AUDIT_INTEGRITY_CHECK"})
	})
	go daily(ctx, 23, 55, func() {
		enqueueOnce(ctx, q, locker, "daily-snapshot", 30*time.Minute, queue.Job{Type: "DAILY_INVENTORY_SNAPSHOT"})
	})
}

func enqueueOnce(ctx context.Context, q *queue.RedisQueue, locker *lock.Service, name string, ttl time.Duration, job queue.Job) {
	bucket := time.Now().UTC().Format("200601021504")
	key := fmt.Sprintf("scheduler:%s:%s", name, bucket)
	if err := locker.WithLock(ctx, key, ttl, func() error { return q.Enqueue(ctx, job) }); err != nil {
		log.Printf("scheduler skip/enqueue %s: %v", name, err)
	}
}

func every(ctx context.Context, d time.Duration, fn func()) {
	t := time.NewTicker(d)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			fn()
		}
	}
}

func daily(ctx context.Context, hour, minute int, fn func()) {
	wib := time.FixedZone("WIB", 7*3600)
	for {
		now := time.Now().In(wib)
		next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, wib)
		if !next.After(now) {
			next = next.Add(24 * time.Hour)
		}
		tm := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			tm.Stop()
			return
		case <-tm.C:
			log.Printf("scheduler daily job %02d:%02d WIB", hour, minute)
			fn()
		}
	}
}
