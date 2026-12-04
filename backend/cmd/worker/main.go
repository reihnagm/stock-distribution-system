package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"stock-distribution/backend/internal/config"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/lock"
	"stock-distribution/backend/internal/outbox"
	"stock-distribution/backend/internal/queue"
	"stock-distribution/backend/internal/realtime"
	"stock-distribution/backend/internal/scheduler"
	"stock-distribution/backend/internal/worker"
)

func main() {
	cfg := config.Load()
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	q := queue.New(cfg.RedisAddr, "stock-distribution:jobs")
	defer q.Close()
	hub := realtime.NewHub(cfg.JWTSecret)
	notifier := realtime.NewNotifier(cfg.RedisAddr, hub)
	outbox.StartDispatcher(ctx, db, q)
	worker.StartConsumers(ctx, db, q, notifier)
	scheduler.Start(ctx, q, lock.New(cfg.RedisAddr))
	log.Printf("worker service started")
	<-ctx.Done()
	log.Printf("worker service stopped")
}
