package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Job struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	Data        map[string]any `json:"data"`
	Attempts    int            `json:"attempts"`
	MaxAttempts int            `json:"max_attempts"`
}

type RedisQueue struct {
	client     *redis.Client
	key        string
	dlq        string
	processing string
}

func New(addr, key string) *RedisQueue {
	return &RedisQueue{client: redis.NewClient(&redis.Options{Addr: addr}), key: key, dlq: key + ":dlq", processing: key + ":processing"}
}

func normalize(job *Job) {
	if job.ID == "" {
		job.ID = uuid.NewString()
	}
	if job.MaxAttempts == 0 {
		job.MaxAttempts = 3
	}
	if job.Data == nil {
		job.Data = map[string]any{}
	}
}

func (q *RedisQueue) Enqueue(ctx context.Context, job Job) error {
	normalize(&job)
	b, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return q.client.RPush(ctx, q.key, b).Err()
}

func (q *RedisQueue) Consume(ctx context.Context, timeout time.Duration) (Job, error) {
	var j Job
	raw, err := q.client.BRPopLPush(ctx, q.key, q.processing, timeout).Result()
	if err != nil {
		return j, err
	}
	err = json.Unmarshal([]byte(raw), &j)
	return j, err
}

func jobRaw(job Job) string { normalize(&job); b, _ := json.Marshal(job); return string(b) }

// Ack removes a successfully processed job from the in-flight processing list.
func (q *RedisQueue) Ack(ctx context.Context, job Job) error {
	return q.client.LRem(ctx, q.processing, 1, jobRaw(job)).Err()
}

// RecoverProcessing returns jobs left in-flight by a crashed worker to the normal queue.
func (q *RedisQueue) RecoverProcessing(ctx context.Context) (int, error) {
	n := 0
	for {
		raw, err := q.client.RPop(ctx, q.processing).Result()
		if err == redis.Nil {
			return n, nil
		}
		if err != nil {
			return n, err
		}
		if err := q.client.LPush(ctx, q.key, raw).Err(); err != nil {
			return n, err
		}
		n++
	}
}

func (q *RedisQueue) RetryOrDeadLetter(ctx context.Context, job Job, cause error) error {
	normalize(&job)
	_ = q.client.LRem(ctx, q.processing, 1, jobRaw(job)).Err()
	job.Attempts++
	job.Data["last_error"] = cause.Error()
	job.Data["failed_at"] = time.Now().UTC().Format(time.RFC3339)
	if job.Attempts >= job.MaxAttempts {
		b, _ := json.Marshal(job)
		return q.client.RPush(ctx, q.dlq, b).Err()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Duration(job.Attempts) * 250 * time.Millisecond):
		return q.Enqueue(ctx, job)
	}
}

func (q *RedisQueue) DLQSize(ctx context.Context) (int64, error) {
	return q.client.LLen(ctx, q.dlq).Result()
}

func (q *RedisQueue) ListDLQ(ctx context.Context, limit int64) ([]Job, error) {
	if limit <= 0 {
		limit = 50
	}
	values, err := q.client.LRange(ctx, q.dlq, 0, limit-1).Result()
	if err != nil {
		return nil, err
	}
	rows := make([]Job, 0, len(values))
	for _, raw := range values {
		var j Job
		if json.Unmarshal([]byte(raw), &j) == nil {
			rows = append(rows, j)
		}
	}
	return rows, nil
}

func (q *RedisQueue) findDLQRaw(ctx context.Context, id string) (string, Job, error) {
	values, err := q.client.LRange(ctx, q.dlq, 0, -1).Result()
	if err != nil {
		return "", Job{}, err
	}
	for _, raw := range values {
		var j Job
		if json.Unmarshal([]byte(raw), &j) == nil && j.ID == id {
			return raw, j, nil
		}
	}
	return "", Job{}, redis.Nil
}

func (q *RedisQueue) RequeueDLQJob(ctx context.Context, id string) error {
	raw, j, err := q.findDLQRaw(ctx, id)
	if err != nil {
		return err
	}
	removed, err := q.client.LRem(ctx, q.dlq, 1, raw).Result()
	if err != nil {
		return err
	}
	if removed == 0 {
		return redis.Nil
	}
	j.Attempts = 0
	delete(j.Data, "last_error")
	delete(j.Data, "failed_at")
	return q.Enqueue(ctx, j)
}

func (q *RedisQueue) DeleteDLQJob(ctx context.Context, id string) error {
	raw, _, err := q.findDLQRaw(ctx, id)
	if err != nil {
		return err
	}
	removed, err := q.client.LRem(ctx, q.dlq, 1, raw).Result()
	if err != nil {
		return err
	}
	if removed == 0 {
		return redis.Nil
	}
	return nil
}

func (q *RedisQueue) RequeueDLQ(ctx context.Context) (int, error) {
	n := 0
	for {
		b, err := q.client.LPop(ctx, q.dlq).Result()
		if err == redis.Nil {
			return n, nil
		}
		if err != nil {
			return n, err
		}
		var j Job
		if json.Unmarshal([]byte(b), &j) != nil {
			continue
		}
		j.Attempts = 0
		delete(j.Data, "last_error")
		delete(j.Data, "failed_at")
		if err = q.Enqueue(ctx, j); err != nil {
			return n, fmt.Errorf("requeue: %w", err)
		}
		n++
	}
}

func (q *RedisQueue) Close() error { return q.client.Close() }
