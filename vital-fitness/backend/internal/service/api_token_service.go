package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"
)

const (
	APITokenPrefix    = "vf_live_"
	MaxTokensPerUser  = 10
	DefaultPublicMCP  = "https://api.bodysynclab.fun/api/mcp"
)

var (
	ErrAPITokenLimitReached = errors.New("最多可同时保留 10 个有效访问令牌，请先吊销不再使用的令牌")
	ErrAPITokenInvalid      = errors.New("无效的访问令牌")
	ErrAPITokenNotFound     = errors.New("令牌不存在或已吊销")
)

type APITokenService struct {
	dao *dao.APITokenDAO
}

func NewAPITokenService() *APITokenService {
	return &APITokenService{dao: dao.NewAPITokenDAO()}
}

// GenerateRawAPIToken 生成高熵随机个人访问令牌（vf_live_ + 64位十六进制）
func GenerateRawAPIToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return APITokenPrefix + hex.EncodeToString(buf), nil
}

// HashAPIToken 计算令牌的 SHA-256 哈希
func HashAPIToken(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}

// BuildTokenDisplayPrefix 生成可安全展示的令牌前缀（如 vf_live_ab12cd34...）
func BuildTokenDisplayPrefix(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) <= 16 {
		return trimmed
	}
	return trimmed[:16] + "..."
}

func normalizeTokenName(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "MCP 客户端"
	}
	if utf8.RuneCountInString(trimmed) > 60 {
		runes := []rune(trimmed)
		return string(runes[:60])
	}
	return trimmed
}

func (s *APITokenService) List(userID uint) ([]model.APITokenDTO, error) {
	items, err := s.dao.ListByUserID(userID)
	if err != nil {
		return nil, err
	}
	out := make([]model.APITokenDTO, 0, len(items))
	for i := range items {
		out = append(out, items[i].ToDTO())
	}
	return out, nil
}

func (s *APITokenService) Create(userID uint, req *model.CreateAPITokenRequest) (*model.CreateAPITokenResponse, error) {
	count, err := s.dao.CountByUserID(userID)
	if err != nil {
		return nil, err
	}
	if count >= MaxTokensPerUser {
		return nil, ErrAPITokenLimitReached
	}

	raw, err := GenerateRawAPIToken()
	if err != nil {
		return nil, err
	}
	name := ""
	if req != nil {
		name = req.Name
	}

	record := &model.APIToken{
		UserID:      userID,
		Name:        normalizeTokenName(name),
		TokenPrefix: BuildTokenDisplayPrefix(raw),
		TokenHash:   HashAPIToken(raw),
	}
	if err := s.dao.Create(record); err != nil {
		return nil, err
	}

	return &model.CreateAPITokenResponse{
		Token:  raw,
		Info:   record.ToDTO(),
		MCPURL: DefaultPublicMCP,
	}, nil
}

func (s *APITokenService) Revoke(id, userID uint) error {
	affected, err := s.dao.Delete(id, userID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrAPITokenNotFound
	}
	return nil
}

// Authenticate 验证原始 PAT 令牌并返回归属 userID
func (s *APITokenService) Authenticate(raw string) (uint, error) {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, APITokenPrefix) || len(trimmed) < len(APITokenPrefix)+32 {
		return 0, ErrAPITokenInvalid
	}
	hash := HashAPIToken(trimmed)
	rec, err := s.dao.FindByHash(hash)
	if err != nil {
		return 0, ErrAPITokenInvalid
	}
	_ = s.dao.TouchLastUsed(rec.ID, time.Now())
	return rec.UserID, nil
}
