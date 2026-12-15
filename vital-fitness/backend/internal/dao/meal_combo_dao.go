package dao

import (
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/utils"
)

type MealComboDAO struct{}

func NewMealComboDAO() *MealComboDAO {
	return &MealComboDAO{}
}

func (d *MealComboDAO) ListByUserID(userID uint) ([]model.MealCombo, error) {
	var list []model.MealCombo
	err := utils.GetDB().
		Where("user_id = ?", userID).
		Order("id DESC").
		Limit(30).
		Find(&list).Error
	return list, err
}

func (d *MealComboDAO) Create(combo *model.MealCombo) error {
	return utils.GetDB().Create(combo).Error
}

func (d *MealComboDAO) Delete(id, userID uint) error {
	return utils.GetDB().Where("id = ? AND user_id = ?", id, userID).Delete(&model.MealCombo{}).Error
}
