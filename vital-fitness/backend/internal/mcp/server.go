package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"vital-fitness/backend/internal/model"
)

const (
	ProtocolVersion = "2025-03-26"
	ServerName      = "vital-fitness-mcp"
	ServerVersion   = "2.21.0"
)

// JSONRPCRequest 标准 JSON-RPC 2.0 请求结构
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// JSONRPCError 标准 JSON-RPC 2.0 错误结构
type JSONRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// JSONRPCResponse 标准 JSON-RPC 2.0 响应结构
type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  interface{}     `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

// ToolDefinition MCP Tool 元数据与 JSON Schema
type ToolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// ToolCallResult MCP tools/call 标准返回结构
type ToolCallResult struct {
	Content []ToolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

type ToolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// WeeklyScheduleDay 每周排程单日配置
type WeeklyScheduleDay struct {
	Type  string      `json:"type"`            // custom | builtin | rest
	ID    interface{} `json:"id,omitempty"`    // template id (number or builtin slug)
	Title string      `json:"title,omitempty"` // display title
}

// Backend 定义 MCP Server 依赖的业务能力接口，便于单测解耦
type Backend interface {
	GetProfile(userID uint) (*model.UserProfile, error)
	GetFitnessSummary(userID uint) (map[string]interface{}, error)
	ListExercises(userID uint, category, keyword string) ([]model.Exercise, error)
	ListWorkoutTemplates(userID uint) ([]model.WorkoutTemplateDTO, error)
	CreateWorkoutTemplate(userID uint, req *model.SaveWorkoutTemplateRequest) (*model.WorkoutTemplateDTO, error)
	UpdateWorkoutTemplate(id, userID uint, req *model.SaveWorkoutTemplateRequest) (*model.WorkoutTemplateDTO, error)
	DeleteWorkoutTemplate(id, userID uint) error
	GetDietRecords(userID uint, date string, limit int) ([]model.DietRecord, error)
	SetWeeklySchedule(userID uint, schedule map[string]WeeklyScheduleDay, weeklyGoal *int) (*model.UserProfile, error)
	ListDietPlans(userID uint) ([]model.DietPlanDTO, error)
	CreateDietPlan(userID uint, req *model.UpsertDietPlanRequest, activate bool) (*model.DietPlanDTO, error)
	CreateMealCombo(userID uint, req *model.CreateMealComboRequest) (*model.MealComboDTO, error)
	LogWeight(userID uint, req *model.CreateWeightRequest) (*model.WeightRecord, error)
	LogDiet(userID uint, req *model.CreateDietRequest) (*model.DietRecord, error)
	LogWorkout(userID uint, req *model.CreateWorkoutSessionRequest) (*model.WorkoutSessionSummary, error)
	LogWater(userID uint, req *model.AddWaterRequest) (*model.DailyWaterResponse, error)
	SearchFoods(userID uint, keyword, category string) ([]model.Food, error)
	GetWeeklyReport(userID uint) (*model.WeeklyReportResponse, error)
}

type Server struct {
	backend Backend
	tools   []ToolDefinition
}

func NewServer(backend Backend) *Server {
	return &Server{
		backend: backend,
		tools:   buildToolDefinitions(),
	}
}

func (s *Server) Tools() []ToolDefinition {
	return s.tools
}

// HandleRequest 处理单条 JSON-RPC 2.0 MCP 请求；若为 notification 返回 (nil, true)
func (s *Server) HandleRequest(ctx context.Context, userID uint, req *JSONRPCRequest) (*JSONRPCResponse, bool) {
	if req == nil || strings.TrimSpace(req.Method) == "" {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			Error:   &JSONRPCError{Code: -32600, Message: "Invalid Request"},
		}, false
	}

	isNotification := len(req.ID) == 0 || string(req.ID) == "null"

	switch req.Method {
	case "notifications/initialized", "notifications/cancelled":
		return nil, true

	case "ping":
		return &JSONRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]interface{}{}}, false

	case "initialize":
		proto := ProtocolVersion
		var initParams struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if len(req.Params) > 0 && json.Unmarshal(req.Params, &initParams) == nil && initParams.ProtocolVersion != "" {
			proto = initParams.ProtocolVersion
		}
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"protocolVersion": proto,
				"capabilities": map[string]interface{}{
					"tools": map[string]interface{}{
						"listChanged": false,
					},
				},
				"serverInfo": map[string]interface{}{
					"name":    ServerName,
					"version": ServerVersion,
				},
				"instructions": "Vital Fitness personal MCP server. Always call get_profile_and_goals and list_exercises before creating workout templates or logging workouts so every exercise_id is real. Use create_workout_template + set_weekly_schedule for training splits, create_diet_plan / create_meal_combo for nutrition plans, and log_workout / log_diet / log_water / log_weight for daily logging.",
			},
		}, false

	case "tools/list":
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"tools": s.tools,
			},
		}, false

	case "tools/call":
		var callParams struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &callParams); err != nil || strings.TrimSpace(callParams.Name) == "" {
			return &JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &JSONRPCError{Code: -32602, Message: "Invalid params: tool name is required"},
			}, false
		}
		res := s.executeTool(ctx, userID, callParams.Name, callParams.Arguments)
		if isNotification {
			return nil, true
		}
		return &JSONRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: res}, false

	default:
		if isNotification {
			return nil, true
		}
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &JSONRPCError{Code: -32601, Message: fmt.Sprintf("Method not found: %s", req.Method)},
		}, false
	}
}

func (s *Server) executeTool(_ context.Context, userID uint, name string, rawArgs json.RawMessage) ToolCallResult {
	if s.backend == nil {
		return toolError("MCP backend is not configured")
	}
	if len(rawArgs) == 0 {
		rawArgs = json.RawMessage("{}")
	}

	switch name {
	case "get_profile_and_goals":
		profile, err := s.backend.GetProfile(userID)
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(profile)

	case "get_fitness_summary":
		summary, err := s.backend.GetFitnessSummary(userID)
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(summary)

	case "list_exercises":
		var args struct {
			Category string `json:"category"`
			Keyword  string `json:"keyword"`
			Limit    int    `json:"limit"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		list, err := s.backend.ListExercises(userID, strings.TrimSpace(args.Category), strings.TrimSpace(args.Keyword))
		if err != nil {
			return toolError(err.Error())
		}
		limit := args.Limit
		if limit <= 0 || limit > 200 {
			limit = 150
		}
		if len(list) > limit {
			list = list[:limit]
		}
		type slimExercise struct {
			ID       uint   `json:"id"`
			Name     string `json:"name"`
			Category string `json:"category"`
		}
		out := make([]slimExercise, 0, len(list))
		for _, e := range list {
			out = append(out, slimExercise{ID: e.ID, Name: e.Name, Category: e.Category})
		}
		return toolJSON(map[string]interface{}{
			"count":     len(out),
			"exercises": out,
		})

	case "list_workout_templates":
		list, err := s.backend.ListWorkoutTemplates(userID)
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"count":     len(list),
			"templates": list,
		})

	case "create_workout_template":
		var args struct {
			Name        string                       `json:"name"`
			Description string                       `json:"description"`
			Exercises   []model.TemplateExerciseItem `json:"exercises"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		if strings.TrimSpace(args.Name) == "" {
			return toolError("name is required")
		}
		if len(args.Exercises) == 0 {
			return toolError("exercises must contain at least 1 exercise with a valid exercise_id (call list_exercises first)")
		}
		created, err := s.backend.CreateWorkoutTemplate(userID, &model.SaveWorkoutTemplateRequest{
			Name:        strings.TrimSpace(args.Name),
			Description: strings.TrimSpace(args.Description),
			Exercises:   args.Exercises,
		})
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"status":   "created",
			"template": created,
		})

	case "set_weekly_schedule":
		var args struct {
			Schedule          map[string]WeeklyScheduleDay `json:"schedule"`
			WeeklyWorkoutGoal *int                         `json:"weekly_workout_goal"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		if len(args.Schedule) == 0 {
			return toolError("schedule is required (keys '1'..'7' for Monday..Sunday)")
		}
		normalized, err := normalizeWeeklySchedule(args.Schedule)
		if err != nil {
			return toolError(err.Error())
		}
		profile, err := s.backend.SetWeeklySchedule(userID, normalized, args.WeeklyWorkoutGoal)
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"status":              "updated",
			"weekly_workout_goal": profile.WeeklyWorkoutGoal,
			"workout_schedule":    normalized,
		})

	case "list_diet_plans":
		list, err := s.backend.ListDietPlans(userID)
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"count": len(list),
			"plans": list,
		})

	case "create_diet_plan":
		var args struct {
			Name         string          `json:"name"`
			Type         string          `json:"type"`
			Activate     bool            `json:"activate"`
			MacroTargets json.RawMessage `json:"macro_targets"`
			CycleConfig  json.RawMessage `json:"cycle_config"`
			TaperConfig  json.RawMessage `json:"taper_config"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		if strings.TrimSpace(args.Name) == "" {
			return toolError("name is required")
		}
		planType := strings.TrimSpace(args.Type)
		if planType == "" {
			planType = "fixed"
		}
		if len(args.MacroTargets) == 0 {
			return toolError("macro_targets ({calories, protein, carbs, fat}) is required")
		}
		activeFlag := args.Activate
		created, err := s.backend.CreateDietPlan(userID, &model.UpsertDietPlanRequest{
			Name:         strings.TrimSpace(args.Name),
			Type:         planType,
			IsActive:     &activeFlag,
			StartedAt:    time.Now().UTC().Format(time.RFC3339),
			MacroTargets: args.MacroTargets,
			CycleConfig:  args.CycleConfig,
			TaperConfig:  args.TaperConfig,
		}, args.Activate)
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"status": "created",
			"plan":   created,
		})

	case "create_meal_combo":
		var args struct {
			Name  string                `json:"name"`
			Items []model.MealComboItem `json:"items"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		if strings.TrimSpace(args.Name) == "" || len(args.Items) == 0 {
			return toolError("name and at least one item are required")
		}
		created, err := s.backend.CreateMealCombo(userID, &model.CreateMealComboRequest{
			Name:  strings.TrimSpace(args.Name),
			Items: args.Items,
		})
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"status": "created",
			"combo":  created,
		})

	case "log_weight":
		var args struct {
			Weight     float64 `json:"weight"`
			RecordDate string  `json:"record_date"`
			BodyFat    float64 `json:"body_fat"`
			Waist      float64 `json:"waist"`
			Note       string  `json:"note"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		if args.Weight <= 0 || args.Weight > 400 {
			return toolError("weight must be between 1 and 400 kg")
		}
		recordTime := time.Now()
		if strings.TrimSpace(args.RecordDate) != "" {
			if parsed, err := time.Parse("2006-01-02", strings.TrimSpace(args.RecordDate)); err == nil {
				recordTime = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 12, 0, 0, 0, time.Local)
			} else if parsedRFC, err2 := time.Parse(time.RFC3339, strings.TrimSpace(args.RecordDate)); err2 == nil {
				recordTime = parsedRFC
			}
		}
		rec, err := s.backend.LogWeight(userID, &model.CreateWeightRequest{
			RecordDate: recordTime,
			Weight:     args.Weight,
			BodyFat:    args.BodyFat,
			Waist:      args.Waist,
			Note:       strings.TrimSpace(args.Note),
		})
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"status": "logged",
			"record": rec,
		})

	case "log_diet":
		var args struct {
			MealType      string                `json:"meal_type"`
			RecordDate    string                `json:"record_date"`
			TotalCalories float64               `json:"total_calories"`
			Protein       float64               `json:"protein"`
			Carbs         float64               `json:"carbs"`
			Fat           float64               `json:"fat"`
			Items         []model.MealComboItem `json:"items"`
			Notes         string                `json:"notes"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		mealType := strings.TrimSpace(args.MealType)
		switch mealType {
		case "breakfast", "lunch", "dinner", "snack":
		default:
			return toolError("meal_type must be one of: breakfast, lunch, dinner, snack")
		}
		if len(args.Items) > 0 && args.TotalCalories <= 0 {
			for _, it := range args.Items {
				args.TotalCalories += it.Calories
				args.Protein += it.Protein
				args.Carbs += it.Carbs
				args.Fat += it.Fat
			}
		}
		if args.TotalCalories <= 0 {
			return toolError("total_calories must be > 0 (or provide items with calories)")
		}
		if len(args.Items) == 0 {
			name := strings.TrimSpace(args.Notes)
			if name == "" {
				name = "AI 对话记录饮食"
			}
			args.Items = []model.MealComboItem{{
				Name:     name,
				Grams:    100,
				Calories: args.TotalCalories,
				Protein:  args.Protein,
				Carbs:    args.Carbs,
				Fat:      args.Fat,
			}}
		}
		itemsJSON, err := json.Marshal(args.Items)
		if err != nil {
			return toolError("failed to serialize items: " + err.Error())
		}
		recordTime := parseFlexibleDate(args.RecordDate)
		rec, err := s.backend.LogDiet(userID, &model.CreateDietRequest{
			RecordDate:    recordTime,
			MealType:      mealType,
			FoodItems:     string(itemsJSON),
			TotalCalories: args.TotalCalories,
			Protein:       args.Protein,
			Carbs:         args.Carbs,
			Fat:           args.Fat,
			Notes:         strings.TrimSpace(args.Notes),
		})
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"status": "logged",
			"record": rec,
		})

	case "log_workout":
		var args struct {
			SessionTitle    string                       `json:"session_title"`
			WorkoutDate     string                       `json:"workout_date"`
			DurationSeconds int                          `json:"duration_seconds"`
			Notes           string                       `json:"notes"`
			Items           []model.WorkoutSessionItem   `json:"items"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		if len(args.Items) == 0 {
			return toolError("items must contain at least 1 exercise with exercise_id and set_details (call list_exercises first)")
		}
		for i := range args.Items {
			if args.Items[i].ExerciseID == 0 || len(args.Items[i].SetDetails) == 0 {
				return toolError("each workout item requires exercise_id and non-empty set_details")
			}
		}
		summary, err := s.backend.LogWorkout(userID, &model.CreateWorkoutSessionRequest{
			SessionTitle:    strings.TrimSpace(args.SessionTitle),
			WorkoutDate:     parseFlexibleDate(args.WorkoutDate),
			DurationSeconds: args.DurationSeconds,
			Notes:           strings.TrimSpace(args.Notes),
			Items:           args.Items,
		})
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"status":  "logged",
			"summary": summary,
		})

	case "log_water":
		var args struct {
			AmountML   int    `json:"amount_ml"`
			RecordDate string `json:"record_date"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		if args.AmountML <= 0 || args.AmountML > 5000 {
			return toolError("amount_ml must be between 1 and 5000")
		}
		resp, err := s.backend.LogWater(userID, &model.AddWaterRequest{
			AmountML:   args.AmountML,
			RecordDate: strings.TrimSpace(args.RecordDate),
		})
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"status": "logged",
			"water":  resp,
		})

	case "search_foods":
		var args struct {
			Keyword  string `json:"keyword"`
			Category string `json:"category"`
			Limit    int    `json:"limit"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		foods, err := s.backend.SearchFoods(userID, strings.TrimSpace(args.Keyword), strings.TrimSpace(args.Category))
		if err != nil {
			return toolError(err.Error())
		}
		limit := args.Limit
		if limit <= 0 || limit > 100 {
			limit = 30
		}
		if len(foods) > limit {
			foods = foods[:limit]
		}
		type slimFood struct {
			ID       uint    `json:"id"`
			Name     string  `json:"name"`
			Category string  `json:"category"`
			Calories float64 `json:"calories_per_100g"`
			Protein  float64 `json:"protein_per_100g"`
			Carbs    float64 `json:"carbs_per_100g"`
			Fat      float64 `json:"fat_per_100g"`
		}
		out := make([]slimFood, 0, len(foods))
		for _, f := range foods {
			out = append(out, slimFood{
				ID: f.ID, Name: f.Name, Category: f.Category,
				Calories: f.Calories, Protein: f.Protein, Carbs: f.Carbs, Fat: f.Fat,
			})
		}
		return toolJSON(map[string]interface{}{
			"count": len(out),
			"foods": out,
		})

	case "get_weekly_report":
		rep, err := s.backend.GetWeeklyReport(userID)
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(rep)

	case "update_workout_template":
		var args struct {
			TemplateID  uint                         `json:"template_id"`
			Name        string                       `json:"name"`
			Description string                       `json:"description"`
			Exercises   []model.TemplateExerciseItem `json:"exercises"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		if args.TemplateID == 0 {
			return toolError("template_id is required")
		}
		if strings.TrimSpace(args.Name) == "" || len(args.Exercises) == 0 {
			return toolError("name and non-empty exercises are required")
		}
		updated, err := s.backend.UpdateWorkoutTemplate(args.TemplateID, userID, &model.SaveWorkoutTemplateRequest{
			Name:        strings.TrimSpace(args.Name),
			Description: strings.TrimSpace(args.Description),
			Exercises:   args.Exercises,
		})
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"status":   "updated",
			"template": updated,
		})

	case "delete_workout_template":
		var args struct {
			TemplateID uint `json:"template_id"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		if args.TemplateID == 0 {
			return toolError("template_id is required")
		}
		if err := s.backend.DeleteWorkoutTemplate(args.TemplateID, userID); err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"status":      "deleted",
			"template_id": args.TemplateID,
		})

	case "get_diet_records":
		var args struct {
			Date  string `json:"date"`
			Limit int    `json:"limit"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolError("invalid arguments: " + err.Error())
		}
		recs, err := s.backend.GetDietRecords(userID, strings.TrimSpace(args.Date), args.Limit)
		if err != nil {
			return toolError(err.Error())
		}
		return toolJSON(map[string]interface{}{
			"count":   len(recs),
			"records": recs,
		})

	default:
		return toolError(fmt.Sprintf("Unknown tool: %s", name))
	}
}

func parseFlexibleDate(raw string) time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Now()
	}
	if parsed, err := time.Parse("2006-01-02", s); err == nil {
		return time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 12, 0, 0, 0, time.Local)
	}
	if parsedRFC, err := time.Parse(time.RFC3339, s); err == nil {
		return parsedRFC
	}
	return time.Now()
}

func normalizeWeeklySchedule(raw map[string]WeeklyScheduleDay) (map[string]WeeklyScheduleDay, error) {
	out := make(map[string]WeeklyScheduleDay)
	for k, v := range raw {
		dayKey := strings.TrimSpace(k)
		if len(dayKey) != 1 || dayKey[0] < '1' || dayKey[0] > '7' {
			return nil, fmt.Errorf("invalid weekday key %q: must be '1' (Mon) through '7' (Sun)", k)
		}
		dayType := strings.TrimSpace(v.Type)
		switch dayType {
		case "rest":
			title := strings.TrimSpace(v.Title)
			if title == "" {
				title = "休息日"
			}
			out[dayKey] = WeeklyScheduleDay{Type: "rest", ID: "rest", Title: title}
		case "custom", "builtin":
			title := strings.TrimSpace(v.Title)
			if title == "" {
				return nil, fmt.Errorf("day %s requires a non-empty title", dayKey)
			}
			out[dayKey] = WeeklyScheduleDay{Type: dayType, ID: v.ID, Title: title}
		default:
			return nil, errors.New("each schedule day type must be 'custom', 'builtin', or 'rest'")
		}
	}
	return out, nil
}

func toolJSON(v interface{}) ToolCallResult {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return toolError("failed to marshal result: " + err.Error())
	}
	return ToolCallResult{
		Content: []ToolContent{{Type: "text", Text: string(b)}},
	}
}

func toolError(msg string) ToolCallResult {
	return ToolCallResult{
		Content: []ToolContent{{Type: "text", Text: msg}},
		IsError: true,
	}
}

func buildToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "get_profile_and_goals",
			Description: "Read the user's body metrics (height, weight, target weight, gender), weekly workout goal, daily water goal, and current Monday-Sunday workout schedule.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "get_fitness_summary",
			Description: "Get a comprehensive snapshot of the user's recent fitness activity: total/weekly workout sessions, streak, latest weight records, recent 14-day workouts, today's calories, and active diet plan.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "list_exercises",
			Description: "Search and list available exercises from Vital Fitness's 118+ exercise library (plus the user's custom exercises). Always call this before create_workout_template to obtain exact exercise_id values.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"category": map[string]interface{}{
						"type":        "string",
						"description": "Optional muscle group filter: 胸部, 背部, 腿部, 肩部, 手臂, 核心, 有氧",
					},
					"keyword": map[string]interface{}{
						"type":        "string",
						"description": "Optional Chinese keyword search, e.g. 卧推, 深蹲, 划船",
					},
					"limit": map[string]interface{}{
						"type":        "integer",
						"description": "Max items to return (default 150)",
					},
				},
			},
		},
		{
			Name:        "list_workout_templates",
			Description: "List all custom cloud workout templates owned by the user.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "create_workout_template",
			Description: "Create a new custom workout template in the user's Vital Fitness account so they can start it in 1 tap inside the WeChat Mini Program or Web app.",
			InputSchema: map[string]interface{}{
				"type":     "object",
				"required": []string{"name", "exercises"},
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Template name, e.g. '增肌推日（胸肩三头）'",
					},
					"description": map[string]interface{}{
						"type":        "string",
						"description": "Short description or training focus",
					},
					"exercises": map[string]interface{}{
						"type":        "array",
						"description": "Ordered list of exercises using real exercise_id values from list_exercises",
						"items": map[string]interface{}{
							"type":     "object",
							"required": []string{"exercise_id"},
							"properties": map[string]interface{}{
								"exercise_id":  map[string]interface{}{"type": "integer", "description": "Real exercise ID"},
								"default_sets": map[string]interface{}{"type": "integer", "description": "Default working sets (1-12, default 4)"},
								"rest_time":    map[string]interface{}{"type": "integer", "description": "Rest seconds between sets (default 90)"},
							},
						},
					},
				},
			},
		},
		{
			Name:        "set_weekly_schedule",
			Description: "Set the user's Monday-Sunday ('1'..'7') weekly workout schedule using custom template IDs, builtin routine IDs, or 'rest' days. Immediately syncs to the app's Home and Training Plan pages.",
			InputSchema: map[string]interface{}{
				"type":     "object",
				"required": []string{"schedule"},
				"properties": map[string]interface{}{
					"weekly_workout_goal": map[string]interface{}{
						"type":        "integer",
						"description": "Optional target training sessions per week (1-7)",
					},
					"schedule": map[string]interface{}{
						"type":        "object",
						"description": "Map of weekday '1' (Mon) .. '7' (Sun) to { type: 'custom'|'builtin'|'rest', id, title }",
					},
				},
			},
		},
		{
			Name:        "list_diet_plans",
			Description: "List all diet plans (fixed, carb_cycle, carb_taper) in the user's account and see which one is currently active.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "create_diet_plan",
			Description: "Create a personalized diet plan (fixed, carb_cycle, or carb_taper) with daily macro targets, and optionally activate it immediately.",
			InputSchema: map[string]interface{}{
				"type":     "object",
				"required": []string{"name", "type", "macro_targets"},
				"properties": map[string]interface{}{
					"name": map[string]interface{}{"type": "string", "description": "Plan name, e.g. '减脂碳循环方案'"},
					"type": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"fixed", "carb_cycle", "carb_taper"},
						"description": "Plan strategy type",
					},
					"activate": map[string]interface{}{
						"type":        "boolean",
						"description": "If true, immediately set this plan as the active diet plan",
					},
					"macro_targets": map[string]interface{}{
						"type":     "object",
						"required": []string{"calories", "protein", "carbs", "fat"},
						"properties": map[string]interface{}{
							"calories": map[string]interface{}{"type": "number"},
							"protein":  map[string]interface{}{"type": "number"},
							"carbs":    map[string]interface{}{"type": "number"},
							"fat":      map[string]interface{}{"type": "number"},
						},
					},
					"cycle_config": map[string]interface{}{
						"type":        "object",
						"description": "Required when type='carb_cycle': { dayMap: {'0':'low','1':'high',...}, highDayTargets: {calories,protein,carbs,fat}, lowDayTargets: {calories,protein,carbs,fat} }",
					},
					"taper_config": map[string]interface{}{
						"type":        "object",
						"description": "Required when type='carb_taper': { totalWeeks: 8, weeklyReduction: 15 }",
					},
				},
			},
		},
		{
			Name:        "create_meal_combo",
			Description: "Save a reusable cloud meal combo (e.g. '高蛋白减脂午餐') with concrete food items and macros so the user can log the entire meal in 1 tap.",
			InputSchema: map[string]interface{}{
				"type":     "object",
				"required": []string{"name", "items"},
				"properties": map[string]interface{}{
					"name": map[string]interface{}{"type": "string", "description": "Combo name"},
					"items": map[string]interface{}{
						"type": "array",
						"items": map[string]interface{}{
							"type":     "object",
							"required": []string{"name", "grams", "calories"},
							"properties": map[string]interface{}{
								"name":     map[string]interface{}{"type": "string"},
								"grams":    map[string]interface{}{"type": "number"},
								"calories": map[string]interface{}{"type": "number"},
								"protein":  map[string]interface{}{"type": "number"},
								"carbs":    map[string]interface{}{"type": "number"},
								"fat":      map[string]interface{}{"type": "number"},
							},
						},
					},
				},
			},
		},
		{
			Name:        "log_weight",
			Description: "Log a weight record (and optional body fat %, waist cm, note) into the user's Vital Fitness account.",
			InputSchema: map[string]interface{}{
				"type":     "object",
				"required": []string{"weight"},
				"properties": map[string]interface{}{
					"weight":      map[string]interface{}{"type": "number", "description": "Weight in kg"},
					"record_date": map[string]interface{}{"type": "string", "description": "Optional YYYY-MM-DD local date (defaults to today)"},
					"body_fat":    map[string]interface{}{"type": "number", "description": "Optional body fat percentage"},
					"waist":       map[string]interface{}{"type": "number", "description": "Optional waist circumference in cm"},
					"note":        map[string]interface{}{"type": "string", "description": "Optional note"},
				},
			},
		},
		{
			Name:        "log_diet",
			Description: "Log a meal (breakfast, lunch, dinner, or snack) with total calories/macros and optional itemized food entries.",
			InputSchema: map[string]interface{}{
				"type":     "object",
				"required": []string{"meal_type"},
				"properties": map[string]interface{}{
					"meal_type":      map[string]interface{}{"type": "string", "enum": []string{"breakfast", "lunch", "dinner", "snack"}},
					"record_date":    map[string]interface{}{"type": "string", "description": "Optional YYYY-MM-DD local date (defaults to today)"},
					"total_calories": map[string]interface{}{"type": "number", "description": "Total meal calories (kcal); auto-summed from items if omitted"},
					"protein":        map[string]interface{}{"type": "number", "description": "Protein in grams"},
					"carbs":          map[string]interface{}{"type": "number", "description": "Carbs in grams"},
					"fat":            map[string]interface{}{"type": "number", "description": "Fat in grams"},
					"items": map[string]interface{}{
						"type":        "array",
						"description": "Optional itemized foods: [{ name, grams, calories, protein, carbs, fat }]",
					},
					"notes": map[string]interface{}{"type": "string", "description": "Optional meal note"},
				},
			},
		},
		{
			Name:        "log_workout",
			Description: "Log a completed workout session with one or more exercises and set details. Always call list_exercises first to use real exercise_id values.",
			InputSchema: map[string]interface{}{
				"type":     "object",
				"required": []string{"items"},
				"properties": map[string]interface{}{
					"session_title":    map[string]interface{}{"type": "string", "description": "Optional session title, e.g. '推日训练'"},
					"workout_date":     map[string]interface{}{"type": "string", "description": "Optional YYYY-MM-DD local date (defaults to today)"},
					"duration_seconds": map[string]interface{}{"type": "integer", "description": "Optional session duration in seconds"},
					"notes":            map[string]interface{}{"type": "string", "description": "Optional session notes"},
					"items": map[string]interface{}{
						"type":        "array",
						"description": "Exercises performed: [{ exercise_id, set_details: [{ weight, reps, type }] }]",
					},
				},
			},
		},
		{
			Name:        "log_water",
			Description: "Log water intake in milliliters (e.g. 250, 500) for today or a specified date.",
			InputSchema: map[string]interface{}{
				"type":     "object",
				"required": []string{"amount_ml"},
				"properties": map[string]interface{}{
					"amount_ml":   map[string]interface{}{"type": "integer", "description": "Water intake in ml (1-5000)"},
					"record_date": map[string]interface{}{"type": "string", "description": "Optional YYYY-MM-DD local date (defaults to today)"},
				},
			},
		},
		{
			Name:        "search_foods",
			Description: "Search Vital Fitness's 134+ Chinese/fitness food library (plus user custom foods) to get accurate per-100g calories and macros before calling log_diet or create_meal_combo.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"keyword":  map[string]interface{}{"type": "string", "description": "Optional food keyword, e.g. 鸡胸肉, 米饭, 拿铁"},
					"category": map[string]interface{}{"type": "string", "description": "Optional category: 主食, 肉类, 蔬菜, 水果, 奶制品, 饮品, 零食, 轻食外卖"},
					"limit":    map[string]interface{}{"type": "integer", "description": "Max items to return (default 30, max 100)"},
				},
			},
		},
		{
			Name:        "get_weekly_report",
			Description: "Get this week's structured fitness review: sessions vs goal, total volume & week-over-week change %, top muscle group, average daily calories, diet/water adherence days, and weekly weight change.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "update_workout_template",
			Description: "Update an existing custom workout template owned by the user (name, description, and ordered exercises).",
			InputSchema: map[string]interface{}{
				"type":     "object",
				"required": []string{"template_id", "name", "exercises"},
				"properties": map[string]interface{}{
					"template_id": map[string]interface{}{"type": "integer", "description": "Existing template ID from list_workout_templates"},
					"name":        map[string]interface{}{"type": "string"},
					"description": map[string]interface{}{"type": "string"},
					"exercises":   map[string]interface{}{"type": "array", "description": "Updated exercises list with exercise_id, default_sets, rest_time"},
				},
			},
		},
		{
			Name:        "delete_workout_template",
			Description: "Delete a custom workout template owned by the user by template_id.",
			InputSchema: map[string]interface{}{
				"type":     "object",
				"required": []string{"template_id"},
				"properties": map[string]interface{}{
					"template_id": map[string]interface{}{"type": "integer", "description": "Template ID to delete"},
				},
			},
		},
		{
			Name:        "get_diet_records",
			Description: "Read recent itemized diet records (optionally filtered by YYYY-MM-DD date) to review exact meals, calories, and macros.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"date":  map[string]interface{}{"type": "string", "description": "Optional YYYY-MM-DD local date filter"},
					"limit": map[string]interface{}{"type": "integer", "description": "Max records to fetch (default 30, max 100)"},
				},
			},
		},
	}
}
