package dao

import (
	"time"
	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/utils"
)

type APITokenDAO struct{}

func NewAPITokenDAO() *APITokenDAO {
	return &APITokenDAO{}
}

func (d *APITokenDAO) ListByUserID(userID uint) ([]model.APIToken, error) {
	var list []model.APIToken
	err := utils.GetDB().
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Find(&list).Error
	return list, err
}

func (d *APITokenDAO) CountByUserID(userID uint) (int64, error) {
	var count int64
	err := utils.GetDB().Model(&model.APIToken{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (d *APITokenDAO) Create(token *model.APIToken) error {
	return utils.GetDB().Create(token).Error
}

func (d *APITokenDAO) Delete(id, userID uint) (int64, error) {
	res := utils.GetDB().Where("id = ? AND user_id = ?", id, userID).Delete(&model.APIToken{})
	return res.RowsAffected, res.Error
}

func (d *APITokenDAO) FindByHash(hash string) (*model.APIToken, error) {
	var token model.APIToken
	err := utils.GetDB().Where("token_hash = ?", hash).First(&token).Error
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (d *APITokenDAO) TouchLastUsed(id uint, at time.Time) error {
	return utils.GetDB().Model(&model.APIToken{}).Where("id = ?", id).UpdateColumn("last_used_at", at).Error
}
