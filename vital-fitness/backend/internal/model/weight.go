package model

import (
	"time"

	"gorm.io/gorm"
)

// WeightRecord 体重与身体围度记录模型
type WeightRecord struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	UserID     uint      `gorm:"not null;index" json:"user_id"`
	RecordDate time.Time `gorm:"not null;index" json:"record_date"`
	Weight     float64   `gorm:"type:decimal(5,2);not null" json:"weight"`     // 体重(kg)
	Height     float64   `gorm:"type:decimal(5,2)" json:"height,omitempty"`    // 身高(cm)
	BMI        float64   `gorm:"type:decimal(5,2);index" json:"bmi,omitempty"` // BMI值

	// 可选身体围度与体脂率指标（v2.4）
	BodyFat float64 `gorm:"type:decimal(5,2)" json:"body_fat,omitempty"` // 体脂率(%)
	Waist   float64 `gorm:"type:decimal(5,2)" json:"waist,omitempty"`    // 腰围(cm)
	Chest   float64 `gorm:"type:decimal(5,2)" json:"chest,omitempty"`    // 胸围(cm)
	Arm     float64 `gorm:"type:decimal(5,2)" json:"arm,omitempty"`      // 臂围(cm)
	Hip     float64 `gorm:"type:decimal(5,2)" json:"hip,omitempty"`      // 臀围(cm)
	Thigh   float64 `gorm:"type:decimal(5,2)" json:"thigh,omitempty"`    // 大腿围(cm)
	Note    string  `gorm:"size:255" json:"note,omitempty"`              // 备注（如晨起空腹）
}

// TableName 设置表名
func (WeightRecord) TableName() string {
	return "weight_records"
}

// CreateWeightRequest 创建体重与身体围度记录请求
type CreateWeightRequest struct {
	RecordDate time.Time `json:"record_date" binding:"required"`
	Weight     float64   `json:"weight" binding:"required,gt=0"`
	Height     float64   `json:"height,omitempty" binding:"omitempty,gt=0"`
	BodyFat    float64   `json:"body_fat,omitempty" binding:"omitempty,gte=0"`
	Waist      float64   `json:"waist,omitempty" binding:"omitempty,gte=0"`
	Chest      float64   `json:"chest,omitempty" binding:"omitempty,gte=0"`
	Arm        float64   `json:"arm,omitempty" binding:"omitempty,gte=0"`
	Hip        float64   `json:"hip,omitempty" binding:"omitempty,gte=0"`
	Thigh      float64   `json:"thigh,omitempty" binding:"omitempty,gte=0"`
	Note       string    `json:"note,omitempty"`
}

// UpdateWeightRequest 更新体重与身体围度记录请求
type UpdateWeightRequest struct {
	RecordDate *time.Time `json:"record_date,omitempty"`
	Weight     float64    `json:"weight" binding:"required,gt=0"`
	Height     float64    `json:"height,omitempty" binding:"omitempty,gte=0"`
	BodyFat    float64    `json:"body_fat,omitempty" binding:"omitempty,gte=0"`
	Waist      float64    `json:"waist,omitempty" binding:"omitempty,gte=0"`
	Chest      float64    `json:"chest,omitempty" binding:"omitempty,gte=0"`
	Arm        float64    `json:"arm,omitempty" binding:"omitempty,gte=0"`
	Hip        float64    `json:"hip,omitempty" binding:"omitempty,gte=0"`
	Thigh      float64    `json:"thigh,omitempty" binding:"omitempty,gte=0"`
	Note       string     `json:"note,omitempty"`
}

// WeightResponse 体重记录响应
type WeightResponse struct {
	ID         uint      `json:"id"`
	UserID     uint      `json:"user_id"`
	RecordDate time.Time `json:"record_date"`
	Weight     float64   `json:"weight"`
	Height     float64   `json:"height,omitempty"`
	BMI        float64   `json:"bmi,omitempty"`
	BodyFat    float64   `json:"body_fat,omitempty"`
	Waist      float64   `json:"waist,omitempty"`
	Chest      float64   `json:"chest,omitempty"`
	Arm        float64   `json:"arm,omitempty"`
	Hip        float64   `json:"hip,omitempty"`
	Thigh      float64   `json:"thigh,omitempty"`
	Note       string    `json:"note,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// CalculateBMI 计算BMI值
func (w *WeightRecord) CalculateBMI() float64 {
	if w.Height > 0 {
		heightInMeter := w.Height / 100 // 转换为米
		w.BMI = w.Weight / (heightInMeter * heightInMeter)
		return w.BMI
	}
	return 0
}
