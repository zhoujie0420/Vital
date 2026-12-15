package model

// StreakDayItem 30 天连续打卡日历单日项
type StreakDayItem struct {
	Date     string `json:"date"`     // YYYY-MM-DD
	Workouts int    `json:"workouts"` // 当日训练记录数
	Active   bool   `json:"active"`   // 当日是否有训练
}

// StreakSummary 连续打卡汇总
type StreakSummary struct {
	CurrentStreak int             `json:"current_streak"` // 当前连续训练天数
	LongestStreak int             `json:"longest_streak"` // 历史最长连续训练天数
	ActiveDays30  int             `json:"active_days_30"` // 近 30 天活跃训练天数
	Recent30Days  []StreakDayItem `json:"recent_30_days"` // 近 30 天逐日状态（按日期升序）
}

// MuscleVolumeStat 肌群容量与有效组分布项
type MuscleVolumeStat struct {
	Category   string  `json:"category"`   // 肌群分类（胸/背/腿/肩/手臂/核心/其他）
	Volume     float64 `json:"volume"`     // 有效总容量(kg)
	Sets       int     `json:"sets"`       // 有效组数（排除热身组）
	Sessions   int     `json:"sessions"`   // 记录条数
	Percentage float64 `json:"percentage"` // 占比(%)
}

// TrainedExerciseOption 用户练过的动作选项（用于统计页切换动作进步曲线）
type TrainedExerciseOption struct {
	ExerciseID   uint    `json:"exercise_id"`
	Name         string  `json:"name"`
	Category     string  `json:"category"`
	Sessions     int     `json:"sessions"`
	MaxWeight    float64 `json:"max_weight"`
	Estimated1RM float64 `json:"estimated_1rm"`
}

// ExerciseProgressPoint 单动作单日进步节点
type ExerciseProgressPoint struct {
	Date         string  `json:"date"` // YYYY-MM-DD
	MaxWeight    float64 `json:"max_weight"`
	Estimated1RM float64 `json:"estimated_1rm"`
	Volume       float64 `json:"volume"`
	Sets         int     `json:"sets"`
	BestReps     int     `json:"best_reps"`
}

// ExerciseProgressResponse 单动作重量与预估 1RM 进步曲线响应
type ExerciseProgressResponse struct {
	ExerciseID    uint                    `json:"exercise_id"`
	ExerciseName  string                  `json:"exercise_name"`
	Category      string                  `json:"category"`
	Period        string                  `json:"period"`
	Current1RM    float64                 `json:"current_1rm"`
	Best1RM       float64                 `json:"best_1rm"`
	BestWeight    float64                 `json:"best_weight"`
	Delta1RM      float64                 `json:"delta_1rm"`
	DeltaWeight   float64                 `json:"delta_weight"`
	TotalSessions int                     `json:"total_sessions"`
	Points        []ExerciseProgressPoint `json:"points"`
}

// BodyMeasurementPoint 身体围度与体脂率单日趋势点
type BodyMeasurementPoint struct {
	Day     string  `json:"day"`
	BodyFat float64 `json:"body_fat,omitempty"`
	Waist   float64 `json:"waist,omitempty"`
	Chest   float64 `json:"chest,omitempty"`
	Arm     float64 `json:"arm,omitempty"`
	Hip     float64 `json:"hip,omitempty"`
	Thigh   float64 `json:"thigh,omitempty"`
}

// WeeklyReportResponse 每周健身复盘报告（本周 vs 上周）
type WeeklyReportResponse struct {
	WeekStart            string  `json:"week_start"`              // 本周一起始日期 YYYY-MM-DD
	WeekEnd              string  `json:"week_end"`                // 本周日结束日期 YYYY-MM-DD
	Sessions             int     `json:"sessions"`                // 本周训练场次
	PrevSessions         int     `json:"prev_sessions"`           // 上周训练场次
	WeeklyGoal           int     `json:"weekly_goal"`             // 每周目标场次
	TotalVolume          float64 `json:"total_volume"`            // 本周有效容量(kg)
	PrevVolume           float64 `json:"prev_volume"`             // 上周有效容量(kg)
	VolumeChangePct      float64 `json:"volume_change_pct"`       // 容量较上周变化(%)
	TotalSets            int     `json:"total_sets"`              // 本周有效组数
	TotalDurationSeconds int     `json:"total_duration_seconds"`  // 本周累计训练时长(秒)
	TopMuscle            string  `json:"top_muscle"`              // 本周主练肌群
	AvgCalories          float64 `json:"avg_calories"`            // 本周记录日均热量(kcal)
	DietDays             int     `json:"diet_days"`               // 本周饮食打卡天数
	WaterDays            int     `json:"water_days"`              // 本周饮水达标/打卡天数
	LatestWeight         float64 `json:"latest_weight,omitempty"` // 本周最新体重(kg)
	WeightChange         float64 `json:"weight_change"`           // 体重较上周变化(kg)
}

// WeeklyCoachResponse AI / 智能每周健身复盘教练点评
type WeeklyCoachResponse struct {
	WeekStart    string   `json:"week_start"`
	WeekEnd      string   `json:"week_end"`
	Source       string   `json:"source"` // "ai" | "smart"
	Summary      string   `json:"summary"`
	Highlights   []string `json:"highlights"`
	NextWeekTips []string `json:"next_week_tips"`
}
