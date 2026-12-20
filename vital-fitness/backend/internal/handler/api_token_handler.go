package handler

import (
	"errors"
	"net/http"
	"strconv"
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type APITokenHandler struct {
	tokenService *service.APITokenService
}

func NewAPITokenHandler() *APITokenHandler {
	return &APITokenHandler{tokenService: service.NewAPITokenService()}
}

// List 获取当前用户的个人访问令牌列表
func (h *APITokenHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")
	items, err := h.tokenService.List(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "获取令牌列表失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data": gin.H{
			"tokens":  items,
			"mcp_url": service.DefaultPublicMCP,
		},
	})
}

// Create 生成新的个人访问令牌（原始令牌仅此次返回）
func (h *APITokenHandler) Create(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req model.CreateAPITokenRequest
	_ = c.ShouldBindJSON(&req)

	res, err := h.tokenService.Create(userID, &req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrAPITokenLimitReached) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "令牌创建成功，请立即妥善保存",
		"data":    res,
	})
}

// Revoke 吊销指定令牌
func (h *APITokenHandler) Revoke(c *gin.Context) {
	userID := c.GetUint("user_id")
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || idVal == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的令牌 ID"})
		return
	}
	if err := h.tokenService.Revoke(uint(idVal), userID); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrAPITokenNotFound) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "已吊销访问令牌"})
}
