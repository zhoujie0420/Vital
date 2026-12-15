package service

import (
	"errors"

	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"
)

type DietService struct{ dietDAO *dao.DietDAO }

func NewDietService() *DietService { return &DietService{dietDAO: dao.NewDietDAO()} }

func (s *DietService) CreateRecord(userID uint, req *model.CreateDietRequest) (*model.DietRecord, error) {
	r := &model.DietRecord{
		UserID:        userID,
		RecordDate:    req.RecordDate,
		MealType:      req.MealType,
		FoodItems:     req.FoodItems,
		TotalCalories: req.TotalCalories,
		Protein:       req.Protein,
		Carbs:         req.Carbs,
		Fat:           req.Fat,
		Notes:         req.Notes,
	}
	if err := s.dietDAO.CreateRecord(r); err != nil {
		return nil, errors.New("创建饮食记录失败")
	}
	return r, nil
}

func (s *DietService) DeleteRecord(id uint, userID uint) error {
	return s.dietDAO.Delete(id, userID)
}

func (s *DietService) UpdateRecord(id uint, userID uint, req *model.UpdateDietRequest) (*model.DietRecord, error) {
	updates := map[string]interface{}{}
	if req.MealType != "" {
		updates["meal_type"] = req.MealType
	}
	if req.FoodItems != "" {
		updates["food_items"] = req.FoodItems
		updates["total_calories"] = req.TotalCalories
		updates["protein"] = req.Protein
		updates["carbs"] = req.Carbs
		updates["fat"] = req.Fat
		updates["notes"] = req.Notes
	} else {
		if req.TotalCalories > 0 {
			updates["total_calories"] = req.TotalCalories
		}
		if req.Protein > 0 {
			updates["protein"] = req.Protein
		}
		if req.Carbs > 0 {
			updates["carbs"] = req.Carbs
		}
		if req.Fat > 0 {
			updates["fat"] = req.Fat
		}
		if req.Notes != "" {
			updates["notes"] = req.Notes
		}
	}
	if req.WaterIntake > 0 {
		updates["water_intake"] = req.WaterIntake
	}
	if len(updates) == 0 {
		return nil, errors.New("没有可更新的字段")
	}
	return s.dietDAO.Update(id, userID, updates)
}

func (s *DietService) GetRecords(userID uint, page, pageSize int) ([]model.DietRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return s.dietDAO.FindByUserID(userID, page, pageSize)
}

func (s *DietService) GetFoods(keyword, category string, userID uint) ([]model.Food, error) {
	return s.dietDAO.FindFoods(keyword, category, userID)
}

func (s *DietService) CreateFood(userID uint, req *model.CreateFoodRequest) (*model.Food, error) {
	f := &model.Food{
		Name:     req.Name,
		Category: req.Category,
		Calories: req.Calories,
		Protein:  req.Protein,
		Carbs:    req.Carbs,
		Fat:      req.Fat,
		Unit:     req.Unit,
		IsCustom: true,
		UserID:   userID,
	}
	if f.Unit == "" {
		f.Unit = "100g"
	}
	if err := s.dietDAO.CreateFood(f); err != nil {
		return nil, errors.New("创建食物失败")
	}
	return f, nil
}

func (s *DietService) DeleteFood(id, userID uint) error {
	return s.dietDAO.DeleteCustomFood(id, userID)
}
