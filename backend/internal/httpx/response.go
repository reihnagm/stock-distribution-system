package httpx

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

func OK(c *gin.Context, data any) { c.JSON(http.StatusOK, gin.H{"success": true, "data": data}) }
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": data})
}
func Error(c *gin.Context, status int, message string) {
	ErrorCode(c, status, defaultCode(status), message, nil)
}
func ErrorCode(c *gin.Context, status int, code, message string, details any) {
	body := gin.H{"success": false, "error": gin.H{"code": code, "message": message}, "message": message}
	if details != nil {
		body["error"].(gin.H)["details"] = details
	}
	if rid := c.GetString("request_id"); rid != "" {
		body["request_id"] = rid
	}
	if tid := c.GetString("trace_id"); tid != "" {
		body["trace_id"] = tid
	}
	c.AbortWithStatusJSON(status, body)
}
func defaultCode(status int) string {
	switch status {
	case 400:
		return "API_V1_BAD_REQUEST"
	case 401:
		return "API_V1_UNAUTHORIZED"
	case 403:
		return "API_V1_FORBIDDEN"
	case 404:
		return "API_V1_NOT_FOUND"
	case 409:
		return "API_V1_CONFLICT"
	case 422:
		return "API_V1_VALIDATION_ERROR"
	case 429:
		return "API_V1_RATE_LIMITED"
	case 503:
		return "API_V1_DEPENDENCY_UNAVAILABLE"
	default:
		if status >= 500 {
			return "API_V1_INTERNAL_ERROR"
		}
		return strings.ToUpper(fmt.Sprintf("API_V1_HTTP_%d", status))
	}
}
