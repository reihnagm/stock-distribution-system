package approval

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"stock-distribution/backend/internal/audit"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/httpx"
	"stock-distribution/backend/internal/inventory"
	"stock-distribution/backend/internal/notification"
	"stock-distribution/backend/internal/pagination"
)

type Handler struct {
	db  *gorm.DB
	inv *inventory.Service
}

func NewHandler(db *gorm.DB, inv *inventory.Service) *Handler { return &Handler{db: db, inv: inv} }

type createPolicyReq struct {
	Name        string `json:"name" binding:"required"`
	EntityType  string `json:"entity_type" binding:"required"`
	Description string `json:"description"`
	Steps       []struct {
		Role string `json:"role" binding:"required"`
		Name string `json:"name" binding:"required"`
	} `json:"steps" binding:"required,min=1"`
}

type createApprovalReq struct {
	EntityType string `json:"entity_type" binding:"required"`
	EntityID   uint   `json:"entity_id" binding:"required"`
	Title      string `json:"title" binding:"required"`
	Amount     int64  `json:"amount"`
}

type actionReq struct {
	Action string `json:"action" binding:"required,oneof=APPROVE REJECT"`
	Notes  string `json:"notes"`
}

func SeedPolicies(db *gorm.DB) error {
	defs := []struct {
		name, entity, desc string
		steps              []database.ApprovalStep
	}{
		{"Stock Adjustment", "STOCK_ADJUSTMENT", "Supervisor lalu Owner untuk adjustment sensitif", []database.ApprovalStep{{StepOrder: 1, Role: "SUPERVISOR", Name: "Supervisor Review"}, {StepOrder: 2, Role: "OWNER", Name: "Owner Final Approval"}}},
		{"Emergency Stock", "EMERGENCY_STOCK", "Verifikasi emergency stock", []database.ApprovalStep{{StepOrder: 1, Role: "SUPERVISOR", Name: "Supervisor Verification"}}},
		{"Damage Report", "DAMAGE_REPORT", "Approval barang rusak", []database.ApprovalStep{{StepOrder: 1, Role: "SUPERVISOR", Name: "Supervisor Review"}}},
	}
	for _, def := range defs {
		var p database.ApprovalPolicy
		if err := db.Where("entity_type = ?", def.entity).First(&p).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			p = database.ApprovalPolicy{Name: def.name, EntityType: def.entity, Description: def.desc, IsActive: true}
			if err := db.Create(&p).Error; err != nil {
				return err
			}
			for _, step := range def.steps {
				step.ApprovalPolicyID = p.ID
				if err := db.Create(&step).Error; err != nil {
					return err
				}
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

func (h *Handler) Policies(c *gin.Context) {
	var rows []database.ApprovalPolicy
	if err := h.db.Preload("Steps", func(tx *gorm.DB) *gorm.DB { return tx.Order("step_order asc") }).Order("name").Find(&rows).Error; err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.OK(c, rows)
}

func (h *Handler) CreatePolicy(c *gin.Context) {
	var req createPolicyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	entityType := strings.ToUpper(strings.TrimSpace(req.EntityType))
	policy := database.ApprovalPolicy{Name: req.Name, EntityType: entityType, Description: req.Description, IsActive: true}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&policy).Error; err != nil {
			return err
		}
		for i, step := range req.Steps {
			row := database.ApprovalStep{ApprovalPolicyID: policy.ID, StepOrder: i + 1, Role: strings.ToUpper(step.Role), Name: step.Name}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return audit.Write(tx, c.GetUint("user_id"), "APPROVAL_POLICY_CREATED", "approval_policy", policy.ID, map[string]any{"entity_type": entityType})
	})
	if err != nil {
		httpx.Error(c, 409, err.Error())
		return
	}
	h.db.Preload("Steps").First(&policy, policy.ID)
	httpx.Created(c, policy)
}

func (h *Handler) CreateRequest(c *gin.Context) {
	var req createApprovalReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	entityType := strings.ToUpper(strings.TrimSpace(req.EntityType))
	var policy database.ApprovalPolicy
	if err := h.db.Preload("Steps", func(tx *gorm.DB) *gorm.DB { return tx.Order("step_order asc") }).Where("entity_type=? AND is_active=true", entityType).First(&policy).Error; err != nil {
		httpx.Error(c, 404, "approval policy tidak ditemukan")
		return
	}
	if len(policy.Steps) == 0 {
		httpx.Error(c, 409, "approval policy belum memiliki step")
		return
	}
	var existing database.ApprovalRequest
	if err := h.db.Where("entity_type=? AND entity_id=? AND status='PENDING'", entityType, req.EntityID).First(&existing).Error; err == nil {
		httpx.Error(c, 409, "entity masih memiliki approval aktif")
		return
	}
	row := database.ApprovalRequest{ApprovalNo: fmt.Sprintf("APR-%d", time.Now().UnixNano()), ApprovalPolicyID: policy.ID, EntityType: entityType, EntityID: req.EntityID, Title: req.Title, Amount: req.Amount, Status: "PENDING", CurrentStep: 1, RequestedBy: c.GetUint("user_id")}
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := notification.Create(tx, policy.Steps[0].Role, "APPROVAL", "Approval baru", row.Title, "approval_request", row.ID); err != nil {
			return err
		}
		return audit.Write(tx, row.RequestedBy, "APPROVAL_REQUESTED", "approval_request", row.ID, map[string]any{"entity_type": entityType, "entity_id": req.EntityID})
	}); err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.Created(c, row)
}

func (h *Handler) Inbox(c *gin.Context) {
	role := c.GetString("role")
	page, limit := pagination.Params(c)
	q := h.db.Model(&database.ApprovalRequest{}).
		Joins("JOIN approval_steps s ON s.approval_policy_id = approval_requests.approval_policy_id AND s.step_order = approval_requests.current_step").
		Where("approval_requests.status='PENDING'")
	if role != "OWNER" {
		q = q.Where("s.role = ?", role)
	}
	if status := c.Query("status"); status != "" {
		q = q.Where("approval_requests.status = ?", strings.ToUpper(status))
	}
	var total int64
	q.Count(&total)
	var rows []database.ApprovalRequest
	if err := pagination.Apply(q.Select("approval_requests.*").Order("approval_requests.created_at desc"), page, limit).Find(&rows).Error; err != nil {
		httpx.Error(c, 500, err.Error())
		return
	}
	httpx.OK(c, pagination.NewResult(rows, total, page, limit))
}

func (h *Handler) Mine(c *gin.Context) {
	page, limit := pagination.Params(c)
	q := h.db.Model(&database.ApprovalRequest{}).Where("requested_by=?", c.GetUint("user_id"))
	var total int64
	q.Count(&total)
	var rows []database.ApprovalRequest
	pagination.Apply(q.Order("created_at desc"), page, limit).Find(&rows)
	httpx.OK(c, pagination.NewResult(rows, total, page, limit))
}

func (h *Handler) Detail(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var row database.ApprovalRequest
	if err := h.db.Preload("Actions", func(tx *gorm.DB) *gorm.DB { return tx.Order("created_at asc") }).First(&row, uint(id)).Error; err != nil {
		httpx.Error(c, 404, "approval tidak ditemukan")
		return
	}
	httpx.OK(c, row)
}

func (h *Handler) Action(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req actionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	uid, role := c.GetUint("user_id"), c.GetString("role")
	var result database.ApprovalRequest
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&result, uint(id)).Error; err != nil {
			return err
		}
		if result.Status != "PENDING" {
			return fmt.Errorf("approval sudah %s", result.Status)
		}
		var step database.ApprovalStep
		if err := tx.Where("approval_policy_id=? AND step_order=?", result.ApprovalPolicyID, result.CurrentStep).First(&step).Error; err != nil {
			return err
		}
		if role != "OWNER" && role != step.Role {
			return fmt.Errorf("step ini membutuhkan role %s", step.Role)
		}
		action := strings.ToUpper(req.Action)
		logRow := database.ApprovalAction{ApprovalRequestID: result.ID, StepOrder: result.CurrentStep, Role: role, ActorID: uid, Action: action, Notes: req.Notes}
		if err := tx.Create(&logRow).Error; err != nil {
			return err
		}
		if action == "REJECT" {
			if err := ApplyEntityDecision(tx, h.inv, result, uid, false); err != nil {
				return err
			}
			result.Status = "REJECTED"
			if err := tx.Model(&result).Updates(map[string]any{"status": result.Status}).Error; err != nil {
				return err
			}
			if err := notification.CreateForUser(tx, result.RequestedBy, "APPROVAL_RESULT", "Approval ditolak", result.Title, "approval_request", result.ID); err != nil {
				return err
			}
			return audit.Write(tx, uid, "APPROVAL_REJECTED", "approval_request", result.ID, map[string]any{"step": result.CurrentStep, "notes": req.Notes})
		}
		var next database.ApprovalStep
		if err := tx.Where("approval_policy_id=? AND step_order>?", result.ApprovalPolicyID, result.CurrentStep).Order("step_order asc").First(&next).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			if err := ApplyEntityDecision(tx, h.inv, result, uid, true); err != nil {
				return err
			}
			result.Status = "APPROVED"
			if err := tx.Model(&result).Updates(map[string]any{"status": "APPROVED"}).Error; err != nil {
				return err
			}
			if err := notification.CreateForUser(tx, result.RequestedBy, "APPROVAL_RESULT", "Approval selesai", result.Title, "approval_request", result.ID); err != nil {
				return err
			}
			return audit.Write(tx, uid, "APPROVAL_COMPLETED", "approval_request", result.ID, map[string]any{"step": result.CurrentStep, "entity_synced": true})
		} else if err != nil {
			return err
		}
		result.CurrentStep = next.StepOrder
		if err := tx.Model(&result).Update("current_step", next.StepOrder).Error; err != nil {
			return err
		}
		if err := notification.Create(tx, next.Role, "APPROVAL", "Approval menunggu tindakan", result.Title, "approval_request", result.ID); err != nil {
			return err
		}
		return audit.Write(tx, uid, "APPROVAL_STEP_APPROVED", "approval_request", result.ID, map[string]any{"next_step": next.StepOrder, "next_role": next.Role})
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.Error(c, 404, "approval tidak ditemukan")
		} else {
			httpx.Error(c, 409, err.Error())
		}
		return
	}
	h.db.Preload("Actions").First(&result, result.ID)
	httpx.OK(c, result)
}
