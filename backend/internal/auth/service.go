package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/config"
	"stock-distribution/backend/internal/database"
)

type Service struct {
	db  *gorm.DB
	cfg config.Config
}

func NewService(db *gorm.DB, cfg config.Config) *Service { return &Service{db: db, cfg: cfg} }

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
type Claims struct {
	UserID  uint   `json:"user_id"`
	Role    string `json:"role"`
	StoreID *uint  `json:"store_id"`
	jwt.RegisteredClaims
}
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func (s *Service) signAccess(u database.User) (string, error) {
	exp := time.Now().Add(time.Duration(s.cfg.AccessTokenTTLMinutes) * time.Minute)
	claims := Claims{UserID: u.ID, Role: u.Role, StoreID: u.StoreID, RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(exp), IssuedAt: jwt.NewNumericDate(time.Now()), Subject: "access"}}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(s.cfg.JWTSecret))
}
func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func hashToken(v string) string { sum := sha256.Sum256([]byte(v)); return hex.EncodeToString(sum[:]) }
func (s *Service) issuePair(u database.User) (TokenPair, error) {
	access, err := s.signAccess(u)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := randomToken()
	if err != nil {
		return TokenPair{}, err
	}
	expires := time.Now().Add(time.Duration(s.cfg.RefreshTokenTTLDays) * 24 * time.Hour)
	if err := s.db.Create(&database.RefreshToken{UserID: u.ID, TokenHash: hashToken(refresh), ExpiresAt: expires}).Error; err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresIn: s.cfg.AccessTokenTTLMinutes * 60}, nil
}
func (s *Service) Login(req LoginRequest) (TokenPair, database.User, error) {
	var u database.User
	if err := s.db.Where("email=?", req.Email).First(&u).Error; err != nil {
		return TokenPair{}, u, errors.New("email atau password salah")
	}
	if !u.IsActive {
		return TokenPair{}, u, errors.New("akun nonaktif")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		return TokenPair{}, u, errors.New("email atau password salah")
	}
	now := time.Now()
	_ = s.db.Model(&u).Update("last_login_at", &now).Error
	u.LastLoginAt = &now
	pair, err := s.issuePair(u)
	return pair, u, err
}
func (s *Service) Refresh(refresh string) (TokenPair, error) {
	var rt database.RefreshToken
	if err := s.db.Where("token_hash=?", hashToken(refresh)).First(&rt).Error; err != nil {
		return TokenPair{}, errors.New("refresh token invalid")
	}
	if rt.RevokedAt != nil || time.Now().After(rt.ExpiresAt) {
		return TokenPair{}, errors.New("refresh token expired/revoked")
	}
	var u database.User
	if err := s.db.First(&u, rt.UserID).Error; err != nil {
		return TokenPair{}, err
	}
	now := time.Now()
	if err := s.db.Model(&rt).Update("revoked_at", &now).Error; err != nil {
		return TokenPair{}, err
	}
	return s.issuePair(u)
}
func (s *Service) Logout(refresh string) error {
	now := time.Now()
	return s.db.Model(&database.RefreshToken{}).Where("token_hash=? AND revoked_at IS NULL", hashToken(refresh)).Update("revoked_at", &now).Error
}
func (s *Service) User(id uint) (database.User, error) {
	var u database.User
	err := s.db.First(&u, id).Error
	return u, err
}

func SeedAdmin(db *gorm.DB) error {
	var count int64
	db.Model(&database.User{}).Where("email=?", "admin@example.com").Count(&count)
	if count > 0 {
		return nil
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	return db.Create(&database.User{Name: "Owner", Email: "admin@example.com", PasswordHash: string(hash), Role: "OWNER", IsActive: true}).Error
}
func SeedMaster(db *gorm.DB) error {
	if err := db.Where(database.Warehouse{Code: "WH-001"}).FirstOrCreate(&database.Warehouse{Name: "Gudang Pusat", Code: "WH-001"}).Error; err != nil {
		return err
	}
	stores := []database.Store{
		{Name: "Store 1", Code: "ST-001"},
		{Name: "Store 2", Code: "ST-002"},
		{Name: "Store 3", Code: "ST-003"},
		{Name: "Store 4", Code: "ST-004"},
	}
	for _, store := range stores {
		if err := db.Where(database.Store{Code: store.Code}).FirstOrCreate(&store).Error; err != nil {
			return err
		}
	}
	var supplierCount int64
	db.Model(&database.Supplier{}).Count(&supplierCount)
	if supplierCount == 0 {
		if err := db.Create(&database.Supplier{Name: "Supplier Utama"}).Error; err != nil {
			return err
		}
	}
	var p database.Product
	if err := db.Where(database.Product{SKU: "AQUA-600"}).
		Attrs(database.Product{Name: "Aqua 600ml", BaseUnit: "BOTOL", MinStock: 20}).
		FirstOrCreate(&p).Error; err != nil {
		return err
	}
	units := []database.ProductUnit{
		{ProductID: p.ID, Name: "PACK", Multiplier: 6},
		{ProductID: p.ID, Name: "DUS", Multiplier: 24},
		{ProductID: p.ID, Name: "KARTON", Multiplier: 144},
	}
	for _, unit := range units {
		var row database.ProductUnit
		if err := db.Where(database.ProductUnit{ProductID: unit.ProductID, Name: unit.Name}).
			Assign(database.ProductUnit{Multiplier: unit.Multiplier}).
			FirstOrCreate(&row).Error; err != nil {
			return err
		}
	}
	var shiftCount int64
	db.Model(&database.Shift{}).Count(&shiftCount)
	if shiftCount == 0 {
		_ = db.Create(&[]database.Shift{{Name: "Pagi", StartTime: "06:00", EndTime: "14:00"}, {Name: "Siang", StartTime: "14:00", EndTime: "22:00"}, {Name: "Malam", StartTime: "22:00", EndTime: "06:00"}}).Error
	}
	return nil
}

func SeedStoreAccounts(db *gorm.DB) error {
	stores := []struct {
		code  string
		name  string
		email string
	}{
		{code: "ST-001", name: "Store 1", email: "store1@example.com"},
		{code: "ST-002", name: "Store 2", email: "store2@example.com"},
		{code: "ST-003", name: "Store 3", email: "store3@example.com"},
		{code: "ST-004", name: "Store 4", email: "store4@example.com"},
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("store123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	for _, seed := range stores {
		var store database.Store
		if err := db.Where("code = ?", seed.code).First(&store).Error; err != nil {
			return err
		}
		storeID := store.ID
		user := database.User{
			Name:         seed.name,
			Email:        seed.email,
			PasswordHash: string(hash),
			Role:         "STORE_STAFF",
			StoreID:      &storeID,
			IsActive:     true,
		}
		if err := db.Where(database.User{Email: seed.email}).
			Attrs(database.User{PasswordHash: string(hash)}).
			Assign(database.User{Name: seed.name, Role: "STORE_STAFF", StoreID: &storeID, IsActive: true}).
			FirstOrCreate(&user).Error; err != nil {
			return err
		}
	}
	return nil
}

func SeedAuthorization(db *gorm.DB) error {
	roleDefs := map[string]string{
		"OWNER":           "Full access",
		"SUPERVISOR":      "Approval, reporting, monitoring",
		"WAREHOUSE_STAFF": "Warehouse receiving and transfer",
		"STORE_STAFF":     "Store inventory operations",
		"EMPLOYEE":        "Attendance only",
	}
	permissionDefs := map[string]string{
		"*":                   "Full access",
		"user.read":           "Read users",
		"user.write":          "Create/update users",
		"role.read":           "Read roles and permissions",
		"role.write":          "Manage role permissions",
		"inventory.read":      "Read inventory",
		"request.read":        "Read stock request",
		"request.create":      "Create stock request",
		"request.approve":     "Approve stock request",
		"transfer.read":       "Read transfers",
		"transfer.create":     "Create transfer",
		"transfer.receive":    "Receive transfer",
		"receiving.create":    "Receive supplier stock",
		"adjustment.read":     "Read adjustments",
		"adjustment.create":   "Create adjustment",
		"adjustment.approve":  "Approve adjustment",
		"damage.create":       "Create damage report",
		"damage.approve":      "Approve damage report",
		"opname.create":       "Create stock opname",
		"report.read":         "Read reports",
		"attendance.self":     "Manage own attendance",
		"attendance.read":     "Read all attendance",
		"notification.read":   "Read notification",
		"discrepancy.resolve": "Resolve transfer discrepancy",
		"master.write":        "Manage master data",
		"approval.read":       "Read approval workflows",
		"approval.create":     "Create approval request",
		"approval.action":     "Approve or reject approval step",
		"approval.manage":     "Manage approval policies",
		"activity.self":       "Create/read own work activity",
		"activity.read":       "Read employee productivity",
		"ops.manage":          "Manage operational queues and DLQ",
	}
	for name, desc := range roleDefs {
		if err := db.Where(database.Role{Name: name}).FirstOrCreate(&database.Role{Name: name, Description: desc}).Error; err != nil {
			return err
		}
	}
	for code, desc := range permissionDefs {
		if err := db.Where(database.Permission{Code: code}).FirstOrCreate(&database.Permission{Code: code, Description: desc}).Error; err != nil {
			return err
		}
	}
	rolePerms := map[string][]string{
		"OWNER":           {"*"},
		"SUPERVISOR":      {"user.read", "role.read", "inventory.read", "request.read", "request.approve", "transfer.read", "transfer.create", "transfer.receive", "adjustment.read", "adjustment.approve", "damage.approve", "report.read", "attendance.read", "notification.read", "discrepancy.resolve", "master.write", "approval.read", "approval.create", "approval.action", "activity.read", "activity.self", "ops.manage"},
		"WAREHOUSE_STAFF": {"inventory.read", "receiving.create", "request.read", "request.approve", "transfer.read", "transfer.create", "report.read", "attendance.self", "notification.read", "approval.read", "approval.create", "activity.self"},
		"STORE_STAFF":     {"inventory.read", "request.read", "request.create", "transfer.read", "transfer.receive", "adjustment.read", "adjustment.create", "damage.create", "opname.create", "attendance.self", "notification.read", "approval.read", "approval.create", "activity.self"},
		"EMPLOYEE":        {"attendance.self", "notification.read", "activity.self"},
	}
	for roleName, codes := range rolePerms {
		var role database.Role
		if err := db.Where("name = ?", roleName).First(&role).Error; err != nil {
			return err
		}
		for _, code := range codes {
			var perm database.Permission
			if err := db.Where("code = ?", code).First(&perm).Error; err != nil {
				return err
			}
			row := database.RolePermission{RoleID: role.ID, PermissionID: perm.ID}
			if err := db.Where("role_id = ? AND permission_id = ?", role.ID, perm.ID).FirstOrCreate(&row).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
