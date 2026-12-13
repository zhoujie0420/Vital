package service

import (
	"encoding/json"
	"errors"
	"testing"

	"vital-fitness/backend/internal/model"
)

func TestValidateDietPlanRequest(t *testing.T) {
	validMacros := json.RawMessage(`{"calories":2000,"protein":140,"carbs":200,"fat":65}`)

	t.Run("valid fixed plan", func(t *testing.T) {
		err := ValidateDietPlanRequest(&model.UpsertDietPlanRequest{
			Name:         "均衡饮食",
			Type:         "fixed",
			MacroTargets: validMacros,
		})
		if err != nil {
			t.Fatalf("expected valid plan, got %v", err)
		}
	})

	t.Run("invalid type rejected", func(t *testing.T) {
		err := ValidateDietPlanRequest(&model.UpsertDietPlanRequest{
			Name:         "未知方案",
			Type:         "keto_unknown",
			MacroTargets: validMacros,
		})
		if !errors.Is(err, ErrInvalidDietPlanType) {
			t.Fatalf("expected ErrInvalidDietPlanType, got %v", err)
		}
	})

	t.Run("zero calories rejected", func(t *testing.T) {
		err := ValidateDietPlanRequest(&model.UpsertDietPlanRequest{
			Name:         "无效热量",
			Type:         "fixed",
			MacroTargets: json.RawMessage(`{"calories":0,"protein":100,"carbs":100,"fat":50}`),
		})
		if !errors.Is(err, ErrInvalidDietPlanMacros) {
			t.Fatalf("expected ErrInvalidDietPlanMacros, got %v", err)
		}
	})

	t.Run("negative macro rejected", func(t *testing.T) {
		err := ValidateDietPlanRequest(&model.UpsertDietPlanRequest{
			Name:         "负营养素",
			Type:         "carb_cycle",
			MacroTargets: json.RawMessage(`{"calories":2000,"protein":-10,"carbs":100,"fat":50}`),
		})
		if !errors.Is(err, ErrInvalidDietPlanMacros) {
			t.Fatalf("expected ErrInvalidDietPlanMacros, got %v", err)
		}
	})
}

func TestDietPlanToDTO(t *testing.T) {
	tpl := "tpl_balanced"
	plan := &model.DietPlan{
		ClientID:     "plan_1",
		UserID:       9,
		TemplateID:   &tpl,
		Name:         "均衡饮食",
		Type:         "fixed",
		IsActive:     true,
		StartedAt:    "2026-05-06T00:00:00Z",
		MacroTargets: `{"calories":2100,"protein":130,"carbs":235,"fat":70}`,
	}
	dto := plan.ToDTO()
	if dto.ID != "plan_1" || !dto.IsActive || string(dto.CycleConfig) != "null" {
		t.Fatalf("unexpected DTO: %+v", dto)
	}
}
