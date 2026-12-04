package observability

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

var requestCount uint64
var errorCount uint64
var totalLatencyMs uint64

type bucket struct {
	Count int
	Reset time.Time
}

type Limiter struct {
	mu        sync.Mutex
	perMinute int
	items     map[string]bucket
}

func NewLimiter(perMinute int) *Limiter {
	return &Limiter{perMinute: perMinute, items: map[string]bucket{}}
}

func (l *Limiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/health" || c.Request.URL.Path == "/metrics" {
			c.Next()
			return
		}
		key := c.ClientIP()
		now := time.Now()
		l.mu.Lock()
		b := l.items[key]
		if now.After(b.Reset) {
			b = bucket{Reset: now.Add(time.Minute)}
		}
		if b.Count >= l.perMinute {
			l.mu.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": true, "message": "rate limit exceeded"})
			return
		}
		b.Count++
		l.items[key] = b
		l.mu.Unlock()
		c.Next()
	}
}

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = newRequestID()
		}
		c.Set("request_id", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		atomic.AddUint64(&requestCount, 1)
		atomic.AddUint64(&totalLatencyMs, uint64(latency.Milliseconds()))
		if c.Writer.Status() >= 500 {
			atomic.AddUint64(&errorCount, 1)
		}
		entry := map[string]any{
			"level": "info", "request_id": requestID, "trace_id": c.GetString("trace_id"), "method": c.Request.Method,
			"path": c.Request.URL.Path, "status": c.Writer.Status(), "latency_ms": latency.Milliseconds(),
			"client_ip": c.ClientIP(), "user_id": c.GetUint("user_id"), "time": time.Now().Format(time.RFC3339),
		}
		b, _ := json.Marshal(entry)
		log.Println(string(b))
	}
}

func Metrics(c *gin.Context) {
	req := atomic.LoadUint64(&requestCount)
	err := atomic.LoadUint64(&errorCount)
	lat := atomic.LoadUint64(&totalLatencyMs)
	avg := uint64(0)
	if req > 0 {
		avg = lat / req
	}
	c.JSON(200, gin.H{"requests_total": req, "errors_5xx_total": err, "avg_latency_ms": avg, "timestamp": time.Now()})
}

func newRequestID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000")
	}
	return hex.EncodeToString(b)
}
