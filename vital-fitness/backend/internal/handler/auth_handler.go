package handler

import (
	"errors"
	"net/http"

	"vital-fitness/backend/internal/config"
	"vital-fitness/backend/internal/middleware"
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/service"
	"vital-fitness/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	userService   *service.UserService
	wechatService *service.WeChatService
}

// NewAuthHandler 创建 AuthHandler 实例
func NewAuthHandler(wxCfg config.WeChat) *AuthHandler {
	return &AuthHandler{
		userService:   service.NewUserService(),
		wechatService: service.NewWeChatService(wxCfg),
	}
}

func (h *AuthHandler) issueLoginResponse(c *gin.Context, message string, user *model.User) {
	token, expiresAt, err := middleware.GenerateToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "生成token失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": message,
		"data": model.LoginResponse{
			Token: token,
			User: model.UserProfile{
				ID:           user.ID,
				Username:     user.Username,
				Email:        user.Email,
				Avatar:       user.Avatar,
				Nickname:     user.Nickname,
				Gender:       user.Gender,
				Height:       user.Height,
				Weight:       user.Weight,
				TargetWeight: user.TargetWeight,
				HasPassword:  user.Password != "",
			},
			ExpiresAt: expiresAt,
		},
	})
}

// Register 账号密码注册（Web 端）
func (h *AuthHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请填写用户名和密码"})
		return
	}

	user, err := h.userService.Register(&req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrInvalidUsername) ||
			errors.Is(err, service.ErrInvalidPassword) ||
			errors.Is(err, service.ErrUsernameExists) ||
			errors.Is(err, service.ErrEmailExists) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}

	h.issueLoginResponse(c, "注册成功", user)
}

// Login 账号密码登录（Web 端）
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.PasswordLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请输入用户名和密码"})
		return
	}

	user, err := h.userService.Login(&req)
	if err != nil {
		status := http.StatusUnauthorized
		if !errors.Is(err, service.ErrInvalidCredentials) {
			status = http.StatusInternalServerError
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}

	h.issueLoginResponse(c, "登录成功", user)
}

// WxLogin 微信小程序登录
func (h *AuthHandler) WxLogin(c *gin.Context) {
	var req model.WxLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请提供code"})
		return
	}

	// 用 code 换 openid
	session, err := h.wechatService.Code2Session(req.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 登录或自动注册
	user, err := h.wechatService.LoginOrRegister(session.OpenID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	h.issueLoginResponse(c, "登录成功", user)
}

// Logout 用户登出
func (h *AuthHandler) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "登出成功"})
}

// GetProfile 获取当前用户资料
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}

	profile, err := h.userService.GetProfile(userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": profile})
}

// UpdateProfile 更新用户资料
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	// 只允许更新这些字段
	allowed := map[string]bool{"nickname": true, "avatar": true, "gender": true, "height": true, "weight": true, "target_weight": true}
	filtered := make(map[string]interface{})
	for k, v := range updates {
		if allowed[k] {
			filtered[k] = v
		}
	}

	if len(filtered) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "没有可更新的字段"})
		return
	}

	db := utils.GetDB()
	if err := db.Table("users").Where("id = ?", userID).Updates(filtered).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新失败"})
		return
	}

	profile, _ := h.userService.GetProfile(userID)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": profile})
}

// BindAccount 绑定或更新 Web 登录账号与密码（打通小程序与 Web 双端数据）
func (h *AuthHandler) BindAccount(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req model.BindAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请填写用户名和密码"})
		return
	}

	profile, err := h.userService.BindAccount(userID, &req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrInvalidUsername) ||
			errors.Is(err, service.ErrInvalidPassword) ||
			errors.Is(err, service.ErrUsernameExists) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "账号绑定成功", "data": profile})
}
