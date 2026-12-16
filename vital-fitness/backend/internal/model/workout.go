package model

import (
	"time"

	"gorm.io/gorm"
)

// Exercise 动作模型
type Exercise struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	Name             string `gorm:"size:100;not null;index" json:"name"`
	Category         string `gorm:"size:50;index" json:"category"` // 动作分类: 胸、背、腿、肩、手臂、核心、有氧等
	Description      string `gorm:"type:text" json:"description,omitempty"`
	Equipment        string `gorm:"size:40" json:"equipment,omitempty"`          // 器械类型: 杠铃/哑铃/龙门架/固定器械/史密斯/自重/有氧器械
	PrimaryMuscle    string `gorm:"size:80" json:"primary_muscle,omitempty"`     // 主目标肌群
	SecondaryMuscles string `gorm:"size:120" json:"secondary_muscles,omitempty"` // 协同肌群
	Difficulty       string `gorm:"size:20" json:"difficulty,omitempty"`         // 难度: 入门/进阶/高手
	Tempo            string `gorm:"size:24" json:"tempo,omitempty"`              // 推荐节奏，如 3-1-1-0
	BreathingCue     string `gorm:"size:120" json:"breathing_cue,omitempty"`     // 呼吸提示
	TutorialSteps    string `gorm:"type:text" json:"tutorial_steps,omitempty"`   // 标准步骤（换行分隔）
	CommonMistakes   string `gorm:"type:text" json:"common_mistakes,omitempty"`  // 常见错误与避坑
	VideoURL         string `gorm:"size:255" json:"video_url,omitempty"`
	ImageURL         string `gorm:"size:255" json:"image_url,omitempty"`
	UserID           uint   `gorm:"default:0;index" json:"user_id,omitempty"` // 0 表示系统预置公共动作
	IsCustom         bool   `gorm:"default:false" json:"is_custom"`
}

// SetItem 单组训练明细
type SetItem struct {
	Weight  float64 `json:"weight"`
	Reps    int     `json:"reps"`
	SetType string  `json:"set_type,omitempty"` // "", "normal", "warmup", "dropset", "failure"
	RPE     float64 `json:"rpe,omitempty"`      // 可选自觉用力程度 (6-10)
}

// Workout 训练记录模型
type Workout struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	UserID      uint      `gorm:"not null;index" json:"user_id"`
	ExerciseID  uint      `gorm:"not null;index" json:"exercise_id"`
	Exercise    Exercise  `gorm:"foreignKey:ExerciseID" json:"exercise"`
	WorkoutDate time.Time `gorm:"not null;index" json:"workout_date"`

	Weight          float64 `gorm:"type:decimal(10,2)" json:"weight"`       // 重量(kg)，自重动作可为0
	Sets            int     `gorm:"not null;default:1" json:"sets"`         // 组数
	Reps            int     `gorm:"not null;default:1" json:"reps"`         // 次数
	SetDetails      string  `gorm:"type:text" json:"set_details,omitempty"` // 每组明细JSON: [{"weight":60,"reps":10}]
	RestTime        int     `json:"rest_time,omitempty"`                    // 休息时间(秒)
	DurationSeconds int     `json:"duration_seconds,omitempty"`             // 本次训练总时长(秒)
	SessionID       string  `gorm:"size:64;index" json:"session_id,omitempty"`
	SessionTitle    string  `gorm:"size:100" json:"session_title,omitempty"`
	SupersetGroup   string  `gorm:"size:16" json:"superset_group,omitempty"` // 超级组标识（如 A/B/C）

	Feeling  int    `gorm:"default:3" json:"feeling"`            // 训练感受(1-5分)
	Notes    string `gorm:"type:text" json:"notes,omitempty"`    // 备注
	ImageURL string `gorm:"size:255" json:"image_url,omitempty"` // 训练照片
}

// TableName 设置表名
func (Exercise) TableName() string {
	return "exercises"
}

// TableName 设置表名
func (Workout) TableName() string {
	return "workouts"
}

// CreateWorkoutRequest 创建训练记录请求
type CreateWorkoutRequest struct {
	ExerciseID      uint      `json:"exercise_id" binding:"required"`
	WorkoutDate     time.Time `json:"workout_date" binding:"required"`
	Weight          float64   `json:"weight" binding:"gte=0"`
	Sets            int       `json:"sets" binding:"omitempty,min=1"`
	Reps            int       `json:"reps" binding:"omitempty,min=1"`
	SetDetails      []SetItem `json:"set_details,omitempty"`
	RestTime        int       `json:"rest_time,omitempty"`
	DurationSeconds int       `json:"duration_seconds,omitempty"`
	SessionID       string    `json:"session_id,omitempty"`
	SessionTitle    string    `json:"session_title,omitempty"`
	SupersetGroup   string    `json:"superset_group,omitempty"`
	Feeling         int       `json:"feeling,omitempty"`
	Notes           string    `json:"notes,omitempty"`
}

// WorkoutSessionItem 一次训练中的单个动作条目
type WorkoutSessionItem struct {
	ExerciseID    uint      `json:"exercise_id" binding:"required"`
	SetDetails    []SetItem `json:"set_details" binding:"required,min=1"`
	RestTime      int       `json:"rest_time,omitempty"`
	SupersetGroup string    `json:"superset_group,omitempty"`
	Notes         string    `json:"notes,omitempty"`
}

// CreateWorkoutSessionRequest 一次完整训练（多动作串联+时长）提交请求
type CreateWorkoutSessionRequest struct {
	SessionTitle    string               `json:"session_title,omitempty"`
	WorkoutDate     time.Time            `json:"workout_date" binding:"required"`
	DurationSeconds int                  `json:"duration_seconds"`
	TemplateID      uint                 `json:"template_id,omitempty"`
	Notes           string               `json:"notes,omitempty"`
	Items           []WorkoutSessionItem `json:"items" binding:"required,min=1"`
}

// NewPRInfo 本次训练打破的个人纪录
type NewPRInfo struct {
	ExerciseID   uint    `json:"exercise_id"`
	ExerciseName string  `json:"exercise_name"`
	Weight       float64 `json:"weight"`
	Reps         int     `json:"reps"`
	Estimated1RM float64 `json:"estimated_1rm"`
}

// WorkoutSessionSummary 训练结束后自动生成的战报汇总
type WorkoutSessionSummary struct {
	SessionID       string      `json:"session_id"`
	SessionTitle    string      `json:"session_title"`
	WorkoutDate     time.Time   `json:"workout_date"`
	DurationSeconds int         `json:"duration_seconds"`
	ExerciseCount   int         `json:"exercise_count"`
	TotalSets       int         `json:"total_sets"`
	TotalReps       int         `json:"total_reps"`
	TotalVolume     float64     `json:"total_volume"`
	NewPRs          []NewPRInfo `json:"new_prs"`
	Workouts        []Workout   `json:"workouts"`
}

// UpdateWorkoutRequest 更新训练记录请求
type UpdateWorkoutRequest struct {
	ExerciseID  uint      `json:"exercise_id,omitempty"`
	WorkoutDate time.Time `json:"workout_date,omitempty"`
	Weight      *float64  `json:"weight,omitempty"`
	Sets        int       `json:"sets,omitempty"`
	Reps        int       `json:"reps,omitempty"`
	SetDetails  []SetItem `json:"set_details,omitempty"`
	RestTime    int       `json:"rest_time,omitempty"`
	Feeling     int       `json:"feeling,omitempty"`
	Notes       *string   `json:"notes,omitempty"`
}

// ExerciseRecentSession 单动作近几次训练摘要（供训练中动作历史抽屉展示）
type ExerciseRecentSession struct {
	Date         string    `json:"date"`
	MaxWeight    float64   `json:"max_weight"`
	Estimated1RM float64   `json:"estimated_1rm"`
	Volume       float64   `json:"volume"`
	Sets         []SetItem `json:"sets"`
	Notes        string    `json:"notes,omitempty"`
}

// ExerciseHistoryResponse 某动作的历史最近记录与个人最佳(PR)
type ExerciseHistoryResponse struct {
	ExerciseID     uint                    `json:"exercise_id"`
	LastWorkout    *Workout                `json:"last_workout,omitempty"`
	LastSets       []SetItem               `json:"last_sets,omitempty"`
	LastNote       string                  `json:"last_note,omitempty"`
	RecentSessions []ExerciseRecentSession `json:"recent_sessions,omitempty"`
	MaxWeight      float64                 `json:"max_weight"`
	MaxReps        int                     `json:"max_reps"`
	Estimated1RM   float64                 `json:"estimated_1rm"`
	TotalSessions  int64                   `json:"total_sessions"`
}

// WorkoutResponse 训练记录响应
type WorkoutResponse struct {
	ID          uint      `json:"id"`
	UserID      uint      `json:"user_id"`
	Exercise    Exercise  `json:"exercise"`
	WorkoutDate time.Time `json:"workout_date"`
	Weight      float64   `json:"weight"`
	Sets        int       `json:"sets"`
	Reps        int       `json:"reps"`
	RestTime    int       `json:"rest_time,omitempty"`
	Feeling     int       `json:"feeling"`
	Notes       string    `json:"notes,omitempty"`
	ImageURL    string    `json:"image_url,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
