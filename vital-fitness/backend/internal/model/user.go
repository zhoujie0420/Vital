package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID                uint           `gorm:"primarykey" json:"id"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	OpenID            *string        `gorm:"size:100;uniqueIndex;column:open_id" json:"-"`
	Username          string         `gorm:"size:50;uniqueIndex" json:"username"`
	Email             string         `gorm:"size:100;index" json:"email"`
	Phone             string         `gorm:"size:20;index" json:"phone,omitempty"`
	Password          string         `gorm:"size:255" json:"-"`
	Avatar            string         `gorm:"size:255" json:"avatar,omitempty"`
	Nickname          string         `gorm:"size:50" json:"nickname,omitempty"`
	Gender            int            `gorm:"default:0" json:"gender,omitempty"`
	Birthday          *time.Time     `json:"birthday,omitempty"`
	Height            float64        `json:"height,omitempty"`
	Weight            float64        `json:"weight,omitempty"`
	TargetWeight      float64        `json:"target_weight,omitempty"`
	WeeklyWorkoutGoal int            `gorm:"default:4" json:"weekly_workout_goal,omitempty"` // 每周目标训练场次
	DailyWaterGoal    int            `gorm:"default:2000" json:"daily_water_goal,omitempty"` // 每日目标饮水量(ml)
	WorkoutSchedule   string         `gorm:"type:text" json:"workout_schedule,omitempty"`    // 每周训练排程 JSON（"1".."7"）
}

func (User) TableName() string { return "users" }

type UserProfile struct {
	ID                uint      `json:"id"`
	Username          string    `json:"username"`
	Email             string    `json:"email,omitempty"`
	Phone             string    `json:"phone,omitempty"`
	Avatar            string    `json:"avatar,omitempty"`
	Nickname          string    `json:"nickname,omitempty"`
	Gender            int       `json:"gender,omitempty"`
	Height            float64   `json:"height,omitempty"`
	Weight            float64   `json:"weight,omitempty"`
	TargetWeight      float64   `json:"target_weight,omitempty"`
	WeeklyWorkoutGoal int       `json:"weekly_workout_goal"`
	DailyWaterGoal    int       `json:"daily_water_goal"`
	WorkoutSchedule   string    `json:"workout_schedule,omitempty"`
	HasPassword       bool      `json:"has_password"`
	HasWeChat         bool      `json:"has_wechat"`
	CreatedAt         time.Time `json:"created_at"`
}

type WxLoginRequest struct {
	Code string `json:"code" binding:"required"`
}

// WxBindLoginRequest 小程序内登录已有 Web 账号并绑定当前微信
type WxBindLoginRequest struct {
	Code     string `json:"code" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname,omitempty"`
	Email    string `json:"email,omitempty"`
}

type PasswordLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type BindAccountRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token     string      `json:"token"`
	User      UserProfile `json:"user"`
	ExpiresAt time.Time   `json:"expires_at"`
}
