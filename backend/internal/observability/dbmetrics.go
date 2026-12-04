package observability

import (
	"database/sql"
	"encoding/json"
	"log"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
)

var slowQueries uint64
var dbQueryTotal uint64
var dbQueryLatencyNs uint64
var sqlPool *sql.DB

const dbTimerKey = "obs:db:start"

func InitDBMetrics(db *gorm.DB, slowThreshold time.Duration) {
	pool, err := db.DB()
	if err == nil {
		sqlPool = pool
	}
	before := func(tx *gorm.DB) { tx.InstanceSet(dbTimerKey, time.Now()) }
	after := func(op string) func(*gorm.DB) {
		return func(tx *gorm.DB) {
			v, ok := tx.InstanceGet(dbTimerKey)
			if !ok {
				return
			}
			start, ok := v.(time.Time)
			if !ok {
				return
			}
			d := time.Since(start)
			atomic.AddUint64(&dbQueryTotal, 1)
			atomic.AddUint64(&dbQueryLatencyNs, uint64(d))
			if d >= slowThreshold {
				atomic.AddUint64(&slowQueries, 1)
				entry := map[string]any{"level": "warn", "event": "slow_query", "operation": op, "duration_ms": d.Milliseconds(), "rows": tx.RowsAffected}
				if tx.Statement != nil {
					entry["table"] = tx.Statement.Table
				}
				b, _ := json.Marshal(entry)
				log.Println(string(b))
			}
		}
	}
	_ = db.Callback().Query().Before("gorm:query").Register("obs:before_query", before)
	_ = db.Callback().Query().After("gorm:after_query").Register("obs:after_query", after("query"))
	_ = db.Callback().Create().Before("gorm:create").Register("obs:before_create", before)
	_ = db.Callback().Create().After("gorm:after_create").Register("obs:after_create", after("create"))
	_ = db.Callback().Update().Before("gorm:update").Register("obs:before_update", before)
	_ = db.Callback().Update().After("gorm:after_update").Register("obs:after_update", after("update"))
	_ = db.Callback().Delete().Before("gorm:delete").Register("obs:before_delete", before)
	_ = db.Callback().Delete().After("gorm:after_delete").Register("obs:after_delete", after("delete"))
}
