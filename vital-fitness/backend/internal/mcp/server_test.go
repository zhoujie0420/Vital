package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"vital-fitness/backend/internal/model"
)

type fakeBackend struct {
	createdTemplate *model.SaveWorkoutTemplateRequest
	savedSchedule   map[string]WeeklyScheduleDay
	createdPlan     *model.UpsertDietPlanRequest
	activatedPlan   bool
	createdCombo    *model.CreateMealComboRequest
	loggedWeight    *model.CreateWeightRequest
}

func (f *fakeBackend) GetProfile(userID uint) (*model.UserProfile, error) {
	return &model.UserProfile{ID: userID, Nickname: "Tester", Height: 178, Weight: 74, WeeklyWorkoutGoal: 4}, nil
}
func (f *fakeBackend) GetFitnessSummary(userID uint) (map[string]interface{}, error) {
	return map[string]interface{}{"user_id": userID, "weekly_sessions": 3}, nil
}
func (f *fakeBackend) ListExercises(userID uint, category, keyword string) ([]model.Exercise, error) {
	return []model.Exercise{
		{ID: 1, Name: "杠铃卧推", Category: "胸部"},
		{ID: 2, Name: "杠铃深蹲", Category: "腿部"},
	}, nil
}
func (f *fakeBackend) ListWorkoutTemplates(userID uint) ([]model.WorkoutTemplateDTO, error) {
	return []model.WorkoutTemplateDTO{{ID: 10, Name: "推日"}}, nil
}
func (f *fakeBackend) CreateWorkoutTemplate(userID uint, req *model.SaveWorkoutTemplateRequest) (*model.WorkoutTemplateDTO, error) {
	f.createdTemplate = req
	return &model.WorkoutTemplateDTO{ID: 99, Name: req.Name, Exercises: req.Exercises}, nil
}
func (f *fakeBackend) SetWeeklySchedule(userID uint, schedule map[string]WeeklyScheduleDay, weeklyGoal *int) (*model.UserProfile, error) {
	f.savedSchedule = schedule
	goal := 4
	if weeklyGoal != nil {
		goal = *weeklyGoal
	}
	return &model.UserProfile{ID: userID, WeeklyWorkoutGoal: goal}, nil
}
func (f *fakeBackend) ListDietPlans(userID uint) ([]model.DietPlanDTO, error) {
	return []model.DietPlanDTO{{ID: "p1", Name: "均衡饮食", IsActive: true}}, nil
}
func (f *fakeBackend) CreateDietPlan(userID uint, req *model.UpsertDietPlanRequest, activate bool) (*model.DietPlanDTO, error) {
	f.createdPlan = req
	f.activatedPlan = activate
	return &model.DietPlanDTO{ID: "plan_ai_1", Name: req.Name, Type: req.Type, IsActive: activate}, nil
}
func (f *fakeBackend) CreateMealCombo(userID uint, req *model.CreateMealComboRequest) (*model.MealComboDTO, error) {
	f.createdCombo = req
	return &model.MealComboDTO{ID: 7, Name: req.Name, Items: req.Items}, nil
}
func (f *fakeBackend) LogWeight(userID uint, req *model.CreateWeightRequest) (*model.WeightRecord, error) {
	f.loggedWeight = req
	return &model.WeightRecord{ID: 55, UserID: userID, Weight: req.Weight}, nil
}

func TestMCPHandshakeAndToolCatalog(t *testing.T) {
	srv := NewServer(&fakeBackend{})

	resp, isNotif := srv.HandleRequest(context.Background(), 42, &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "initialize",
		Params:  json.RawMessage(`{"protocolVersion":"2025-03-26"}`),
	})
	if isNotif || resp == nil || resp.Error != nil {
		t.Fatalf("initialize failed: %+v", resp)
	}

	notifResp, isNotif := srv.HandleRequest(context.Background(), 42, &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "notifications/initialized",
	})
	if !isNotif || notifResp != nil {
		t.Fatalf("expected notification handling, got resp=%+v isNotif=%v", notifResp, isNotif)
	}

	listResp, _ := srv.HandleRequest(context.Background(), 42, &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`2`),
		Method:  "tools/list",
	})
	if listResp.Error != nil {
		t.Fatalf("tools/list error: %+v", listResp.Error)
	}
	if len(srv.Tools()) != 10 {
		t.Fatalf("expected 10 MCP tools, got %d", len(srv.Tools()))
	}
}

func TestMCPPlanningToolsEndToEnd(t *testing.T) {
	fb := &fakeBackend{}
	srv := NewServer(fb)

	// 1. Create workout template
	resp, _ := srv.HandleRequest(context.Background(), 7, &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`10`),
		Method:  "tools/call",
		Params: json.RawMessage(`{
			"name": "create_workout_template",
			"arguments": {
				"name": "四分化·胸三头",
				"exercises": [{"exercise_id": 1, "default_sets": 4, "rest_time": 90}]
			}
		}`),
	})
	res := resp.Result.(ToolCallResult)
	if res.IsError || fb.createdTemplate == nil || fb.createdTemplate.Name != "四分化·胸三头" {
		t.Fatalf("create_workout_template failed: %+v", res)
	}

	// 2. Set weekly schedule
	resp, _ = srv.HandleRequest(context.Background(), 7, &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`11`),
		Method:  "tools/call",
		Params: json.RawMessage(`{
			"name": "set_weekly_schedule",
			"arguments": {
				"weekly_workout_goal": 4,
				"schedule": {
					"1": {"type": "custom", "id": 99, "title": "胸三头"},
					"3": {"type": "rest"}
				}
			}
		}`),
	})
	res = resp.Result.(ToolCallResult)
	if res.IsError || fb.savedSchedule["1"].Title != "胸三头" || fb.savedSchedule["3"].Title != "休息日" {
		t.Fatalf("set_weekly_schedule failed: %+v", res)
	}

	// 3. Reject invalid weekday key
	resp, _ = srv.HandleRequest(context.Background(), 7, &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`12`),
		Method:  "tools/call",
		Params: json.RawMessage(`{
			"name": "set_weekly_schedule",
			"arguments": {
				"schedule": {"8": {"type": "rest"}}
			}
		}`),
	})
	res = resp.Result.(ToolCallResult)
	if !res.IsError || !strings.Contains(res.Content[0].Text, "invalid weekday key") {
		t.Fatalf("expected invalid weekday error, got %+v", res)
	}

	// 4. Create & activate diet plan
	resp, _ = srv.HandleRequest(context.Background(), 7, &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`13`),
		Method:  "tools/call",
		Params: json.RawMessage(`{
			"name": "create_diet_plan",
			"arguments": {
				"name": "AI 减脂碳循环",
				"type": "carb_cycle",
				"activate": true,
				"macro_targets": {"calories": 2000, "protein": 160, "carbs": 210, "fat": 55}
			}
		}`),
	})
	res = resp.Result.(ToolCallResult)
	if res.IsError || !fb.activatedPlan || fb.createdPlan == nil {
		t.Fatalf("create_diet_plan failed: %+v", res)
	}

	// 5. Log weight
	resp, _ = srv.HandleRequest(context.Background(), 7, &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`14`),
		Method:  "tools/call",
		Params: json.RawMessage(`{
			"name": "log_weight",
			"arguments": {"weight": 72.6, "record_date": "2026-12-20", "note": "晨起空腹"}
		}`),
	})
	res = resp.Result.(ToolCallResult)
	if res.IsError || fb.loggedWeight == nil || fb.loggedWeight.Weight != 72.6 {
		t.Fatalf("log_weight failed: %+v", res)
	}
}
