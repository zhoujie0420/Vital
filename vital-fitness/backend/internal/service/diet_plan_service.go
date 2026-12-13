package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"

	"gorm.io/gorm"
)

var (
	ErrInvalidDietPlanType   = errors.New("不支持的饮食规划类型")
	ErrInvalidDietPlanMacros = errors.New("热量目标必须大于0，营养素不能为负数")
	ErrDietPlanNotFound      = errors.New("饮食规划不存在")
)

type DietPlanService struct {
	dao *dao.DietPlanDAO
}

func NewDietPlanService() *DietPlanService {
	return &DietPlanService{dao: dao.NewDietPlanDAO()}
}

// ValidateDietPlanRequest 校验饮食规划请求合法性
func ValidateDietPlanRequest(req *model.UpsertDietPlanRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return errors.New("方案名称不能为空")
	}
	switch req.Type {
	case "fixed", "carb_cycle", "carb_taper":
	default:
		return ErrInvalidDietPlanType
	}
	var macros model.MacroTargets
	if err := json.Unmarshal(req.MacroTargets, &macros); err != nil {
		return ErrInvalidDietPlanMacros
	}
	if macros.Calories <= 0 || macros.Protein < 0 || macros.Carbs < 0 || macros.Fat < 0 {
		return ErrInvalidDietPlanMacros
	}
	return nil
}

func normalizeRawJSON(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ""
	}
	return trimmed
}

func generateClientID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "dp_" + hex.EncodeToString(b)
}

func (s *DietPlanService) List(userID uint) ([]model.DietPlanDTO, error) {
	plans, err := s.dao.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("获取饮食规划列表失败")
	}
	result := make([]model.DietPlanDTO, 0, len(plans))
	for i := range plans {
		result = append(result, plans[i].ToDTO())
	}
	return result, nil
}

func (s *DietPlanService) Upsert(userID uint, req *model.UpsertDietPlanRequest) (*model.DietPlanDTO, error) {
	if err := ValidateDietPlanRequest(req); err != nil {
		return nil, err
	}

	clientID := strings.TrimSpace(req.ID)
	if clientID == "" {
		clientID = generateClientID()
	}

	startedAt := req.StartedAt
	if startedAt == "" {
		startedAt = time.Now().UTC().Format(time.RFC3339)
	}

	existing, err := s.dao.FindByClientID(userID, clientID)
	if err == nil && existing != nil {
		existing.Name = strings.TrimSpace(req.Name)
		existing.Type = req.Type
		existing.TemplateID = req.TemplateID
		existing.StartedAt = startedAt
		existing.MacroTargets = normalizeRawJSON(req.MacroTargets)
		existing.CycleConfig = normalizeRawJSON(req.CycleConfig)
		existing.TaperConfig = normalizeRawJSON(req.TaperConfig)
		if req.IsActive != nil {
			existing.IsActive = *req.IsActive
		}
		if err := s.dao.Update(existing); err != nil {
			return nil, errors.New("更新饮食规划失败")
		}
		dto := existing.ToDTO()
		return &dto, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("查询饮食规划失败")
	}

	isActive := false
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	plan := &model.DietPlan{
		ClientID:     clientID,
		UserID:       userID,
		TemplateID:   req.TemplateID,
		Name:         strings.TrimSpace(req.Name),
		Type:         req.Type,
		IsActive:     isActive,
		StartedAt:    startedAt,
		MacroTargets: normalizeRawJSON(req.MacroTargets),
		CycleConfig:  normalizeRawJSON(req.CycleConfig),
		TaperConfig:  normalizeRawJSON(req.TaperConfig),
	}
	if err := s.dao.Create(plan); err != nil {
		return nil, errors.New("创建饮食规划失败")
	}
	dto := plan.ToDTO()
	return &dto, nil
}

func (s *DietPlanService) Update(userID uint, clientID string, req *model.UpsertDietPlanRequest) (*model.DietPlanDTO, error) {
	if err := ValidateDietPlanRequest(req); err != nil {
		return nil, err
	}
	plan, err := s.dao.FindByClientID(userID, clientID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDietPlanNotFound
		}
		return nil, errors.New("查询饮食规划失败")
	}

	plan.Name = strings.TrimSpace(req.Name)
	plan.Type = req.Type
	if req.TemplateID != nil {
		plan.TemplateID = req.TemplateID
	}
	if req.StartedAt != "" {
		plan.StartedAt = req.StartedAt
	}
	plan.MacroTargets = normalizeRawJSON(req.MacroTargets)
	plan.CycleConfig = normalizeRawJSON(req.CycleConfig)
	plan.TaperConfig = normalizeRawJSON(req.TaperConfig)
	if req.IsActive != nil {
		plan.IsActive = *req.IsActive
	}

	if err := s.dao.Update(plan); err != nil {
		return nil, errors.New("更新饮食规划失败")
	}
	dto := plan.ToDTO()
	return &dto, nil
}

func (s *DietPlanService) Delete(userID uint, clientID string) error {
	return s.dao.Delete(userID, clientID)
}

func (s *DietPlanService) SetActive(userID uint, clientID string, active bool) (*model.DietPlanDTO, error) {
	plan, err := s.dao.SetActive(userID, clientID, active)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDietPlanNotFound
		}
		return nil, errors.New("切换方案状态失败")
	}
	dto := plan.ToDTO()
	return &dto, nil
}
