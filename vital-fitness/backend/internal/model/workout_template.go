package model

import (
	"time"

	"gorm.io/gorm"
)

// TemplateExerciseItem 训练模板中的单个动作配置
type TemplateExerciseItem struct {
	ExerciseID   uint   `json:"exercise_id" binding:"required"`
	ExerciseName string `json:"exercise_name,omitempty"`
	Category     string `json:"category,omitempty"`
	DefaultSets  int    `json:"default_sets,omitempty"`
	RestTime     int    `json:"rest_time,omitempty"`
}

// WorkoutTemplate 用户自定义训练模板
type WorkoutTemplate struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	UserID        uint   `gorm:"not null;index" json:"user_id"`
	Name          string `gorm:"size:100;not null" json:"name"`
	Description   string `gorm:"size:255" json:"description,omitempty"`
	ExercisesJSON string `gorm:"type:text;not null" json:"-"`
	UseCount      int    `gorm:"default:0" json:"use_count"`
}

func (WorkoutTemplate) TableName() string {
	return "workout_templates"
}

// WorkoutTemplateDTO 前端展示用的模板结构
type WorkoutTemplateDTO struct {
	ID          uint                   `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Exercises   []TemplateExerciseItem `json:"exercises"`
	UseCount    int                    `json:"use_count"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// SaveWorkoutTemplateRequest 创建/更新训练模板请求
type SaveWorkoutTemplateRequest struct {
	Name        string                 `json:"name" binding:"required,min=1,max=100"`
	Description string                 `json:"description,omitempty"`
	Exercises   []TemplateExerciseItem `json:"exercises" binding:"required,min=1"`
}
