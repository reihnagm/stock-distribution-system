package master

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) hasRows(model any, query string, args ...any) bool {
	var total int64
	h.db.Model(model).Where(query, args...).Count(&total)
	return total > 0
}

func normalizeCode(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}

func normalizeName(value string) string {
	return strings.TrimSpace(value)
}

func (h *Handler) Products(c *gin.Context) {
	var rows []database.Product
	h.db.Order("id desc").Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) CreateProduct(c *gin.Context) {
	var p database.Product
	if err := c.ShouldBindJSON(&p); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	p.SKU = strings.ToUpper(strings.TrimSpace(p.SKU))
	p.Name = strings.TrimSpace(p.Name)
	p.BaseUnit = strings.ToUpper(strings.TrimSpace(p.BaseUnit))
	if p.SKU == "" || p.Name == "" {
		httpx.Error(c, 400, "SKU dan nama produk wajib diisi")
		return
	}
	if p.MinStock < 0 {
		httpx.Error(c, 400, "minimum stock tidak boleh minus")
		return
	}
	if p.BaseUnit == "" {
		p.BaseUnit = "PCS"
	}
	if err := h.db.Create(&p).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, p)
}
func (h *Handler) UpdateProduct(c *gin.Context) {
	var req struct {
		SKU      string `json:"sku"`
		Name     string `json:"name"`
		BaseUnit string `json:"base_unit"`
		MinStock int64  `json:"min_stock"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	req.SKU = strings.ToUpper(strings.TrimSpace(req.SKU))
	req.Name = strings.TrimSpace(req.Name)
	req.BaseUnit = strings.ToUpper(strings.TrimSpace(req.BaseUnit))
	if req.SKU == "" || req.Name == "" {
		httpx.Error(c, 400, "SKU dan nama produk wajib diisi")
		return
	}
	if req.MinStock < 0 {
		httpx.Error(c, 400, "minimum stock tidak boleh minus")
		return
	}
	if req.BaseUnit == "" {
		req.BaseUnit = "PCS"
	}
	var p database.Product
	if err := h.db.First(&p, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "product tidak ditemukan")
		return
	}
	p.SKU = req.SKU
	p.Name = req.Name
	p.BaseUnit = req.BaseUnit
	p.MinStock = req.MinStock
	if err := h.db.Save(&p).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, p)
}
func (h *Handler) DeleteProduct(c *gin.Context) {
	var row database.Product
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "product tidak ditemukan")
		return
	}
	productID := row.ID
	if h.hasRows(&database.ProductUnit{}, "product_id=?", productID) ||
		h.hasRows(&database.ProductBatch{}, "product_id=?", productID) ||
		h.hasRows(&database.InventoryStock{}, "product_id=?", productID) ||
		h.hasRows(&database.InventoryMovement{}, "product_id=?", productID) ||
		h.hasRows(&database.SupplierReceivingItem{}, "product_id=?", productID) ||
		h.hasRows(&database.StockRequestItem{}, "product_id=?", productID) ||
		h.hasRows(&database.StockTransferItem{}, "product_id=?", productID) ||
		h.hasRows(&database.StockAdjustmentItem{}, "product_id=?", productID) ||
		h.hasRows(&database.StockOpnameItem{}, "product_id=?", productID) ||
		h.hasRows(&database.DamageReportItem{}, "product_id=?", productID) ||
		h.hasRows(&database.EmergencyStockItem{}, "product_id=?", productID) ||
		h.hasRows(&database.SaleItem{}, "product_id=?", productID) {
		httpx.Error(c, 409, "product sudah dipakai transaksi/stock, tidak bisa dihapus")
		return
	}
	if err := h.db.Delete(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, gin.H{"deleted": true})
}
func (h *Handler) Stores(c *gin.Context) {
	var rows []database.Store
	h.db.Order("id").Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) CreateStore(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	if req.Name == "" || req.Code == "" {
		httpx.Error(c, 400, "nama dan kode store wajib diisi")
		return
	}
	row := database.Store{Name: req.Name, Code: req.Code}
	if err := h.db.Create(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, row)
}
func (h *Handler) UpdateStore(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	if req.Name == "" || req.Code == "" {
		httpx.Error(c, 400, "nama dan kode store wajib diisi")
		return
	}
	var row database.Store
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "store tidak ditemukan")
		return
	}
	row.Name = req.Name
	row.Code = req.Code
	if err := h.db.Save(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, row)
}
func (h *Handler) DeleteStore(c *gin.Context) {
	var row database.Store
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "store tidak ditemukan")
		return
	}
	storeID := row.ID
	if h.hasRows(&database.User{}, "store_id=?", storeID) ||
		h.hasRows(&database.InventoryStock{}, "location_type=? AND location_id=?", "STORE", storeID) ||
		h.hasRows(&database.StockRequest{}, "store_id=?", storeID) ||
		h.hasRows(&database.StockTransfer{}, "store_id=?", storeID) ||
		h.hasRows(&database.DamageReport{}, "store_id=?", storeID) ||
		h.hasRows(&database.EmergencyStock{}, "store_id=?", storeID) ||
		h.hasRows(&database.Sale{}, "store_id=?", storeID) ||
		h.hasRows(&database.Attendance{}, "store_id=?", storeID) ||
		h.hasRows(&database.WorkActivity{}, "store_id=?", storeID) {
		httpx.Error(c, 409, "store sudah dipakai transaksi/user/stock, tidak bisa dihapus")
		return
	}
	if err := h.db.Delete(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, gin.H{"deleted": true})
}
func (h *Handler) Warehouses(c *gin.Context) {
	var rows []database.Warehouse
	h.db.Order("id").Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) CreateWarehouse(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	if req.Name == "" || req.Code == "" {
		httpx.Error(c, 400, "nama dan kode gudang wajib diisi")
		return
	}
	row := database.Warehouse{Name: req.Name, Code: req.Code}
	if err := h.db.Create(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, row)
}
func (h *Handler) UpdateWarehouse(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	if req.Name == "" || req.Code == "" {
		httpx.Error(c, 400, "nama dan kode gudang wajib diisi")
		return
	}
	var row database.Warehouse
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "gudang tidak ditemukan")
		return
	}
	row.Name = req.Name
	row.Code = req.Code
	if err := h.db.Save(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, row)
}
func (h *Handler) DeleteWarehouse(c *gin.Context) {
	var row database.Warehouse
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "gudang tidak ditemukan")
		return
	}
	warehouseID := row.ID
	if h.hasRows(&database.InventoryStock{}, "location_type=? AND location_id=?", "WAREHOUSE", warehouseID) ||
		h.hasRows(&database.SupplierReceiving{}, "warehouse_id=?", warehouseID) ||
		h.hasRows(&database.StockTransfer{}, "warehouse_id=?", warehouseID) ||
		h.hasRows(&database.EmergencyStock{}, "warehouse_id=?", warehouseID) {
		httpx.Error(c, 409, "gudang sudah dipakai transaksi/stock, tidak bisa dihapus")
		return
	}
	if err := h.db.Delete(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, gin.H{"deleted": true})
}
func (h *Handler) Suppliers(c *gin.Context) {
	var rows []database.Supplier
	h.db.Order("id").Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) CreateSupplier(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	req.Name = normalizeName(req.Name)
	if req.Name == "" {
		httpx.Error(c, 400, "nama supplier wajib diisi")
		return
	}
	row := database.Supplier{Name: req.Name}
	if err := h.db.Create(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, row)
}
func (h *Handler) UpdateSupplier(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	req.Name = normalizeName(req.Name)
	if req.Name == "" {
		httpx.Error(c, 400, "nama supplier wajib diisi")
		return
	}
	var row database.Supplier
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "supplier tidak ditemukan")
		return
	}
	row.Name = req.Name
	if err := h.db.Save(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, row)
}
func (h *Handler) DeleteSupplier(c *gin.Context) {
	var row database.Supplier
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "supplier tidak ditemukan")
		return
	}
	if h.hasRows(&database.SupplierReceiving{}, "supplier_id=?", row.ID) {
		httpx.Error(c, 409, "supplier sudah dipakai receiving, tidak bisa dihapus")
		return
	}
	if err := h.db.Delete(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, gin.H{"deleted": true})
}
func (h *Handler) Batches(c *gin.Context) {
	var rows []database.ProductBatch
	q := h.db.Order("expired_at asc nulls last")
	if p := c.Query("product_id"); p != "" {
		q = q.Where("product_id=?", p)
	}
	q.Find(&rows)
	httpx.OK(c, rows)
}
func (h *Handler) CreateBatch(c *gin.Context) {
	var req struct {
		ProductID uint   `json:"product_id" binding:"required"`
		BatchNo   string `json:"batch_no"`
		ExpiredAt string `json:"expired_at"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	var product database.Product
	if err := h.db.First(&product, req.ProductID).Error; err != nil {
		httpx.Error(c, 404, "product tidak ditemukan")
		return
	}
	expiredAt, ok := parseDate(req.ExpiredAt)
	if !ok {
		httpx.Error(c, 400, "format expired_at harus YYYY-MM-DD")
		return
	}
	row := database.ProductBatch{ProductID: req.ProductID, BatchNo: normalizeCode(req.BatchNo), ExpiredAt: expiredAt}
	if err := h.db.Create(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, row)
}
func (h *Handler) UpdateBatch(c *gin.Context) {
	var req struct {
		ProductID uint   `json:"product_id" binding:"required"`
		BatchNo   string `json:"batch_no"`
		ExpiredAt string `json:"expired_at"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	var row database.ProductBatch
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "batch tidak ditemukan")
		return
	}
	var product database.Product
	if err := h.db.First(&product, req.ProductID).Error; err != nil {
		httpx.Error(c, 404, "product tidak ditemukan")
		return
	}
	expiredAt, ok := parseDate(req.ExpiredAt)
	if !ok {
		httpx.Error(c, 400, "format expired_at harus YYYY-MM-DD")
		return
	}
	row.ProductID = req.ProductID
	row.BatchNo = normalizeCode(req.BatchNo)
	row.ExpiredAt = expiredAt
	if err := h.db.Save(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, row)
}
func (h *Handler) DeleteBatch(c *gin.Context) {
	var row database.ProductBatch
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "batch tidak ditemukan")
		return
	}
	batchID := row.ID
	if h.hasRows(&database.InventoryStock{}, "batch_id=? AND quantity<>0", batchID) ||
		h.hasRows(&database.InventoryMovement{}, "batch_id=?", batchID) ||
		h.hasRows(&database.SupplierReceivingItem{}, "batch_id=?", batchID) ||
		h.hasRows(&database.StockRequestItem{}, "batch_id=?", batchID) ||
		h.hasRows(&database.StockTransferItem{}, "batch_id=?", batchID) ||
		h.hasRows(&database.StockAdjustmentItem{}, "batch_id=?", batchID) ||
		h.hasRows(&database.StockOpnameItem{}, "batch_id=?", batchID) ||
		h.hasRows(&database.DamageReportItem{}, "batch_id=?", batchID) ||
		h.hasRows(&database.EmergencyStockItem{}, "batch_id=?", batchID) ||
		h.hasRows(&database.SaleItem{}, "batch_id=?", batchID) {
		httpx.Error(c, 409, "batch sudah dipakai transaksi/stock, tidak bisa dihapus")
		return
	}
	if err := h.db.Delete(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, gin.H{"deleted": true})
}

func (h *Handler) ProductUnits(c *gin.Context) {
	var rows []database.ProductUnit
	q := h.db.Order("multiplier asc")
	if v := c.Query("product_id"); v != "" {
		q = q.Where("product_id=?", v)
	}
	q.Find(&rows)
	httpx.OK(c, rows)
}

func (h *Handler) CreateProductUnit(c *gin.Context) {
	var req struct {
		ProductID  uint   `json:"product_id" binding:"required"`
		Name       string `json:"name" binding:"required"`
		Multiplier int64  `json:"multiplier" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	var p database.Product
	if err := h.db.First(&p, req.ProductID).Error; err != nil {
		httpx.Error(c, 404, "product tidak ditemukan")
		return
	}
	row := database.ProductUnit{ProductID: req.ProductID, Name: normalizeCode(req.Name), Multiplier: req.Multiplier}
	if err := h.db.Create(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, row)
}
func (h *Handler) UpdateProductUnit(c *gin.Context) {
	var req struct {
		ProductID  uint   `json:"product_id" binding:"required"`
		Name       string `json:"name" binding:"required"`
		Multiplier int64  `json:"multiplier" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	var row database.ProductUnit
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "unit tidak ditemukan")
		return
	}
	var product database.Product
	if err := h.db.First(&product, req.ProductID).Error; err != nil {
		httpx.Error(c, 404, "product tidak ditemukan")
		return
	}
	row.ProductID = req.ProductID
	row.Name = normalizeCode(req.Name)
	row.Multiplier = req.Multiplier
	if err := h.db.Save(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, row)
}
func (h *Handler) DeleteProductUnit(c *gin.Context) {
	var row database.ProductUnit
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "unit tidak ditemukan")
		return
	}
	if err := h.db.Delete(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, gin.H{"deleted": true})
}

func (h *Handler) ConvertUnit(c *gin.Context) {
	var req struct {
		ProductID uint  `json:"product_id" binding:"required"`
		UnitID    uint  `json:"unit_id"`
		Quantity  int64 `json:"quantity" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	var p database.Product
	if err := h.db.First(&p, req.ProductID).Error; err != nil {
		httpx.Error(c, 404, "product tidak ditemukan")
		return
	}
	multiplier := int64(1)
	unitName := p.BaseUnit
	if req.UnitID != 0 {
		var u database.ProductUnit
		if err := h.db.Where("id=? AND product_id=?", req.UnitID, req.ProductID).First(&u).Error; err != nil {
			httpx.Error(c, 404, "unit tidak ditemukan")
			return
		}
		multiplier = u.Multiplier
		unitName = u.Name
	}
	httpx.OK(c, gin.H{"product_id": req.ProductID, "input_quantity": req.Quantity, "unit": unitName, "multiplier": multiplier, "base_unit": p.BaseUnit, "base_quantity": req.Quantity * multiplier})
}

func parseDate(value string) (*time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, true
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, false
	}
	return &parsed, true
}
