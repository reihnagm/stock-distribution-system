package usermgmt

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

type userPayload struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password"`
	Role     string `json:"role" binding:"required"`
	StoreID  *uint  `json:"store_id"`
	IsActive *bool  `json:"is_active"`
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	q := h.db.Model(&database.User{})
	if s := strings.TrimSpace(c.Query("search")); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ?", like, like)
	}
	if role := c.Query("role"); role != "" {
		q = q.Where("role = ?", role)
	}
	if storeID := c.Query("store_id"); storeID != "" {
		q = q.Where("store_id = ?", storeID)
	}
	if active := c.Query("is_active"); active != "" {
		q = q.Where("is_active = ?", active == "true")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	var rows []database.User
	if err := q.Order("id DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error; err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.OK(c, gin.H{"items": rows, "meta": gin.H{"page": page, "limit": limit, "total": total}})
}

func (h *Handler) Detail(c *gin.Context) {
	var row database.User
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "user tidak ditemukan")
		return
	}
	httpx.OK(c, row)
}

func (h *Handler) Create(c *gin.Context) {
	var req userPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	if req.Password == "" {
		httpx.Error(c, 400, "password wajib diisi")
		return
	}
	if err := h.validateRoleStore(req.Role, req.StoreID); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	row := database.User{Name: req.Name, Email: req.Email, PasswordHash: string(hash), Role: req.Role, StoreID: req.StoreID, IsActive: active}
	if err := h.db.Create(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.Created(c, row)
}

func (h *Handler) Update(c *gin.Context) {
	var row database.User
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "user tidak ditemukan")
		return
	}
	var req userPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	if err := h.validateRoleStore(req.Role, req.StoreID); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	row.Name, row.Email, row.Role, row.StoreID = req.Name, req.Email, req.Role, req.StoreID
	if req.IsActive != nil {
		row.IsActive = *req.IsActive
	}
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			httpx.Error(c, 500, err.Error())
			return
		}
		row.PasswordHash = string(hash)
	}
	if err := h.db.Save(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, row)
}

func (h *Handler) ToggleActive(c *gin.Context) {
	var row database.User
	if err := h.db.First(&row, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "user tidak ditemukan")
		return
	}
	if row.ID == c.GetUint("user_id") && row.IsActive {
		httpx.Error(c, 409, "tidak dapat menonaktifkan akun sendiri")
		return
	}
	row.IsActive = !row.IsActive
	if err := h.db.Save(&row).Error; err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	httpx.OK(c, row)
}

func (h *Handler) Roles(c *gin.Context) {
	var roles []database.Role
	if err := h.db.Order("name").Find(&roles).Error; err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	type result struct {
		database.Role
		Permissions []string `json:"permissions"`
	}
	out := make([]result, 0, len(roles))
	for _, role := range roles {
		var codes []string
		h.db.Table("permissions p").Select("p.code").Joins("JOIN role_permissions rp ON rp.permission_id = p.id").Where("rp.role_id = ?", role.ID).Order("p.code").Scan(&codes)
		out = append(out, result{Role: role, Permissions: codes})
	}
	httpx.OK(c, out)
}

func (h *Handler) Permissions(c *gin.Context) {
	var rows []database.Permission
	if err := h.db.Order("code").Find(&rows).Error; err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.OK(c, rows)
}

func (h *Handler) UpdateRolePermissions(c *gin.Context) {
	var role database.Role
	if err := h.db.First(&role, c.Param("id")).Error; err != nil {
		httpx.Error(c, 404, "role tidak ditemukan")
		return
	}
	var req struct {
		PermissionCodes []string `json:"permission_codes" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	if role.Name == "OWNER" {
		req.PermissionCodes = []string{"*"}
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", role.ID).Delete(&database.RolePermission{}).Error; err != nil {
			return err
		}
		for _, code := range req.PermissionCodes {
			var p database.Permission
			if err := tx.Where("code = ?", code).First(&p).Error; err != nil {
				return err
			}
			if err := tx.Create(&database.RolePermission{RoleID: role.ID, PermissionID: p.ID}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	h.Roles(c)
}

func (h *Handler) validateRoleStore(role string, storeID *uint) error {
	var count int64
	if err := h.db.Model(&database.Role{}).Where("name = ?", role).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return gorm.ErrRecordNotFound
	}
	if role == "STORE_STAFF" || role == "EMPLOYEE" {
		if storeID == nil || *storeID == 0 {
			return &validationError{"store_id wajib untuk role store/employee"}
		}
		var sc int64
		if err := h.db.Model(&database.Store{}).Where("id = ?", *storeID).Count(&sc).Error; err != nil {
			return err
		}
		if sc == 0 {
			return &validationError{"store tidak ditemukan"}
		}
	}
	return nil
}

type validationError struct{ msg string }

func (e *validationError) Error() string { return e.msg }
