# Stock & Distribution Management System — v7

Full-stack inventory multi-store dengan flow utama:

```text
Supplier → Warehouse → Stock Request → Approval → FEFO Transfer
→ Store Receiving → POS → Stock Control → Reporting → Observability
```

## Stack

- Frontend: Next.js 15 + React + TypeScript + Redux Toolkit
- Backend: Go + Gin + GORM
- Database: PostgreSQL
- Redis: Pub/Sub + distributed lock + background job queue
- Realtime: WebSocket
- Auth: JWT access token + rotating refresh token
- Infra: Docker Compose + Nginx + GitHub Actions
- Monitoring: Prometheus + Grafana
- Migration: versioned SQL migrations via `migrate/migrate`

## Yang baru di v7

### 1. Approval engine sekarang benar-benar terhubung ke transaksi bisnis

`Stock Adjustment`, `Damage Report`, dan `Emergency Stock` otomatis membuat approval request ketika entity dibuat.

```text
Create Adjustment
      ↓
stock_adjustments
      ↓
approval_requests
      ↓
SUPERVISOR
      ↓
OWNER (untuk adjustment)
      ↓
Final approval
      ↓
Inventory mutation
```

Jadi endpoint approval lama yang langsung mem-bypass workflow tidak lagi diregistrasikan di router.

Entity yang terhubung:

```text
STOCK_ADJUSTMENT
DAMAGE_REPORT
EMERGENCY_STOCK
```

`Stock Opname` yang menemukan selisih juga otomatis membuat `StockAdjustment` + approval request.

Final approval dan perubahan stok dijalankan di dalam **database transaction yang sama**. Approval row dan entity bisnis juga dilindungi dengan `SELECT ... FOR UPDATE`.

### 2. Requester mendapat notification hasil approval

Saat approval selesai atau ditolak, requester mendapat persistent notification personal:

```text
APPROVAL_RESULT
├── Approval selesai
└── Approval ditolak
```

Notification tetap muncul di Notification Center dan unread badge.

### 3. Redis background job queue

Alert scheduler sekarang tidak mengeksekusi query alert langsung.

```text
Scheduler
   ↓
Redis List Queue
   ↓
Worker
   ↓
Low Stock Check
Expiry Check
   ↓
Notification
```

Package baru:

```text
backend/internal/queue
```

Queue key default:

```text
stock-distribution:jobs
```

Ini memisahkan scheduling dan execution sehingga worker dapat dipisah menjadi service sendiri pada tahap berikutnya.

### 4. Prometheus metrics

Endpoint:

```text
GET /metrics
```

Format sudah Prometheus text exposition.

Metric utama:

```text
stock_api_requests_total
stock_api_errors_5xx_total
stock_api_request_latency_seconds_sum
```

Endpoint JSON lama dipindah ke:

```text
GET /metrics/json
```

### 5. Grafana dashboard

Jalankan monitoring stack:

```bash
docker compose --profile monitoring up --build
```

Buka:

```text
Prometheus http://localhost:9090
Grafana    http://localhost:3001
```

Login Grafana development:

```text
admin
admin
```

Dashboard `Stock Distribution API` diprovision otomatis.

### 6. Trace correlation

Setiap request sekarang memiliki dua correlation header:

```text
X-Request-ID
X-Trace-ID
```

Structured log menyimpan keduanya:

```json
{
  "level": "info",
  "request_id": "a73c...",
  "trace_id": "ba091e...",
  "method": "POST",
  "path": "/api/v1/approvals/10/action",
  "status": 200,
  "latency_ms": 12,
  "user_id": 1
}
```

`X-Trace-ID` merupakan lightweight trace correlation dan disiapkan agar mudah diganti ke full OpenTelemetry exporter pada fase berikutnya.

### 7. Versioned migration

Folder baru:

```text
backend/migrations/
├── 000001_v7_indexes.up.sql
└── 000001_v7_indexes.down.sql
```

Jalankan:

```bash
make migrate-up
```

Rollback satu migration:

```bash
make migrate-down
```

Project ini masih mempertahankan GORM `AutoMigrate` untuk bootstrap tabel awal. Untuk production, migration SQL versioned menjadi jalur perubahan schema bertahap.

### 8. Integration + race-condition test

Integration suite menggunakan PostgreSQL dan Redis nyata.

```bash
docker compose up -d postgres redis
cd backend
RUN_INTEGRATION=1 go test ./integration -v
```

Test penting:

```text
TestConcurrentStockCannotGoNegative
```

Scenario:

```text
Initial stock = 10
25 concurrent transactions melakukan -1

Expected:
10 success
15 gagal aman
final stock = 0
```

Ada juga k6 scenario:

```text
tests/load/approval-race.js
tests/load/stock-race.js
```

### 9. CI lebih lengkap

GitHub Actions sekarang menjalankan tiga job:

```text
backend
├── go test ./...
└── go vet ./...

frontend
└── npm run build

integration
├── PostgreSQL service
├── Redis service
└── RUN_INTEGRATION=1 go test ./integration -v
```

## Menjalankan project

```bash
cd stock-distribution-system
docker compose up --build
```

Akses:

```text
Frontend   http://localhost:3000
Backend    http://localhost:8080
PostgreSQL localhost:5432
Redis      localhost:6379
```

Login default:

```text
admin@example.com
admin123

store1@example.com
store2@example.com
store3@example.com
store4@example.com
password: store123
```

## Monitoring stack

```bash
make monitoring
```

atau:

```bash
docker compose --profile monitoring up --build
```

Frontend memiliki halaman:

```text
Monitoring → Operations
```

untuk melihat request count, 5xx count, average latency, dan URL Prometheus/Grafana.

## Flow approval v7

### Stock adjustment

```text
STORE_STAFF
  ↓
POST /adjustments
  ↓
PENDING_APPROVAL
  ↓
Approval request otomatis
  ↓
SUPERVISOR approve
  ↓
OWNER approve
  ↓
ChangeStock()
  ↓
COMPLETED
```

### Damage report

```text
STORE_STAFF
  ↓
POST /damages
  ↓
Approval request otomatis
  ↓
SUPERVISOR approve
  ↓
DAMAGE movement dibuat
  ↓
COMPLETED
```

### Emergency stock

Emergency stock masih memindahkan barang segera karena sifatnya emergency.

```text
WAREHOUSE → STORE
        ↓
PENDING_VERIFICATION
        ↓
Approval request
        ↓
SUPERVISOR
   ┌────┴────┐
APPROVE    REJECT
   ↓          ↓
VERIFIED    reverse stock
```

## API approval

Approval inbox:

```http
GET /api/v1/approvals/inbox
```

Approve:

```http
POST /api/v1/approvals/:id/action
Content-Type: application/json

{
  "action": "APPROVE",
  "notes": "Sudah diverifikasi"
}
```

Reject:

```json
{
  "action": "REJECT",
  "notes": "Jumlah fisik tidak sesuai"
}
```

## Development validation

Backend:

```bash
cd backend
go mod tidy
go test ./...
```

Frontend:

```bash
cd frontend
npm install
npm run build
```

Di environment pembuat artifact ini full compile tidak dapat diselesaikan karena Go module registry tidak tersedia dan project versi sebelumnya tidak membawa `go.sum` lengkap. Semua source Go yang berubah sudah dijalankan melalui `gofmt`.

## v8 resilience additions

- `Idempotency-Key` support on authenticated mutation endpoints; repeated successful requests replay the original response.
- Transactional-outbox foundation (`outbox_events`) for reliable post-commit event delivery.
- Redis queue retry metadata and dead-letter queue (`stock-distribution:jobs:dlq`).
- Kubernetes/container-friendly `/health/live` and dependency-aware `/health/ready` probes.
- Versioned migration `000002_v8_resilience` for idempotency/outbox tables.
- PostgreSQL backup/restore runbook in `backend/internal/backup/README.md`.
- k6 transfer concurrency scenario in `tests/load/transfer-concurrency.js`.

Example idempotent mutation:

```bash
curl -X POST http://localhost:8080/api/v1/stock-requests \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: stock-request-20260810-001" \
  -d '{"store_id":1,"reason":"restock","items":[{"product_id":1,"quantity":24}]}'
```

## v9 - Operations & Reliability

Tambahan v9:

- Authenticated WebSocket (`/ws?token=<access_token>`) dengan target event per user/role/store.
- Idempotency conflict detection berbasis SHA-256 request hash. Key yang sama + payload berbeda menghasilkan HTTP 409.
- Admin Dead Letter Queue API dan halaman `/dlq`, termasuk requeue semua job.
- Graceful HTTP + worker shutdown saat SIGINT/SIGTERM.
- Migration `000003_v9_operations` untuk request hash dan hot-path indexes.
- Optional automated PostgreSQL backup container (`docker compose --profile backup up -d backup`) dengan retention 7 hari.

### Test idempotency conflict

Kirim mutation dua kali memakai `Idempotency-Key` yang sama. Payload identik akan replay response lama dengan `Idempotency-Replayed: true`. Payload berbeda akan ditolak `409 Conflict`.

### Dead letter queue

Endpoint owner/supervisor:

- `GET /api/v1/operations/dlq`
- `POST /api/v1/operations/dlq/requeue-all`

### Automated backup

```bash
docker compose --profile backup up -d backup
```

Backup tersimpan di named volume `postgres_backups` setiap 6 jam.


## v10 - Production Observability & Delivery Safety

Tambahan v10:

- OTLP/HTTP trace export dari Go API ke OpenTelemetry Collector lalu Grafana Tempo.
- W3C-compatible trace correlation via `X-Trace-ID`/`traceparent`.
- PostgreSQL/GORM operation metrics, slow-query counter/logging, dan connection-pool metrics di `/metrics`.
- DLQ job sekarang punya UUID dan mendukung retry/delete per job.
- Outbox state machine: `PENDING/FAILED -> PROCESSING -> QUEUED`, exponential retry metadata, dan `SKIP LOCKED` untuk dispatcher multi-instance.
- Outbound webhook endpoint + delivery log + signed delivery + retry.
- Versioned API error payload dengan stable `error.code`, request ID, dan trace ID.
- Migration `000004_v10_production`.
- E2E script core flow `Receiving -> Request -> Approve -> Transfer -> Receive -> Inventory`.
- Kubernetes deployment examples dengan rolling update, readiness/liveness probe, resource requests/limits.

### Tracing

```bash
OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318 docker compose --profile monitoring up --build
```

Atau cukup `make monitoring`. Akses Grafana di `http://localhost:3001`, lalu pilih datasource **Tempo** untuk mencari trace. Prometheus tetap tersedia di `http://localhost:9090`.

### Slow query / pool metrics

`SLOW_QUERY_MS=200` menentukan threshold. Metrics baru:

```text
stock_db_queries_total
stock_db_slow_queries_total
stock_db_query_latency_seconds_sum
stock_db_pool_open_connections
stock_db_pool_in_use_connections
stock_db_pool_idle_connections
```

### Per-job DLQ operation

```http
POST   /api/v1/operations/dlq/:id/requeue
DELETE /api/v1/operations/dlq/:id
```

### Outbound webhook

```http
GET  /api/v1/webhook-endpoints
POST /api/v1/webhook-endpoints
POST /api/v1/webhook-endpoints/:id/test
GET  /api/v1/webhook-deliveries
POST /api/v1/webhook-deliveries/:id/retry
```

Webhook dikirim dengan `X-Webhook-Signature` HMAC-SHA256 bila secret diisi.

### API error contract

Contoh response error v10:

```json
{
  "success": false,
  "error": {
    "code": "API_V1_CONFLICT",
    "message": "request conflict"
  },
  "message": "request conflict",
  "request_id": "...",
  "trace_id": "..."
}
```

### E2E core flow

```bash
./tests/e2e/full-flow.sh
```

### Kubernetes

Contoh manifest ada di `deploy/k8s/`. Ganti secret, image GHCR, domain, dan gunakan PostgreSQL/Redis managed/HA sebelum production nyata.

## v11 - Event-Driven Operations

V11 memisahkan proses HTTP API dan background worker menjadi dua process/container berbeda. API fokus melayani request, sedangkan `cmd/worker` menjalankan outbox dispatcher, Redis job consumer, scheduler maintenance, webhook fan-out, inventory reconciliation, daily inventory snapshot, dan audit-integrity checks.

Domain events yang sudah dipublish melalui transactional outbox antara lain `stock.updated`, `transfer.received`, `sale.created`, `sale.reversed`, dan `NOTIFICATION_CREATED`. Webhook endpoint sekarang bisa subscribe ke event tertentu dengan field `events`, misalnya `['stock.updated','sale.created']`, atau `['*']` untuk semua domain event.

Operasional baru tersedia di `/api/v1/operations/reconciliation/*`, `/api/v1/operations/inventory-snapshots/*`, dan `/api/v1/operations/audit-integrity/*`. Halaman frontend `/reconciliation` menyediakan tombol manual run untuk troubleshooting dan validasi.

Worker scheduler menjalankan low-stock alert tiap 15 menit, inventory-vs-ledger reconciliation tiap 1 jam, audit-integrity check tiap 6 jam, dan daily closing inventory snapshot pukul 23:55 waktu container.

### Reliability detail v11

Redis queue sekarang memakai processing/in-flight list (`BRPOPLPUSH`) dan explicit ACK. Jika worker crash setelah mengambil job tetapi sebelum ACK, job pada processing list akan direcover kembali saat worker service start. Ini mengurangi risiko job hilang dibanding destructive `BLPOP` biasa.

Scheduler memakai Redis distributed lock sehingga beberapa replica worker tidak menjadwalkan maintenance job yang sama pada tick yang sama. Webhook delivery menyimpan `outbox_id` dan memiliki unique guard per endpoint+outbox event sehingga retry outbox tidak membuat delivery duplikat untuk event yang sama.

Audit log baru bersifat tamper-evident menggunakan SHA-256 hash chain (`prev_hash` + `hash`). Audit rows dari versi <= v10 akan dianggap legacy/unverified oleh integrity checker sampai dilakukan strategi backfill/migration yang disengaja.
