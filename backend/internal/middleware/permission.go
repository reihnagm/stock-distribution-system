package middleware

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
)

func Permission(db *gorm.DB, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleName := c.GetString("role")
		if roleName == "OWNER" {
			c.Next()
			return
		}

		var count int64
		err := db.Table("role_permissions rp").
			Joins("JOIN roles r ON r.id = rp.role_id").
			Joins("JOIN permissions p ON p.id = rp.permission_id").
			Where("r.name = ? AND p.code IN (?, '*')", roleName, permission).
			Count(&count).Error
		if err != nil {
			httpx.Error(c, 500, "gagal memeriksa permission")
			return
		}
		if count == 0 {
			httpx.Error(c, 403, "permission denied: "+permission)
			return
		}
		c.Next()
	}
}

func StoreScope(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if role == "OWNER" || role == "SUPERVISOR" || role == "WAREHOUSE_STAFF" {
			c.Next()
			return
		}
		storeID, ok := c.Get("store_id")
		if !ok || storeID == nil {
			httpx.Error(c, 403, "user tidak memiliki store scope")
			return
		}
		_ = db
		c.Next()
	}
}

func UserActive(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user database.User
		if err := db.Select("id", "is_active").First(&user, c.GetUint("user_id")).Error; err != nil || !user.IsActive {
			httpx.Error(c, 401, "akun nonaktif atau tidak ditemukan")
			return
		}
		c.Next()
	}
}
