package dashboard

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }
func (h *Handler) Summary(c *gin.Context) {
	var warehouseStock, storeStock int64
	h.db.Model(&database.InventoryStock{}).Where("location_type='WAREHOUSE'").Select("COALESCE(SUM(quantity),0)").Scan(&warehouseStock)
	h.db.Model(&database.InventoryStock{}).Where("location_type='STORE'").Select("COALESCE(SUM(quantity),0)").Scan(&storeStock)
	var storeStocks []struct {
		StoreID  uint   `json:"store_id"`
		Code     string `json:"code"`
		Name     string `json:"name"`
		Quantity int64  `json:"quantity"`
		LowStock int64  `json:"low_stock"`
	}
	h.db.Raw(`
		SELECT
			st.id AS store_id,
			st.code,
			st.name,
			COALESCE(SUM(s.quantity), 0) AS quantity,
			COUNT(DISTINCT CASE WHEN x.qty <= p.min_stock THEN p.id END) AS low_stock
		FROM stores st
		LEFT JOIN inventory_stocks s ON s.location_type = 'STORE' AND s.location_id = st.id
		LEFT JOIN products p ON p.id = s.product_id
		LEFT JOIN (
			SELECT location_id, product_id, SUM(quantity) AS qty
			FROM inventory_stocks
			WHERE location_type = 'STORE'
			GROUP BY location_id, product_id
		) x ON x.location_id = st.id AND x.product_id = p.id
		GROUP BY st.id, st.code, st.name
		ORDER BY st.code
	`).Scan(&storeStocks)
	var requested, transit, discrepancy, pendingAdj, pendingDamage, pendingEmergency, lowStock, expiring, salesToday int64
	h.db.Model(&database.StockRequest{}).Where("status='REQUESTED'").Count(&requested)
	h.db.Model(&database.StockTransfer{}).Where("status='IN_TRANSIT'").Count(&transit)
	h.db.Model(&database.StockTransfer{}).Where("status='DISCREPANCY'").Count(&discrepancy)
	h.db.Model(&database.StockAdjustment{}).Where("status='PENDING_APPROVAL'").Count(&pendingAdj)
	h.db.Model(&database.DamageReport{}).Where("status='PENDING_APPROVAL'").Count(&pendingDamage)
	h.db.Model(&database.EmergencyStock{}).Where("status='PENDING_VERIFICATION'").Count(&pendingEmergency)
	h.db.Model(&database.Sale{}).Where("sold_at >= CURRENT_DATE").Select("COALESCE(SUM(total_amount),0)").Scan(&salesToday)
	h.db.Raw("SELECT COUNT(*) FROM (SELECT s.location_type,s.location_id,s.product_id,SUM(s.quantity) qty,p.min_stock FROM inventory_stocks s JOIN products p ON p.id=s.product_id GROUP BY s.location_type,s.location_id,s.product_id,p.min_stock HAVING SUM(s.quantity)<=p.min_stock) x").Scan(&lowStock)
	h.db.Raw("SELECT COUNT(DISTINCT s.batch_id) FROM inventory_stocks s JOIN product_batches b ON b.id=s.batch_id WHERE s.quantity>0 AND b.expired_at IS NOT NULL AND b.expired_at <= NOW()+interval '30 day'").Scan(&expiring)
	httpx.OK(c, gin.H{"warehouse_stock": warehouseStock, "store_stock": storeStock, "store_stocks": storeStocks, "pending_requests": requested, "in_transit": transit, "discrepancy": discrepancy, "pending_adjustments": pendingAdj, "pending_damage": pendingDamage, "pending_emergency": pendingEmergency, "sales_today": salesToday, "low_stock": lowStock, "expiring_30_days": expiring})
}
