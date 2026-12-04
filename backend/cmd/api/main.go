package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"stock-distribution/backend/internal/activity"
	"stock-distribution/backend/internal/adjustment"
	"stock-distribution/backend/internal/approval"
	"stock-distribution/backend/internal/attendance"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/auth"
	"stock-distribution/backend/internal/config"
	"stock-distribution/backend/internal/damage"
	"stock-distribution/backend/internal/dashboard"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/discrepancy"
	"stock-distribution/backend/internal/emergency"
	"stock-distribution/backend/internal/health"
	"stock-distribution/backend/internal/idempotency"
	"stock-distribution/backend/internal/inventory"
	"stock-distribution/backend/internal/lock"
	"stock-distribution/backend/internal/master"
	"stock-distribution/backend/internal/middleware"
	"stock-distribution/backend/internal/notification"
	"stock-distribution/backend/internal/observability"
	"stock-distribution/backend/internal/operations"
	"stock-distribution/backend/internal/opname"
	"stock-distribution/backend/internal/queue"
	"stock-distribution/backend/internal/realtime"
	"stock-distribution/backend/internal/receiving"
	"stock-distribution/backend/internal/reconciliation"
	"stock-distribution/backend/internal/report"
	"stock-distribution/backend/internal/sales"
	"stock-distribution/backend/internal/stockrequest"
	"stock-distribution/backend/internal/transfer"
	"stock-distribution/backend/internal/usermgmt"
	"stock-distribution/backend/internal/webhook"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	observability.InitDBMetrics(db, time.Duration(cfg.SlowQueryMS)*time.Millisecond)
	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}
	if err := auth.SeedAdmin(db); err != nil {
		log.Fatal(err)
	}
	if err := auth.SeedMaster(db); err != nil {
		log.Fatal(err)
	}
	if err := auth.SeedAuthorization(db); err != nil {
		log.Fatal(err)
	}
	if err := auth.SeedStoreAccounts(db); err != nil {
		log.Fatal(err)
	}
	if err := approval.SeedPolicies(db); err != nil {
		log.Fatal(err)
	}
	hub := realtime.NewHub(cfg.JWTSecret)
	notifier := realtime.NewNotifier(cfg.RedisAddr, hub)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(observability.TraceContext())
	r.Use(observability.OTLPHTTP(cfg.OTLPEndpoint, cfg.OTelServiceName))
	r.Use(observability.RequestLogger())
	r.Use(observability.PrometheusMiddleware())
	r.Use(observability.NewLimiter(180).Middleware())
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Webhook-Signature, Idempotency-Key")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})
	authH := auth.NewHandler(auth.NewService(db, cfg))
	masterH := master.NewHandler(db)
	invSvc := inventory.NewService(db)
	invH := inventory.NewHandler(db, invSvc)
	reqH := stockrequest.NewHandler(db)
	trH := transfer.NewHandler(db, invSvc, notifier)
	dashH := dashboard.NewHandler(db)
	recvH := receiving.NewHandler(db, invSvc, notifier)
	adjH := adjustment.NewHandler(db, invSvc)
	opH := opname.NewHandler(db)
	dmgH := damage.NewHandler(db, invSvc)
	reportH := report.NewHandler(db)
	auditH := audit.NewHandler(db)
	emergencyH := emergency.NewHandler(db, invSvc, notifier)
	locker := lock.New(cfg.RedisAddr)
	salesH := sales.NewHandler(db, invSvc, cfg.PawoonWebhookSecret, notifier, locker)
	attendanceH := attendance.NewHandler(db)
	notificationH := notification.NewHandler(db)
	discrepancyH := discrepancy.NewHandler(db)
	userH := usermgmt.NewHandler(db)
	approvalH := approval.NewHandler(db, invSvc)
	activityH := activity.NewHandler(db)
	jobQueue := queue.New(cfg.RedisAddr, "stock-distribution:jobs")
	defer jobQueue.Close()
	_, appCancel := context.WithCancel(context.Background())
	defer appCancel()
	// Background processing is intentionally separated into cmd/worker in v11.
	// The API keeps only shared infrastructure clients required by request handlers.
	healthH := health.New(db, cfg.RedisAddr)
	opsH := operations.New(jobQueue)
	webhookH := webhook.NewHandler(db, jobQueue)
	reconH := reconciliation.NewHandler(db)
	r.GET("/health", healthH.Live)
	r.GET("/health/live", healthH.Live)
	r.GET("/health/ready", healthH.Ready)
	r.GET("/metrics", observability.Prometheus)
	r.GET("/metrics/json", observability.Metrics)
	r.GET("/ws", func(c *gin.Context) { hub.ServeHTTP(c.Writer, c.Request) })
	r.POST("/api/v1/integrations/pawoon/webhook", salesH.PawoonWebhook)
	r.POST("/api/v1/auth/login", authH.Login)
	r.POST("/api/v1/auth/refresh", authH.Refresh)
	r.POST("/api/v1/auth/logout", authH.Logout)
	api := r.Group("/api/v1", middleware.Auth(cfg.JWTSecret), middleware.UserActive(db), idempotency.Middleware(db))
	api.GET("/auth/me", authH.Me)
	api.GET("/users", middleware.Permission(db, "user.read"), userH.List)
	api.GET("/users/:id", middleware.Permission(db, "user.read"), userH.Detail)
	api.POST("/users", middleware.Permission(db, "user.write"), userH.Create)
	api.PUT("/users/:id", middleware.Permission(db, "user.write"), userH.Update)
	api.POST("/users/:id/toggle-active", middleware.Permission(db, "user.write"), userH.ToggleActive)
	api.GET("/roles", middleware.Permission(db, "role.read"), userH.Roles)
	api.GET("/permissions", middleware.Permission(db, "role.read"), userH.Permissions)
	api.PUT("/roles/:id/permissions", middleware.Permission(db, "role.write"), userH.UpdateRolePermissions)
	api.GET("/products", masterH.Products)
	api.POST("/products", middleware.Permission(db, "master.write"), masterH.CreateProduct)
	api.PUT("/products/:id", middleware.Permission(db, "master.write"), masterH.UpdateProduct)
	api.DELETE("/products/:id", middleware.Permission(db, "master.write"), masterH.DeleteProduct)
	api.GET("/stores", masterH.Stores)
	api.POST("/stores", middleware.Permission(db, "master.write"), masterH.CreateStore)
	api.PUT("/stores/:id", middleware.Permission(db, "master.write"), masterH.UpdateStore)
	api.DELETE("/stores/:id", middleware.Permission(db, "master.write"), masterH.DeleteStore)
	api.GET("/warehouses", masterH.Warehouses)
	api.POST("/warehouses", middleware.Permission(db, "master.write"), masterH.CreateWarehouse)
	api.PUT("/warehouses/:id", middleware.Permission(db, "master.write"), masterH.UpdateWarehouse)
	api.DELETE("/warehouses/:id", middleware.Permission(db, "master.write"), masterH.DeleteWarehouse)
	api.GET("/suppliers", masterH.Suppliers)
	api.POST("/suppliers", middleware.Permission(db, "master.write"), masterH.CreateSupplier)
	api.PUT("/suppliers/:id", middleware.Permission(db, "master.write"), masterH.UpdateSupplier)
	api.DELETE("/suppliers/:id", middleware.Permission(db, "master.write"), masterH.DeleteSupplier)
	api.GET("/batches", masterH.Batches)
	api.POST("/batches", middleware.Permission(db, "master.write"), masterH.CreateBatch)
	api.PUT("/batches/:id", middleware.Permission(db, "master.write"), masterH.UpdateBatch)
	api.DELETE("/batches/:id", middleware.Permission(db, "master.write"), masterH.DeleteBatch)
	api.GET("/product-units", masterH.ProductUnits)
	api.POST("/product-units", middleware.Permission(db, "master.write"), masterH.CreateProductUnit)
	api.PUT("/product-units/:id", middleware.Permission(db, "master.write"), masterH.UpdateProductUnit)
	api.DELETE("/product-units/:id", middleware.Permission(db, "master.write"), masterH.DeleteProductUnit)
	api.POST("/product-units/convert", masterH.ConvertUnit)
	api.GET("/inventory", invH.List)
	api.GET("/inventory/movements", invH.Movements)
	api.GET("/dashboard/summary", dashH.Summary)
	api.GET("/supplier-receivings", recvH.List)
	api.POST("/supplier-receivings", middleware.Permission(db, "receiving.create"), recvH.Create)
	api.GET("/stock-requests", reqH.List)
	api.POST("/stock-requests", middleware.Permission(db, "request.create"), reqH.Create)
	api.POST("/stock-requests/:id/approve", middleware.Permission(db, "request.approve"), reqH.Approve)
	api.POST("/stock-requests/:id/reject", middleware.Permission(db, "request.approve"), reqH.Reject)
	api.GET("/transfers", trH.List)
	api.GET("/transfers/scan/:transferNo", trH.Scan)
	api.GET("/transfers/:id", trH.Detail)
	api.POST("/transfers", middleware.Permission(db, "transfer.create"), trH.Create)
	api.POST("/transfers/:id/receive", middleware.Permission(db, "transfer.receive"), trH.Receive)
	api.GET("/adjustments", adjH.List)
	api.POST("/adjustments", middleware.Permission(db, "adjustment.create"), adjH.Create)
	api.GET("/stock-opnames", opH.List)
	api.POST("/stock-opnames", middleware.Permission(db, "opname.create"), opH.Create)
	api.GET("/damages", dmgH.List)
	api.POST("/damages", middleware.Permission(db, "damage.create"), dmgH.Create)
	api.GET("/reports/movements", reportH.Movement)
	api.GET("/reports/stocks", reportH.Stock)
	api.GET("/reports/expiring", reportH.Expiring)
	api.GET("/emergency-stocks", emergencyH.List)
	api.POST("/emergency-stocks", emergencyH.Create)
	api.GET("/sales", salesH.List)

	api.GET("/shifts", attendanceH.Shifts)
	api.GET("/attendance/me", middleware.Permission(db, "attendance.self"), attendanceH.Mine)
	api.POST("/attendance/check-in", middleware.Permission(db, "attendance.self"), attendanceH.CheckIn)
	api.POST("/attendance/check-out", middleware.Permission(db, "attendance.self"), attendanceH.CheckOut)
	api.GET("/attendance", middleware.Permission(db, "attendance.read"), attendanceH.List)
	api.GET("/notifications", middleware.Permission(db, "notification.read"), notificationH.List)
	api.GET("/notifications/unread-count", middleware.Permission(db, "notification.read"), notificationH.UnreadCount)
	api.POST("/notifications/read-all", middleware.Permission(db, "notification.read"), notificationH.ReadAll)
	api.POST("/notifications/:id/read", middleware.Permission(db, "notification.read"), notificationH.Read)
	api.GET("/approval-policies", middleware.Permission(db, "approval.read"), approvalH.Policies)
	api.POST("/approval-policies", middleware.Permission(db, "approval.manage"), approvalH.CreatePolicy)
	api.GET("/approvals/inbox", middleware.Permission(db, "approval.read"), approvalH.Inbox)
	api.GET("/approvals/mine", middleware.Permission(db, "approval.read"), approvalH.Mine)
	api.GET("/approvals/:id", middleware.Permission(db, "approval.read"), approvalH.Detail)
	api.POST("/approvals", middleware.Permission(db, "approval.create"), approvalH.CreateRequest)
	api.POST("/approvals/:id/action", middleware.Permission(db, "approval.action"), approvalH.Action)
	api.GET("/activities/me", middleware.Permission(db, "activity.self"), activityH.Mine)
	api.POST("/activities", middleware.Permission(db, "activity.self"), activityH.Create)
	api.GET("/productivity", middleware.Permission(db, "activity.read"), activityH.Productivity)
	api.GET("/activities/users/:userID", middleware.Permission(db, "activity.read"), activityH.UserActivities)
	api.GET("/discrepancies", discrepancyH.List)
	api.POST("/discrepancies/:id/resolve", middleware.Permission(db, "discrepancy.resolve"), discrepancyH.Resolve)
	api.POST("/sales/:id/reverse", middleware.Permission(db, "report.read"), salesH.Reverse)
	api.GET("/reports/movements.csv", middleware.Permission(db, "report.read"), reportH.MovementCSV)
	api.GET("/audit-logs", middleware.Permission(db, "report.read"), auditH.List)
	api.GET("/operations/dlq", middleware.Permission(db, "ops.manage"), opsH.DLQ)
	api.POST("/operations/dlq/requeue-all", middleware.Permission(db, "ops.manage"), opsH.RequeueAll)
	api.POST("/operations/dlq/:id/requeue", middleware.Permission(db, "ops.manage"), opsH.RequeueOne)
	api.DELETE("/operations/dlq/:id", middleware.Permission(db, "ops.manage"), opsH.DeleteOne)
	api.GET("/webhook-endpoints", middleware.Permission(db, "ops.manage"), webhookH.Endpoints)
	api.POST("/webhook-endpoints", middleware.Permission(db, "ops.manage"), webhookH.CreateEndpoint)
	api.POST("/webhook-endpoints/:id/test", middleware.Permission(db, "ops.manage"), webhookH.Test)
	api.GET("/webhook-deliveries", middleware.Permission(db, "ops.manage"), webhookH.Deliveries)
	api.POST("/webhook-deliveries/:id/retry", middleware.Permission(db, "ops.manage"), webhookH.Retry)
	api.GET("/operations/reconciliation/runs", middleware.Permission(db, "ops.manage"), reconH.Runs)
	api.GET("/operations/reconciliation/issues", middleware.Permission(db, "ops.manage"), reconH.Issues)
	api.POST("/operations/reconciliation/run", middleware.Permission(db, "ops.manage"), reconH.Run)
	api.GET("/operations/inventory-snapshots", middleware.Permission(db, "ops.manage"), reconH.Snapshots)
	api.POST("/operations/inventory-snapshots/run", middleware.Permission(db, "ops.manage"), reconH.SnapshotNow)
	api.GET("/operations/audit-integrity/runs", middleware.Permission(db, "ops.manage"), reconH.AuditRuns)
	api.POST("/operations/audit-integrity/run", middleware.Permission(db, "ops.manage"), reconH.AuditIntegrity)
	port := cfg.AppPort
	if os.Getenv("PORT") != "" {
		port = os.Getenv("PORT")
	}
	srv := &http.Server{Addr: ":" + port, Handler: r, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		log.Printf("API listening :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Printf("shutdown signal received")
	appCancel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("http shutdown: %v", err)
	}
	log.Printf("shutdown complete")
}
