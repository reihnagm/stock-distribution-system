package auth

import (
	"github.com/gin-gonic/gin"
	"stock-distribution/backend/internal/httpx"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	pair, user, err := h.service.Login(req)
	if err != nil {
		httpx.Error(c, 401, err.Error())
		return
	}
	httpx.OK(c, gin.H{"access_token": pair.AccessToken, "refresh_token": pair.RefreshToken, "expires_in": pair.ExpiresIn, "user": user})
}
func (h *Handler) Refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	pair, err := h.service.Refresh(req.RefreshToken)
	if err != nil {
		httpx.Error(c, 401, err.Error())
		return
	}
	httpx.OK(c, pair)
}
func (h *Handler) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, 400, err.Error())
		return
	}
	_ = h.service.Logout(req.RefreshToken)
	httpx.OK(c, gin.H{"logged_out": true})
}
func (h *Handler) Me(c *gin.Context) {
	u, err := h.service.User(c.GetUint("user_id"))
	if err != nil {
		httpx.Error(c, 404, "user tidak ditemukan")
		return
	}
	httpx.OK(c, u)
}
