package sales

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"stock-distribution/backend/internal/inventory"
	"stock-distribution/backend/internal/lock"
	"stock-distribution/backend/internal/outbox"
	"stock-distribution/backend/internal/realtime"
)

type Handler struct {
	db       *gorm.DB
	inv      *inventory.Service
	secret   string
	notifier *realtime.Notifier
	locker   *lock.Service
}

func NewHandler(db *gorm.DB, inv *inventory.Service, secret string, n *realtime.Notifier, locker *lock.Service) *Handler {
	return &Handler{db: db, inv: inv, secret: secret, notifier: n, locker: locker}
}

var errDuplicateWebhook = errors.New("duplicate webhook")

type pawoonPayload struct {
	ID          string     `json:"id"`
	InvoiceNo   string     `json:"invoice_no"`
	StoreID     uint       `json:"store_id"`
	TotalAmount int64      `json:"total_amount"`
	Status      string     `json:"status"`
	SoldAt      *time.Time `json:"sold_at"`
	Items       []struct {
		SKU       string `json:"sku"`
		Quantity  int64  `json:"quantity"`
		UnitPrice int64  `json:"unit_price"`
	} `json:"items"`
}

func (h *Handler) PawoonWebhook(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		httpx.Error(c, 400, "invalid body")
		return
	}
	if h.secret != "" {
		sig := c.GetHeader("X-Webhook-Signature")
		mac := hmac.New(sha256.New, []byte(h.secret))
		mac.Write(body)
		expected := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(sig), []byte(expected)) {
			httpx.Error(c, http.StatusUnauthorized, "invalid webhook signature")
			return
		}
	}
	var p pawoonPayload
	if err := json.Unmarshal(body, &p); err != nil || p.ID == "" || p.StoreID == 0 {
		httpx.Error(c, 400, "payload webhook tidak valid")
		return
	}
	var sale database.Sale
	err = h.locker.WithLock(c.Request.Context(), "pawoon:"+p.ID, 30*time.Second, func() error {
		var count int64
		h.db.Model(&database.WebhookEvent{}).Where("provider=? AND external_id=?", "PAWOON", p.ID).Count(&count)
		if count > 0 {
			return errDuplicateWebhook
		}
		soldAt := time.Now()
		if p.SoldAt != nil {
			soldAt = *p.SoldAt
		}
		sale = database.Sale{ExternalID: p.ID, Source: "PAWOON", StoreID: p.StoreID, InvoiceNo: p.InvoiceNo, TotalAmount: p.TotalAmount, Status: "COMPLETED", SoldAt: soldAt}
		return h.db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(&database.WebhookEvent{Provider: "PAWOON", ExternalID: p.ID, Payload: string(body)}).Error; err != nil {
				return err
			}
			if err := tx.Create(&sale).Error; err != nil {
				return err
			}
			for _, it := range p.Items {
				var prod database.Product
				if err := tx.Where("sku=?", it.SKU).First(&prod).Error; err != nil {
					return fmt.Errorf("SKU %s tidak ditemukan", it.SKU)
				}
				allocs, err := h.inv.AllocateFEFO(tx, "STORE", p.StoreID, prod.ID, it.Quantity)
				if err != nil {
					return fmt.Errorf("stock SKU %s: %w", it.SKU, err)
				}
				for _, a := range allocs {
					row := database.SaleItem{SaleID: sale.ID, ProductID: prod.ID, BatchID: a.BatchID, Quantity: a.Quantity, UnitPrice: it.UnitPrice}
					if err := tx.Create(&row).Error; err != nil {
						return err
					}
					if err := h.inv.ChangeStock(tx, "STORE", p.StoreID, prod.ID, a.BatchID, -a.Quantity, "SALE", "sale", sale.ID, 0); err != nil {
						return err
					}
					sale.Items = append(sale.Items, row)
				}
			}
			if err := audit.Write(tx, 0, "PAWOON_SALE_IMPORTED", "sale", sale.ID, map[string]any{"external_id": p.ID, "invoice_no": p.InvoiceNo}); err != nil {
				return err
			}
			return outbox.Add(tx, "sale.created", map[string]any{"sale_id": sale.ID, "external_id": p.ID, "invoice_no": p.InvoiceNo, "store_id": p.StoreID, "total_amount": p.TotalAmount})
		})
	})
	if err == errDuplicateWebhook {
		httpx.OK(c, map[string]any{"duplicate": true})
		return
	}
	if err != nil {
		httpx.Error(c, 409, err.Error())
		return
	}
	httpx.Created(c, sale)
}
func (h *Handler) List(c *gin.Context) {
	var rows []database.Sale
	q := h.db.Preload("Items").Order("sold_at desc")
	if v := c.Query("store_id"); v != "" {
		q = q.Where("store_id=?", v)
	}
	q.Find(&rows)
	httpx.OK(c, rows)
}

type reverseRequest struct {
	Reason string `json:"reason" binding:"required"`
}

func (h *Handler) Reverse(c *gin.Context) {
	var req reverseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	var sale database.Sale
	if err := h.db.Preload("Items").First(&sale, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "sale tidak ditemukan")
		return
	}
	if sale.Status == "REFUNDED" || sale.Status == "VOIDED" {
		httpx.Error(c, 409, "sale sudah direversal")
		return
	}
	uid := c.GetUint("user_id")
	err := h.db.Transaction(func(tx *gorm.DB) error {
		for _, it := range sale.Items {
			if err := h.inv.ChangeStock(tx, "STORE", sale.StoreID, it.ProductID, it.BatchID, it.Quantity, "SALE_REVERSAL", "sale", sale.ID, uid); err != nil {
				return err
			}
		}
		if err := tx.Model(&sale).Update("status", "REFUNDED").Error; err != nil {
			return err
		}
		if err := audit.Write(tx, uid, "SALE_REVERSED", "sale", sale.ID, map[string]any{"reason": req.Reason}); err != nil {
			return err
		}
		return outbox.Add(tx, "sale.reversed", map[string]any{"sale_id": sale.ID, "store_id": sale.StoreID, "reason": req.Reason})
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	sale.Status = "REFUNDED"
	httpx.OK(c, sale)
}
