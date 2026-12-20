package dao

import (
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/utils"

	"gorm.io/gorm"
)

type DietDAO struct{ db *gorm.DB }

func NewDietDAO() *DietDAO { return &DietDAO{db: utils.GetDB()} }

func (d *DietDAO) CreateRecord(r *model.DietRecord) error { return d.db.Create(r).Error }

func (d *DietDAO) Delete(id uint, userID uint) error {
	return d.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.DietRecord{}).Error
}

func (d *DietDAO) Update(id uint, userID uint, updates map[string]interface{}) (*model.DietRecord, error) {
	result := d.db.Model(&model.DietRecord{}).Where("id = ? AND user_id = ?", id, userID).Updates(updates)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var record model.DietRecord
	err := d.db.First(&record, id).Error
	return &record, err
}

func (d *DietDAO) FindByUserID(userID uint, page, pageSize int) ([]model.DietRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	var records []model.DietRecord
	var total int64
	base := d.db.Session(&gorm.Session{}).Model(&model.DietRecord{}).Where("user_id = ?", userID)
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := base.Session(&gorm.Session{}).Order("record_date DESC, created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&records).Error
	return records, total, err
}

// Food 相关
func (d *DietDAO) FindFoods(keyword string, category string, userID uint) ([]model.Food, error) {
	var foods []model.Food
	query := d.db.Session(&gorm.Session{}).Where("user_id IS NULL OR user_id = 0 OR user_id = ?", userID)
	if keyword != "" && keyword != "undefined" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	if category != "" && category != "全部" && category != "undefined" {
		query = query.Where("category = ?", category)
	}
	err := query.Order("is_custom ASC, category, name").Limit(300).Find(&foods).Error
	return foods, err
}

func (d *DietDAO) CreateFood(f *model.Food) error { return d.db.Create(f).Error }

func (d *DietDAO) DeleteCustomFood(id, userID uint) error {
	result := d.db.Where("id = ? AND user_id = ? AND is_custom = ?", id, userID, true).Delete(&model.Food{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
