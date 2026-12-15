package dao

import (
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/utils"

	"gorm.io/gorm"
)

type WorkoutTemplateDAO struct{}

func NewWorkoutTemplateDAO() *WorkoutTemplateDAO {
	return &WorkoutTemplateDAO{}
}

func (d *WorkoutTemplateDAO) ListByUserID(userID uint) ([]model.WorkoutTemplate, error) {
	var list []model.WorkoutTemplate
	err := utils.GetDB().
		Where("user_id = ?", userID).
		Order("use_count DESC, updated_at DESC, id DESC").
		Find(&list).Error
	return list, err
}

func (d *WorkoutTemplateDAO) IncrementUseCount(id, userID uint) error {
	return utils.GetDB().
		Model(&model.WorkoutTemplate{}).
		Where("id = ? AND user_id = ?", id, userID).
		UpdateColumn("use_count", gorm.Expr("use_count + 1")).Error
}

func (d *WorkoutTemplateDAO) FindByID(id, userID uint) (*model.WorkoutTemplate, error) {
	var tpl model.WorkoutTemplate
	err := utils.GetDB().Where("id = ? AND user_id = ?", id, userID).First(&tpl).Error
	return &tpl, err
}

func (d *WorkoutTemplateDAO) Create(tpl *model.WorkoutTemplate) error {
	return utils.GetDB().Create(tpl).Error
}

func (d *WorkoutTemplateDAO) Save(tpl *model.WorkoutTemplate) error {
	return utils.GetDB().Save(tpl).Error
}

func (d *WorkoutTemplateDAO) Delete(id, userID uint) error {
	return utils.GetDB().Where("id = ? AND user_id = ?", id, userID).Delete(&model.WorkoutTemplate{}).Error
}
