package dao

import (
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/utils"

	"gorm.io/gorm"
)

type DietPlanDAO struct {
	db *gorm.DB
}

func NewDietPlanDAO() *DietPlanDAO {
	return &DietPlanDAO{db: utils.GetDB()}
}

func (d *DietPlanDAO) FindByUserID(userID uint) ([]model.DietPlan, error) {
	var plans []model.DietPlan
	err := d.db.Where("user_id = ?", userID).Order("created_at ASC").Find(&plans).Error
	return plans, err
}

func (d *DietPlanDAO) FindByClientID(userID uint, clientID string) (*model.DietPlan, error) {
	var plan model.DietPlan
	err := d.db.Where("user_id = ? AND client_id = ?", userID, clientID).First(&plan).Error
	return &plan, err
}

func (d *DietPlanDAO) Create(plan *model.DietPlan) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		if plan.IsActive {
			if err := tx.Model(&model.DietPlan{}).Where("user_id = ?", plan.UserID).Update("is_active", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(plan).Error
	})
}

func (d *DietPlanDAO) Update(plan *model.DietPlan) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		if plan.IsActive {
			if err := tx.Model(&model.DietPlan{}).
				Where("user_id = ? AND id <> ?", plan.UserID, plan.ID).
				Update("is_active", false).Error; err != nil {
				return err
			}
		}
		return tx.Save(plan).Error
	})
}

func (d *DietPlanDAO) Delete(userID uint, clientID string) error {
	return d.db.Where("user_id = ? AND client_id = ?", userID, clientID).Delete(&model.DietPlan{}).Error
}

func (d *DietPlanDAO) SetActive(userID uint, clientID string, active bool) (*model.DietPlan, error) {
	var target model.DietPlan
	err := d.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND client_id = ?", userID, clientID).First(&target).Error; err != nil {
			return err
		}
		if active {
			if err := tx.Model(&model.DietPlan{}).Where("user_id = ?", userID).Update("is_active", false).Error; err != nil {
				return err
			}
		}
		target.IsActive = active
		return tx.Model(&target).Update("is_active", active).Error
	})
	if err != nil {
		return nil, err
	}
	return &target, nil
}
