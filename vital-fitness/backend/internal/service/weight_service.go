package service

import (
	"errors"
	"math"

	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"
)

type WeightService struct {
	weightDAO *dao.WeightDAO
	userDAO   *dao.UserDAO
}

func NewWeightService() *WeightService {
	return &WeightService{
		weightDAO: dao.NewWeightDAO(),
		userDAO:   dao.NewUserDAO(),
	}
}

// ComputeBMI 计算保留 1 位小数的 BMI
func ComputeBMI(weightKg, heightCm float64) float64 {
	if weightKg <= 0 || heightCm <= 0 {
		return 0
	}
	h := heightCm / 100.0
	return math.Round((weightKg/(h*h))*10) / 10
}

func (s *WeightService) Create(userID uint, req *model.CreateWeightRequest) (*model.WeightRecord, error) {
	height := req.Height
	if height <= 0 && s.userDAO != nil {
		if user, err := s.userDAO.FindByID(userID); err == nil && user.Height > 0 {
			height = user.Height
		}
	}

	r := &model.WeightRecord{
		UserID:     userID,
		RecordDate: req.RecordDate,
		Weight:     req.Weight,
		Height:     height,
		BMI:        ComputeBMI(req.Weight, height),
	}
	if err := s.weightDAO.Create(r); err != nil {
		return nil, errors.New("创建体重记录失败")
	}

	// 同步更新个人资料中的最新体重（非关键路径，失败不阻断）
	if s.userDAO != nil {
		_ = s.userDAO.UpdateFields(userID, map[string]interface{}{"weight": req.Weight})
	}
	return r, nil
}

func (s *WeightService) GetList(userID uint, page, pageSize int) ([]model.WeightRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return s.weightDAO.FindByUserID(userID, page, pageSize)
}

func (s *WeightService) Delete(id uint, userID uint) error {
	return s.weightDAO.Delete(id, userID)
}
