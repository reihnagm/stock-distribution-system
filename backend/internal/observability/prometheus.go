package observability

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

var prometheusRequests uint64
var prometheusErrors uint64
var prometheusLatencyNs uint64

func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		atomic.AddUint64(&prometheusRequests, 1)
		atomic.AddUint64(&prometheusLatencyNs, uint64(time.Since(start)))
		if c.Writer.Status() >= 500 {
			atomic.AddUint64(&prometheusErrors, 1)
		}
	}
}

// Prometheus exposes a text-format endpoint that Prometheus can scrape.
func Prometheus(c *gin.Context) {
	total := atomic.LoadUint64(&prometheusRequests)
	errors := atomic.LoadUint64(&prometheusErrors)
	latency := atomic.LoadUint64(&prometheusLatencyNs)
	dbTotal := atomic.LoadUint64(&dbQueryTotal)
	slow := atomic.LoadUint64(&slowQueries)
	dbLatency := atomic.LoadUint64(&dbQueryLatencyNs)
	open, inUse, idle := 0, 0, 0
	if sqlPool != nil {
		st := sqlPool.Stats()
		open, inUse, idle = st.OpenConnections, st.InUse, st.Idle
	}
	c.Header("Content-Type", "text/plain; version=0.0.4")
	c.String(http.StatusOK, fmt.Sprintf(`# HELP stock_api_requests_total Total HTTP requests processed.
# TYPE stock_api_requests_total counter
stock_api_requests_total %d
# HELP stock_api_errors_5xx_total Total 5xx responses.
# TYPE stock_api_errors_5xx_total counter
stock_api_errors_5xx_total %d
# HELP stock_api_request_latency_seconds_sum Cumulative request latency.
# TYPE stock_api_request_latency_seconds_sum counter
stock_api_request_latency_seconds_sum %.6f
# HELP stock_db_queries_total Total database operations observed.
# TYPE stock_db_queries_total counter
stock_db_queries_total %d
# HELP stock_db_slow_queries_total Database operations slower than configured threshold.
# TYPE stock_db_slow_queries_total counter
stock_db_slow_queries_total %d
# HELP stock_db_query_latency_seconds_sum Cumulative observed DB operation latency.
# TYPE stock_db_query_latency_seconds_sum counter
stock_db_query_latency_seconds_sum %.6f
# HELP stock_db_pool_open_connections Current open SQL connections.
# TYPE stock_db_pool_open_connections gauge
stock_db_pool_open_connections %d
# HELP stock_db_pool_in_use_connections Current in-use SQL connections.
# TYPE stock_db_pool_in_use_connections gauge
stock_db_pool_in_use_connections %d
# HELP stock_db_pool_idle_connections Current idle SQL connections.
# TYPE stock_db_pool_idle_connections gauge
stock_db_pool_idle_connections %d
`, total, errors, float64(latency)/float64(time.Second), dbTotal, slow, float64(dbLatency)/float64(time.Second), open, inUse, idle))
}
