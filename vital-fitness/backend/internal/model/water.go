package model

import (
	"time"

	"gorm.io/gorm"
)

// WaterRecord 每日饮水打卡记录
type WaterRecord struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID     uint   `gorm:"not null;index:idx_water_user_date" json:"user_id"`
	RecordDate string `gorm:"size:10;not null;index:idx_water_user_date" json:"record_date"` // YYYY-MM-DD
	AmountML   int    `gorm:"not null" json:"amount_ml"`
}

func (WaterRecord) TableName() string { return "water_records" }

type AddWaterRequest struct {
	AmountML   int    `json:"amount_ml" binding:"required,gt=0,lte=5000"`
	RecordDate string `json:"record_date,omitempty"` // YYYY-MM-DD，默认当天
}

type DailyWaterResponse struct {
	RecordDate string        `json:"record_date"`
	TotalML    int           `json:"total_ml"`
	GoalML     int           `json:"goal_ml"`
	Records    []WaterRecord `json:"records"`
}
