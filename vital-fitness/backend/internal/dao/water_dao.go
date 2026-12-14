package dao

import (
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/utils"

	"gorm.io/gorm"
)

type WaterDAO struct {
	db *gorm.DB
}

func NewWaterDAO() *WaterDAO {
	return &WaterDAO{db: utils.GetDB()}
}

func (d *WaterDAO) Create(r *model.WaterRecord) error {
	return d.db.Create(r).Error
}

func (d *WaterDAO) FindByDate(userID uint, date string) ([]model.WaterRecord, error) {
	var records []model.WaterRecord
	err := d.db.Where("user_id = ? AND record_date = ?", userID, date).
		Order("created_at DESC").Find(&records).Error
	return records, err
}

func (d *WaterDAO) Delete(id uint, userID uint) error {
	return d.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.WaterRecord{}).Error
}
