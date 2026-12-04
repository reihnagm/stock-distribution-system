package observability

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// OTLPHTTP exports one server span per HTTP request using OTLP/HTTP JSON.
// This keeps the example self-contained while remaining compatible with an
// OpenTelemetry Collector OTLP/HTTP receiver.
func OTLPHTTP(endpoint, service string) gin.HandlerFunc {
	endpoint = strings.TrimRight(endpoint, "/")
	client := &http.Client{Timeout: 2 * time.Second}
	return func(c *gin.Context) {
		start := time.Now()
		spanID := randomHex(8)
		c.Set("span_id", spanID)
		traceID := c.GetString("trace_id")
		if traceID == "" {
			traceID = randomHex(16)
		}
		c.Writer.Header().Set("traceparent", "00-"+traceID+"-"+spanID+"-01")
		c.Next()

		if endpoint == "" {
			return
		}

		span := map[string]any{
			"traceId":           traceID,
			"spanId":            spanID,
			"name":              c.Request.Method + " " + c.FullPath(),
			"kind":              2,
			"startTimeUnixNano": fmt.Sprintf("%d", start.UnixNano()),
			"endTimeUnixNano":   fmt.Sprintf("%d", time.Now().UnixNano()),
			"attributes": []any{
				attr("http.request.method", c.Request.Method),
				attr("url.path", c.Request.URL.Path),
				attrInt("http.response.status_code", c.Writer.Status()),
			},
			"status": map[string]any{"code": statusCode(c.Writer.Status())},
		}
		payload := map[string]any{
			"resourceSpans": []any{map[string]any{
				"resource": map[string]any{"attributes": []any{attr("service.name", service)}},
				"scopeSpans": []any{map[string]any{
					"scope": map[string]any{"name": "stock-distribution/http"},
					"spans": []any{span},
				}},
			}},
		}
		b, _ := json.Marshal(payload)
		go func() {
			req, _ := http.NewRequest(http.MethodPost, endpoint+"/v1/traces", bytes.NewReader(b))
			req.Header.Set("Content-Type", "application/json")
			if resp, err := client.Do(req); err == nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
		}()
	}
}

func attr(k, v string) map[string]any {
	return map[string]any{"key": k, "value": map[string]any{"stringValue": v}}
}
func attrInt(k string, v int) map[string]any {
	return map[string]any{"key": k, "value": map[string]any{"intValue": v}}
}
func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
func statusCode(status int) int {
	if status >= 500 {
		return 2
	}
	return 1
}
