package service

import (
	"errors"
	"time"

	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"
)

const DefaultDailyWaterGoalML = 2000

type WaterService struct {
	waterDAO *dao.WaterDAO
	userDAO  *dao.UserDAO
}

func NewWaterService() *WaterService {
	return &WaterService{
		waterDAO: dao.NewWaterDAO(),
		userDAO:  dao.NewUserDAO(),
	}
}

func normalizeWaterDate(date string) string {
	if len(date) >= 10 {
		return date[:10]
	}
	return time.Now().Format("2006-01-02")
}

func (s *WaterService) Add(userID uint, req *model.AddWaterRequest) (*model.DailyWaterResponse, error) {
	date := normalizeWaterDate(req.RecordDate)
	rec := &model.WaterRecord{
		UserID:     userID,
		RecordDate: date,
		AmountML:   req.AmountML,
	}
	if err := s.waterDAO.Create(rec); err != nil {
		return nil, errors.New("记录饮水失败")
	}
	return s.GetDaily(userID, date)
}

func (s *WaterService) GetDaily(userID uint, date string) (*model.DailyWaterResponse, error) {
	d := normalizeWaterDate(date)
	records, err := s.waterDAO.FindByDate(userID, d)
	if err != nil {
		return nil, errors.New("获取饮水记录失败")
	}
	total := 0
	for _, r := range records {
		total += r.AmountML
	}
	goal := DefaultDailyWaterGoalML
	if s.userDAO != nil {
		if user, uErr := s.userDAO.FindByID(userID); uErr == nil && user != nil {
			goal = EffectiveWaterGoal(user.DailyWaterGoal, user.Weight)
		}
	}
	return &model.DailyWaterResponse{
		RecordDate: d,
		TotalML:    total,
		GoalML:     goal,
		Records:    records,
	}, nil
}

func (s *WaterService) Delete(id uint, userID uint) error {
	return s.waterDAO.Delete(id, userID)
}
