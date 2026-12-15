package service

import (
	"errors"
	"math"
	"strings"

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

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

// SanitizeBodyMeasurements 校验并标准化身体围度与体脂率（0 表示未填写）
func SanitizeBodyMeasurements(req *model.CreateWeightRequest) error {
	if req.BodyFat != 0 {
		if req.BodyFat < 2 || req.BodyFat > 70 {
			return errors.New("体脂率需在 2% - 70% 之间")
		}
		req.BodyFat = round1(req.BodyFat)
	}

	checks := []struct {
		name string
		ptr  *float64
		min  float64
		max  float64
	}{
		{"腰围", &req.Waist, 30, 220},
		{"胸围", &req.Chest, 40, 220},
		{"臂围", &req.Arm, 15, 100},
		{"臀围", &req.Hip, 40, 220},
		{"大腿围", &req.Thigh, 25, 130},
	}
	for _, c := range checks {
		if *c.ptr != 0 {
			if *c.ptr < c.min || *c.ptr > c.max {
				return errors.New(c.name + "数值超出合理范围")
			}
			*c.ptr = round1(*c.ptr)
		}
	}

	req.Note = strings.TrimSpace(req.Note)
	if len([]rune(req.Note)) > 120 {
		req.Note = string([]rune(req.Note)[:120])
	}
	return nil
}

func (s *WeightService) Create(userID uint, req *model.CreateWeightRequest) (*model.WeightRecord, error) {
	if err := SanitizeBodyMeasurements(req); err != nil {
		return nil, err
	}

	height := req.Height
	if height <= 0 && s.userDAO != nil {
		if user, err := s.userDAO.FindByID(userID); err == nil && user.Height > 0 {
			height = user.Height
		}
	}

	r := &model.WeightRecord{
		UserID:     userID,
		RecordDate: req.RecordDate,
		Weight:     round1(req.Weight),
		Height:     round1(height),
		BMI:        ComputeBMI(req.Weight, height),
		BodyFat:    req.BodyFat,
		Waist:      req.Waist,
		Chest:      req.Chest,
		Arm:        req.Arm,
		Hip:        req.Hip,
		Thigh:      req.Thigh,
		Note:       req.Note,
	}
	if err := s.weightDAO.Create(r); err != nil {
		return nil, errors.New("创建体重记录失败")
	}

	// 同步更新个人资料中的最新体重（非关键路径，失败不阻断）
	if s.userDAO != nil {
		_ = s.userDAO.UpdateFields(userID, map[string]interface{}{"weight": r.Weight})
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

func (s *WeightService) Update(id uint, userID uint, req *model.UpdateWeightRequest) (*model.WeightRecord, error) {
	existing, err := s.weightDAO.FindByID(id, userID)
	if err != nil {
		return nil, errors.New("体重记录不存在")
	}

	checkReq := &model.CreateWeightRequest{
		Weight:  req.Weight,
		Height:  req.Height,
		BodyFat: req.BodyFat,
		Waist:   req.Waist,
		Chest:   req.Chest,
		Arm:     req.Arm,
		Hip:     req.Hip,
		Thigh:   req.Thigh,
		Note:    req.Note,
	}
	if err := SanitizeBodyMeasurements(checkReq); err != nil {
		return nil, err
	}

	height := req.Height
	if height <= 0 {
		height = existing.Height
	}
	if height <= 0 && s.userDAO != nil {
		if user, err := s.userDAO.FindByID(userID); err == nil && user.Height > 0 {
			height = user.Height
		}
	}

	if req.RecordDate != nil && !req.RecordDate.IsZero() {
		existing.RecordDate = *req.RecordDate
	}
	existing.Weight = round1(req.Weight)
	existing.Height = round1(height)
	existing.BMI = ComputeBMI(existing.Weight, height)
	existing.BodyFat = checkReq.BodyFat
	existing.Waist = checkReq.Waist
	existing.Chest = checkReq.Chest
	existing.Arm = checkReq.Arm
	existing.Hip = checkReq.Hip
	existing.Thigh = checkReq.Thigh
	existing.Note = checkReq.Note

	if err := s.weightDAO.Update(existing); err != nil {
		return nil, errors.New("更新体重记录失败")
	}

	// 若修改的是最新一条记录，同步刷新个人资料体重
	if s.userDAO != nil {
		if latest, err := s.weightDAO.FindLatest(userID); err == nil && latest.ID == existing.ID {
			_ = s.userDAO.UpdateFields(userID, map[string]interface{}{"weight": existing.Weight})
		}
	}
	return existing, nil
}

func (s *WeightService) Delete(id uint, userID uint) error {
	return s.weightDAO.Delete(id, userID)
}
