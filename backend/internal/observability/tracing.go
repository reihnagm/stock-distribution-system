package observability

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	"github.com/gin-gonic/gin"
)

// TraceContext accepts an upstream W3C traceparent when present, otherwise
// generates a 16-byte trace id. X-Trace-ID remains exposed for easier support
// and audit correlation in the UI/logs.
func TraceContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := traceIDFromTraceparent(c.GetHeader("traceparent"))
		if traceID == "" {
			traceID = c.GetHeader("X-Trace-ID")
		}
		if len(traceID) != 32 {
			b := make([]byte, 16)
			_, _ = rand.Read(b)
			traceID = hex.EncodeToString(b)
		}
		c.Set("trace_id", traceID)
		c.Writer.Header().Set("X-Trace-ID", traceID)
		c.Next()
	}
}

func traceIDFromTraceparent(v string) string {
	parts := strings.Split(v, "-")
	if len(parts) != 4 || len(parts[1]) != 32 || parts[1] == strings.Repeat("0", 32) {
		return ""
	}
	if _, err := hex.DecodeString(parts[1]); err != nil {
		return ""
	}
	return parts[1]
}
