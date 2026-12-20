package model

import (
	"time"

	"gorm.io/gorm"
)

// APIToken 个人访问令牌（用于外部 MCP 客户端安全访问本人数据，仅存储 SHA-256 哈希）
type APIToken struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID      uint       `gorm:"not null;index" json:"user_id"`
	Name        string     `gorm:"size:80;not null" json:"name"`
	TokenPrefix string     `gorm:"size:24;not null" json:"token_prefix"`
	TokenHash   string     `gorm:"size:64;not null;uniqueIndex" json:"-"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
}

func (APIToken) TableName() string {
	return "api_tokens"
}

// APITokenDTO 对外展示的令牌元数据（绝不包含原始密钥或哈希）
type APITokenDTO struct {
	ID          uint       `json:"id"`
	Name        string     `json:"name"`
	TokenPrefix string     `json:"token_prefix"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (t *APIToken) ToDTO() APITokenDTO {
	return APITokenDTO{
		ID:          t.ID,
		Name:        t.Name,
		TokenPrefix: t.TokenPrefix,
		LastUsedAt:  t.LastUsedAt,
		CreatedAt:   t.CreatedAt,
	}
}

// CreateAPITokenRequest 创建个人访问令牌请求
type CreateAPITokenRequest struct {
	Name string `json:"name"`
}

// CreateAPITokenResponse 创建成功响应（原始 token 仅此一次返回）
type CreateAPITokenResponse struct {
	Token  string      `json:"token"`
	Info   APITokenDTO `json:"info"`
	MCPURL string      `json:"mcp_url"`
}
