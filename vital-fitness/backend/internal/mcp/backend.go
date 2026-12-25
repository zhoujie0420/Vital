package mcp

import (
	"encoding/json"
	"strings"
	"time"
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/service"
	"vital-fitness/backend/internal/utils"
)

// ServiceBackend 将 MCP Server 工具调用桥接到 Vital Fitness 真实业务服务与数据库
type ServiceBackend struct {
	userService     *service.UserService
	workoutService  *service.WorkoutService
	templateService *service.WorkoutTemplateService
	dietService     *service.DietService
	dietPlanService *service.DietPlanService
	comboService    *service.MealComboService
	waterService    *service.WaterService
	weightService   *service.WeightService
}

func NewServiceBackend() *ServiceBackend {
	return &ServiceBackend{
		userService:     service.NewUserService(),
		workoutService:  service.NewWorkoutService(),
		templateService: service.NewWorkoutTemplateService(),
		dietService:     service.NewDietService(),
		dietPlanService: service.NewDietPlanService(),
		comboService:    service.NewMealComboService(),
		waterService:    service.NewWaterService(),
		weightService:   service.NewWeightService(),
	}
}

func (b *ServiceBackend) GetProfile(userID uint) (*model.UserProfile, error) {
	return b.userService.GetProfile(userID)
}

func (b *ServiceBackend) GetFitnessSummary(userID uint) (map[string]interface{}, error) {
	db := utils.GetDB()
	now := time.Now()
	today := now.Format("2006-01-02")

	var allWorkouts []model.Workout
	db.Select("id, workout_date, session_id").
		Where("user_id = ?", userID).
		Find(&allWorkouts)

	totalSessions, todaySessions, dateCounts := service.ComputeSessionStats(allWorkouts, now)
	streak := service.ComputeWorkoutStreak(dateCounts, now)

	monday, _ := service.WeekBounds(now)
	nextMonday := monday.AddDate(0, 0, 7)
	var weekWorkouts []model.Workout
	for _, w := range allWorkouts {
		d := time.Date(w.WorkoutDate.Year(), w.WorkoutDate.Month(), w.WorkoutDate.Day(), 0, 0, 0, 0, now.Location())
		if !d.Before(monday) && d.Before(nextMonday) {
			weekWorkouts = append(weekWorkouts, w)
		}
	}
	weeklySessions, _, _ := service.ComputeSessionStats(weekWorkouts, now)

	recentWorkouts, _, _ := b.workoutService.GetWorkouts(userID, "", 1, 25)
	recentWeights, _, _ := b.weightService.GetList(userID, 1, 10)
	plans, _ := b.dietPlanService.List(userID)

	var activePlan *model.DietPlanDTO
	for i := range plans {
		if plans[i].IsActive {
			activePlan = &plans[i]
			break
		}
	}

	var todayCalories float64
	db.Table("diet_records").
		Where("user_id = ? AND DATE(record_date) = ? AND deleted_at IS NULL", userID, today).
		Pluck("COALESCE(SUM(total_calories), 0)", &todayCalories)

	type compactWorkout struct {
		Date     string  `json:"date"`
		Exercise string  `json:"exercise"`
		Category string  `json:"category"`
		Weight   float64 `json:"weight"`
		Sets     int     `json:"sets"`
		Reps     int     `json:"reps"`
	}
	compactLogs := make([]compactWorkout, 0, len(recentWorkouts))
	for _, w := range recentWorkouts {
		compactLogs = append(compactLogs, compactWorkout{
			Date:     w.WorkoutDate.Format("2006-01-02"),
			Exercise: w.Exercise.Name,
			Category: w.Exercise.Category,
			Weight:   w.Weight,
			Sets:     w.Sets,
			Reps:     w.Reps,
		})
	}

	profile, _ := b.userService.GetProfile(userID)

	return map[string]interface{}{
		"date":              today,
		"profile":           profile,
		"total_sessions":    totalSessions,
		"today_sessions":    todaySessions,
		"weekly_sessions":   weeklySessions,
		"current_streak":    streak.CurrentStreak,
		"active_days_30":    streak.ActiveDays30,
		"today_calories":    todayCalories,
		"active_diet_plan":  activePlan,
		"recent_weights":    recentWeights,
		"recent_workouts":   compactLogs,
	}, nil
}

func (b *ServiceBackend) ListExercises(userID uint, category, keyword string) ([]model.Exercise, error) {
	list, err := b.workoutService.GetExercises(userID, category)
	if err != nil {
		return nil, err
	}
	if keyword == "" {
		return list, nil
	}
	kw := strings.ToLower(keyword)
	filtered := make([]model.Exercise, 0, len(list))
	for _, ex := range list {
		if strings.Contains(strings.ToLower(ex.Name), kw) || strings.Contains(strings.ToLower(ex.Category), kw) {
			filtered = append(filtered, ex)
		}
	}
	return filtered, nil
}

func (b *ServiceBackend) ListWorkoutTemplates(userID uint) ([]model.WorkoutTemplateDTO, error) {
	return b.templateService.List(userID)
}

func (b *ServiceBackend) CreateWorkoutTemplate(userID uint, req *model.SaveWorkoutTemplateRequest) (*model.WorkoutTemplateDTO, error) {
	return b.templateService.Create(userID, req)
}

func (b *ServiceBackend) UpdateWorkoutTemplate(id, userID uint, req *model.SaveWorkoutTemplateRequest) (*model.WorkoutTemplateDTO, error) {
	return b.templateService.Update(id, userID, req)
}

func (b *ServiceBackend) DeleteWorkoutTemplate(id, userID uint) error {
	return b.templateService.Delete(id, userID)
}

func (b *ServiceBackend) GetDietRecords(userID uint, date string, limit int) ([]model.DietRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	list, _, err := b.dietService.GetRecords(userID, 1, limit)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(date) == "" {
		return list, nil
	}
	target := strings.TrimSpace(date)
	filtered := make([]model.DietRecord, 0, len(list))
	for _, r := range list {
		if r.RecordDate.Format("2006-01-02") == target {
			filtered = append(filtered, r)
		}
	}
	return filtered, nil
}

func (b *ServiceBackend) SetWeeklySchedule(userID uint, schedule map[string]WeeklyScheduleDay, weeklyGoal *int) (*model.UserProfile, error) {
	raw, err := json.Marshal(schedule)
	if err != nil {
		return nil, err
	}
	updates := map[string]interface{}{
		"workout_schedule": string(raw),
	}
	if weeklyGoal != nil {
		updates["weekly_workout_goal"] = service.EffectiveWeeklyGoal(*weeklyGoal)
	}
	if err := utils.GetDB().Model(&model.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
		return nil, err
	}
	return b.userService.GetProfile(userID)
}

func (b *ServiceBackend) ListDietPlans(userID uint) ([]model.DietPlanDTO, error) {
	return b.dietPlanService.List(userID)
}

func (b *ServiceBackend) CreateDietPlan(userID uint, req *model.UpsertDietPlanRequest, activate bool) (*model.DietPlanDTO, error) {
	created, err := b.dietPlanService.Upsert(userID, req)
	if err != nil {
		return nil, err
	}
	if activate && !created.IsActive {
		if activated, err2 := b.dietPlanService.SetActive(userID, created.ID, true); err2 == nil {
			return activated, nil
		}
	}
	return created, nil
}

func (b *ServiceBackend) CreateMealCombo(userID uint, req *model.CreateMealComboRequest) (*model.MealComboDTO, error) {
	return b.comboService.Create(userID, req)
}

func (b *ServiceBackend) LogWeight(userID uint, req *model.CreateWeightRequest) (*model.WeightRecord, error) {
	if req.Height <= 0 {
		if profile, err := b.userService.GetProfile(userID); err == nil && profile.Height > 0 {
			req.Height = profile.Height
		}
	}
	return b.weightService.Create(userID, req)
}

func (b *ServiceBackend) LogDiet(userID uint, req *model.CreateDietRequest) (*model.DietRecord, error) {
	return b.dietService.CreateRecord(userID, req)
}

func (b *ServiceBackend) LogWorkout(userID uint, req *model.CreateWorkoutSessionRequest) (*model.WorkoutSessionSummary, error) {
	return b.workoutService.CreateWorkoutSession(userID, req)
}

func (b *ServiceBackend) LogWater(userID uint, req *model.AddWaterRequest) (*model.DailyWaterResponse, error) {
	return b.waterService.Add(userID, req)
}

func (b *ServiceBackend) SearchFoods(userID uint, keyword, category string) ([]model.Food, error) {
	return b.dietService.GetFoods(keyword, category, userID)
}

func (b *ServiceBackend) GetWeeklyReport(userID uint) (*model.WeeklyReportResponse, error) {
	db := utils.GetDB()
	now := time.Now()
	monday, _ := service.WeekBounds(now)
	prevMonday := monday.AddDate(0, 0, -7)

	var workouts []model.Workout
	db.Preload("Exercise").Where("user_id = ? AND workout_date >= ?", userID, prevMonday).Find(&workouts)

	var diets []model.DietRecord
	db.Where("user_id = ? AND record_date >= ?", userID, prevMonday).Find(&diets)

	var weights []model.WeightRecord
	db.Where("user_id = ? AND record_date >= ?", userID, prevMonday).Order("record_date ASC").Find(&weights)

	var water []model.WaterRecord
	db.Where("user_id = ? AND record_date >= ?", userID, prevMonday.Format("2006-01-02")).Find(&water)

	var user model.User
	_ = db.Select("weekly_workout_goal").Where("id = ?", userID).First(&user).Error
	goal := service.EffectiveWeeklyGoal(user.WeeklyWorkoutGoal)

	rep := service.ComputeWeeklyReport(now, goal, workouts, diets, weights, water)
	return &rep, nil
}
