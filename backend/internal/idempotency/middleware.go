package idempotency

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
)

type bodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func requestHash(c *gin.Context) (string, error) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return "", err
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	payload := c.Request.Method + "\n" + c.FullPath() + "\n" + string(body)
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:]), nil
}

// Middleware prevents duplicate authenticated mutation requests. A repeated key
// is only replayed when the method, route and request body are identical.
func Middleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		key := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
		if key == "" {
			c.Next()
			return
		}
		if len(key) > 128 {
			httpx.Error(c, http.StatusBadRequest, "Idempotency-Key terlalu panjang")
			return
		}
		hash, err := requestHash(c)
		if err != nil {
			httpx.Error(c, http.StatusBadRequest, "request body tidak dapat dibaca")
			return
		}
		uid, _ := c.Get("user_id")
		userID, _ := uid.(uint)
		var rec database.IdempotencyRecord
		if err := db.Where("user_id=? AND idempotency_key=?", userID, key).First(&rec).Error; err == nil {
			if rec.RequestHash != "" && rec.RequestHash != hash {
				httpx.Error(c, http.StatusConflict, "Idempotency-Key sudah digunakan untuk request yang berbeda")
				c.Abort()
				return
			}
			c.Header("Idempotency-Replayed", "true")
			c.Data(rec.StatusCode, rec.ContentType, []byte(rec.ResponseBody))
			c.Abort()
			return
		}
		bw := &bodyWriter{ResponseWriter: c.Writer, body: bytes.NewBuffer(nil)}
		c.Writer = bw
		c.Next()
		if c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			row := database.IdempotencyRecord{
				UserID:         userID,
				IdempotencyKey: key,
				RequestHash:    hash,
				Method:         c.Request.Method,
				Path:           c.FullPath(),
				StatusCode:     c.Writer.Status(),
				ContentType:    c.Writer.Header().Get("Content-Type"),
				ResponseBody:   bw.body.String(),
				ExpiresAt:      time.Now().Add(24 * time.Hour),
			}
			_ = db.Create(&row).Error
		}
	}
}
