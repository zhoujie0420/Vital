package service

import (
	"encoding/json"
	"errors"
	"math"
	"strings"

	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"
)

type MealComboService struct {
	dao *dao.MealComboDAO
}

func NewMealComboService() *MealComboService {
	return &MealComboService{dao: dao.NewMealComboDAO()}
}

// SanitizeMealComboItems 校验并汇总套餐营养素
func SanitizeMealComboItems(items []model.MealComboItem) ([]model.MealComboItem, float64, float64, float64, float64, error) {
	valid := make([]model.MealComboItem, 0, len(items))
	var cal, pro, carbs, fat float64
	for _, it := range items {
		name := strings.TrimSpace(it.Name)
		if name == "" || it.Grams <= 0 {
			continue
		}
		if it.Calories < 0 {
			it.Calories = 0
		}
		if it.Protein < 0 {
			it.Protein = 0
		}
		if it.Carbs < 0 {
			it.Carbs = 0
		}
		if it.Fat < 0 {
			it.Fat = 0
		}
		it.Name = name
		valid = append(valid, it)
		cal += it.Calories
		pro += it.Protein
		carbs += it.Carbs
		fat += it.Fat
	}
	if len(valid) == 0 {
		return nil, 0, 0, 0, 0, errors.New("请至少包含一种有效食物")
	}
	r1 := func(v float64) float64 { return math.Round(v*10) / 10 }
	return valid, r1(cal), r1(pro), r1(carbs), r1(fat), nil
}

func toMealComboDTO(c model.MealCombo) model.MealComboDTO {
	var items []model.MealComboItem
	_ = json.Unmarshal([]byte(c.ItemsJSON), &items)
	if items == nil {
		items = []model.MealComboItem{}
	}
	return model.MealComboDTO{
		ID:            c.ID,
		Name:          c.Name,
		Items:         items,
		TotalCalories: c.TotalCalories,
		Protein:       c.Protein,
		Carbs:         c.Carbs,
		Fat:           c.Fat,
		CreatedAt:     c.CreatedAt,
	}
}

func (s *MealComboService) List(userID uint) ([]model.MealComboDTO, error) {
	rows, err := s.dao.ListByUserID(userID)
	if err != nil {
		return nil, errors.New("获取常用套餐失败")
	}
	res := make([]model.MealComboDTO, 0, len(rows))
	for _, r := range rows {
		res = append(res, toMealComboDTO(r))
	}
	return res, nil
}

func (s *MealComboService) Create(userID uint, req *model.CreateMealComboRequest) (*model.MealComboDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("请输入套餐名称")
	}
	valid, cal, pro, carbs, fat, err := SanitizeMealComboItems(req.Items)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(valid)
	if err != nil {
		return nil, errors.New("序列化套餐食物失败")
	}
	combo := &model.MealCombo{
		UserID:        userID,
		Name:          name,
		ItemsJSON:     string(raw),
		TotalCalories: cal,
		Protein:       pro,
		Carbs:         carbs,
		Fat:           fat,
	}
	if err := s.dao.Create(combo); err != nil {
		return nil, errors.New("保存常用套餐失败")
	}
	dto := toMealComboDTO(*combo)
	return &dto, nil
}

func (s *MealComboService) Delete(id, userID uint) error {
	return s.dao.Delete(id, userID)
}
