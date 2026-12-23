package handler

import (
	"net/http"
	"strconv"
	"time"

	"vital-fitness/backend/internal/config"
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/service"
	"vital-fitness/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

type StatsHandler struct {
	coachService *service.WeeklyCoachService
}

func NewStatsHandler(dsCfg config.DashScope) *StatsHandler {
	return &StatsHandler{
		coachService: service.NewWeeklyCoachService(dsCfg),
	}
}

// GetDashboard 首页仪表盘数据（含 30 天连续打卡 Streak）
func (h *StatsHandler) GetDashboard(c *gin.Context) {
	userID := c.GetUint("user_id")
	db := utils.GetDB()
	now := time.Now()
	today := now.Format("2006-01-02")

	// 按训练场次（Session）统计总次数、今日次数与近 30 天点阵（避免单场多动作导致次数虚高）
	var allWorkouts []model.Workout
	db.Select("id, workout_date, session_id").
		Where("user_id = ?", userID).
		Find(&allWorkouts)

	workoutCount, todayWorkouts, dateCounts := service.ComputeSessionStats(allWorkouts, now)
	exerciseCount := len(allWorkouts)

	// 本周（周一至周日）训练场次与个性化目标
	monday, _ := service.WeekBounds(now)
	nextMonday := monday.AddDate(0, 0, 7)
	var weekWorkouts []model.Workout
	for _, w := range allWorkouts {
		d := time.Date(w.WorkoutDate.Year(), w.WorkoutDate.Month(), w.WorkoutDate.Day(), 0, 0, 0, 0, now.Location())
		if !d.Before(monday) && d.Before(nextMonday) {
			weekWorkouts = append(weekWorkouts, w)
		}
	}
	weeklyWorkouts, _, _ := service.ComputeSessionStats(weekWorkouts, now)

	var user model.User
	_ = db.Select("weight, target_weight, weekly_workout_goal, daily_water_goal, workout_schedule").Where("id = ?", userID).First(&user).Error
	weeklyGoal := service.EffectiveWeeklyGoal(user.WeeklyWorkoutGoal)
	waterGoal := service.EffectiveWaterGoal(user.DailyWaterGoal, user.Weight)

	var latestWeight float64
	db.Table("weight_records").Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("record_date DESC").Limit(1).Pluck("weight", &latestWeight)

	var todayCalories float64
	db.Table("diet_records").Where("user_id = ? AND DATE(record_date) = ? AND deleted_at IS NULL", userID, today).
		Pluck("COALESCE(SUM(total_calories), 0)", &todayCalories)

	var todayDietCount int64
	db.Table("diet_records").Where("user_id = ? AND DATE(record_date) = ? AND deleted_at IS NULL", userID, today).Count(&todayDietCount)

	streak := service.ComputeWorkoutStreak(dateCounts, now)
	weeklyStreak := service.ComputeWeeklyStreak(dateCounts, weeklyGoal, now)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"workout_count":       workoutCount,
			"exercise_count":      exerciseCount,
			"today_workouts":      todayWorkouts,
			"weekly_workouts":     weeklyWorkouts,
			"weekly_workout_goal": weeklyGoal,
			"weekly_streak":       weeklyStreak,
			"daily_water_goal":    waterGoal,
			"workout_schedule":    user.WorkoutSchedule,
			"target_weight":       user.TargetWeight,
			"latest_weight":       latestWeight,
			"today_calories":      todayCalories,
			"today_diet_count":    todayDietCount,
			"current_streak":      streak.CurrentStreak,
			"longest_streak":      streak.LongestStreak,
			"active_days_30":      streak.ActiveDays30,
			"recent_30_days":      streak.Recent30Days,
		},
	})
}

// GetStats 统计页数据（训练次数、体重趋势、饮食热量、肌群有效容量分布与已练动作列表）
func (h *StatsHandler) GetStats(c *gin.Context) {
	userID := c.GetUint("user_id")
	db := utils.GetDB()
	period := c.DefaultQuery("period", "week")

	var interval string
	var days int
	switch period {
	case "month":
		interval = "30 DAY"
		days = 30
	case "year":
		interval = "365 DAY"
		days = 365
	default:
		interval = "7 DAY"
		days = 7
	}

	// 训练场次（按 session_id 去重，无 session_id 的旧记录按日聚合）
	type DayStat struct {
		Day   string `json:"day"`
		Count int    `json:"count"`
	}
	var workoutStats []DayStat
	db.Raw(`SELECT DATE_FORMAT(workout_date, '%Y-%m-%d') as day,
		COUNT(DISTINCT COALESCE(NULLIF(session_id, ''), DATE_FORMAT(workout_date, '%Y-%m-%d'))) as count
		FROM workouts WHERE user_id = ? AND deleted_at IS NULL
		AND workout_date >= DATE_SUB(CURDATE(), INTERVAL `+interval+`)
		GROUP BY DATE_FORMAT(workout_date, '%Y-%m-%d') ORDER BY day`, userID).Scan(&workoutStats)

	// 体重趋势
	type WeightPoint struct {
		Day    string  `json:"day"`
		Weight float64 `json:"weight"`
	}
	var weightTrend []WeightPoint
	db.Raw(`SELECT DATE_FORMAT(record_date, '%Y-%m-%d') as day, weight
		FROM weight_records WHERE user_id = ? AND deleted_at IS NULL
		AND record_date >= DATE_SUB(CURDATE(), INTERVAL `+interval+`)
		ORDER BY record_date ASC`, userID).Scan(&weightTrend)

	// 饮食热量
	type CalStat struct {
		Day      string  `json:"day"`
		Calories float64 `json:"calories"`
	}
	var dietStats []CalStat
	db.Raw(`SELECT DATE_FORMAT(record_date, '%Y-%m-%d') as day, SUM(total_calories) as calories
		FROM diet_records WHERE user_id = ? AND deleted_at IS NULL
		AND record_date >= DATE_SUB(CURDATE(), INTERVAL `+interval+`)
		GROUP BY DATE_FORMAT(record_date, '%Y-%m-%d') ORDER BY day`, userID).Scan(&dietStats)

	// 用户目标体重（供体重趋势图绘制目标参考线）
	var targetWeight float64
	db.Table("users").Where("id = ? AND deleted_at IS NULL", userID).Pluck("target_weight", &targetWeight)

	// 周期内身体围度与体脂率趋势
	now := time.Now()
	since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -days)
	var periodWeights []model.WeightRecord
	db.Where("user_id = ? AND record_date >= ?", userID, since).
		Order("record_date ASC, id ASC").
		Find(&periodWeights)
	bodyMeasurementsTrend := service.ComputeBodyMeasurementTrend(periodWeights)

	// 周期内训练记录（用于肌群容量与有效组分布）
	var periodWorkouts []model.Workout
	db.Preload("Exercise").
		Where("user_id = ? AND workout_date >= ?", userID, since).
		Order("workout_date ASC").
		Find(&periodWorkouts)
	muscleDist, totalVolume, totalSets := service.ComputeMuscleVolumeDistribution(periodWorkouts)

	// 历史全部训练记录的动作汇总（供单动作 1RM 折线图切换器使用）
	var allWorkouts []model.Workout
	db.Preload("Exercise").
		Where("user_id = ?", userID).
		Order("workout_date DESC").
		Find(&allWorkouts)
	trainedExercises := service.ComputeTrainedExercises(allWorkouts)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"workout_stats":           workoutStats,
			"weight_trend":            weightTrend,
			"target_weight":           targetWeight,
			"body_measurements_trend": bodyMeasurementsTrend,
			"diet_stats":              dietStats,
			"muscle_distribution":     muscleDist,
			"total_volume":            totalVolume,
			"total_sets":              totalSets,
			"trained_exercises":       trainedExercises,
		},
	})
}

// GetExerciseProgress 单动作重量与预估 1RM 长期进步曲线
func (h *StatsHandler) GetExerciseProgress(c *gin.Context) {
	userID := c.GetUint("user_id")
	exIDStr := c.Query("exercise_id")
	if exIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "缺少 exercise_id 参数"})
		return
	}
	exID, err := strconv.ParseUint(exIDStr, 10, 32)
	if err != nil || exID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的 exercise_id 参数"})
		return
	}

	period := c.DefaultQuery("period", "quarter")
	db := utils.GetDB()

	var ex model.Exercise
	_ = db.Where("id = ?", uint(exID)).First(&ex).Error

	query := db.Preload("Exercise").
		Where("user_id = ? AND exercise_id = ?", userID, uint(exID))

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch period {
	case "month":
		query = query.Where("workout_date >= ?", todayStart.AddDate(0, 0, -30))
	case "quarter":
		query = query.Where("workout_date >= ?", todayStart.AddDate(0, 0, -90))
	case "year":
		query = query.Where("workout_date >= ?", todayStart.AddDate(0, 0, -365))
	case "all":
		// 全量历史
	default:
		period = "quarter"
		query = query.Where("workout_date >= ?", todayStart.AddDate(0, 0, -90))
	}

	var workouts []model.Workout
	if err := query.Order("workout_date ASC, id ASC").Find(&workouts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询动作进步数据失败"})
		return
	}

	progress := service.ComputeExerciseProgression(uint(exID), ex.Name, ex.Category, period, workouts)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": progress,
	})
}

func (h *StatsHandler) buildWeeklyReportForUser(userID uint) *model.WeeklyReportResponse {
	db := utils.GetDB()
	now := time.Now()
	monday, _ := service.WeekBounds(now)
	prevMonday := monday.AddDate(0, 0, -7)

	var user model.User
	_ = db.Select("weekly_workout_goal").Where("id = ?", userID).First(&user).Error

	var workouts []model.Workout
	db.Preload("Exercise").
		Where("user_id = ? AND workout_date >= ?", userID, prevMonday).
		Order("workout_date ASC").
		Find(&workouts)

	var diets []model.DietRecord
	db.Where("user_id = ? AND record_date >= ?", userID, monday).
		Find(&diets)

	var weights []model.WeightRecord
	db.Where("user_id = ? AND record_date >= ?", userID, prevMonday).
		Order("record_date ASC").
		Find(&weights)

	var water []model.WaterRecord
	db.Where("user_id = ? AND record_date >= ?", userID, monday.Format("2006-01-02")).
		Find(&water)

	r := service.ComputeWeeklyReport(now, user.WeeklyWorkoutGoal, workouts, diets, weights, water)
	return &r
}

// GetWeeklyReport 每周健身复盘报告（本周 vs 上周）
func (h *StatsHandler) GetWeeklyReport(c *gin.Context) {
	userID := c.GetUint("user_id")
	report := h.buildWeeklyReportForUser(userID)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": report,
	})
}

// GetWeeklyCoach 生成 AI / 智能每周健身复盘教练点评
func (h *StatsHandler) GetWeeklyCoach(c *gin.Context) {
	userID := c.GetUint("user_id")
	report := h.buildWeeklyReportForUser(userID)
	coach := h.coachService.GenerateWeeklyCoach(c.Request.Context(), report)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": coach,
	})
}
