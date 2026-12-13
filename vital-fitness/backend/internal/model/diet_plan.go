package model

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// MacroTargets 每日宏量营养素目标
type MacroTargets struct {
	Calories float64 `json:"calories"`
	Protein  float64 `json:"protein"`
	Carbs    float64 `json:"carbs"`
	Fat      float64 `json:"fat"`
}

// DietPlan 用户饮食规划表
type DietPlan struct {
	ID        uint           `gorm:"primarykey" json:"-"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	ClientID     string  `gorm:"size:64;not null;uniqueIndex:idx_diet_plan_user_client" json:"id"`
	UserID       uint    `gorm:"not null;uniqueIndex:idx_diet_plan_user_client;index" json:"userId"`
	TemplateID   *string `gorm:"size:64" json:"templateId"`
	Name         string  `gorm:"size:100;not null" json:"name"`
	Type         string  `gorm:"size:32;not null;default:'fixed'" json:"type"` // fixed, carb_cycle, carb_taper
	IsActive     bool    `gorm:"default:false;index" json:"isActive"`
	StartedAt    string  `gorm:"size:64" json:"startedAt"`
	MacroTargets string  `gorm:"type:text;not null" json:"-"`
	CycleConfig  string  `gorm:"type:text" json:"-"`
	TaperConfig  string  `gorm:"type:text" json:"-"`
}

func (DietPlan) TableName() string { return "diet_plans" }

// DietPlanDTO 前后端一致的 JSON 传输结构
type DietPlanDTO struct {
	ID           string          `json:"id"`
	UserID       uint            `json:"userId"`
	TemplateID   *string         `json:"templateId"`
	Name         string          `json:"name"`
	Type         string          `json:"type"`
	IsActive     bool            `json:"isActive"`
	StartedAt    string          `json:"startedAt"`
	CreatedAt    string          `json:"createdAt"`
	MacroTargets json.RawMessage `json:"macroTargets"`
	CycleConfig  json.RawMessage `json:"cycleConfig"`
	TaperConfig  json.RawMessage `json:"taperConfig"`
}

// ToDTO 将数据库模型转换为前端所需结构
func (p *DietPlan) ToDTO() DietPlanDTO {
	dto := DietPlanDTO{
		ID:           p.ClientID,
		UserID:       p.UserID,
		TemplateID:   p.TemplateID,
		Name:         p.Name,
		Type:         p.Type,
		IsActive:     p.IsActive,
		StartedAt:    p.StartedAt,
		CreatedAt:    p.CreatedAt.UTC().Format(time.RFC3339),
		MacroTargets: json.RawMessage("null"),
		CycleConfig:  json.RawMessage("null"),
		TaperConfig:  json.RawMessage("null"),
	}
	if p.MacroTargets != "" {
		dto.MacroTargets = json.RawMessage(p.MacroTargets)
	}
	if p.CycleConfig != "" {
		dto.CycleConfig = json.RawMessage(p.CycleConfig)
	}
	if p.TaperConfig != "" {
		dto.TaperConfig = json.RawMessage(p.TaperConfig)
	}
	return dto
}

// UpsertDietPlanRequest 创建或更新饮食规划请求
type UpsertDietPlanRequest struct {
	ID           string          `json:"id"`
	TemplateID   *string         `json:"templateId"`
	Name         string          `json:"name" binding:"required"`
	Type         string          `json:"type" binding:"required"`
	IsActive     *bool           `json:"isActive,omitempty"`
	StartedAt    string          `json:"startedAt"`
	MacroTargets json.RawMessage `json:"macroTargets" binding:"required"`
	CycleConfig  json.RawMessage `json:"cycleConfig"`
	TaperConfig  json.RawMessage `json:"taperConfig"`
}
