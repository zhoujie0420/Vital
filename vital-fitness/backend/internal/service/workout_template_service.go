package service

import (
	"encoding/json"
	"errors"
	"strings"

	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"
)

type WorkoutTemplateService struct {
	templateDAO *dao.WorkoutTemplateDAO
}

func NewWorkoutTemplateService() *WorkoutTemplateService {
	return &WorkoutTemplateService{templateDAO: dao.NewWorkoutTemplateDAO()}
}

// NormalizeTemplateExercises 校验并规范化模板动作列表
func NormalizeTemplateExercises(items []model.TemplateExerciseItem) ([]model.TemplateExerciseItem, string, error) {
	cleaned := make([]model.TemplateExerciseItem, 0, len(items))
	for _, it := range items {
		if it.ExerciseID == 0 {
			continue
		}
		sets := it.DefaultSets
		if sets < 1 {
			sets = 3
		}
		if sets > 20 {
			sets = 20
		}
		rest := it.RestTime
		if rest <= 0 {
			rest = 90
		}
		cleaned = append(cleaned, model.TemplateExerciseItem{
			ExerciseID:   it.ExerciseID,
			ExerciseName: strings.TrimSpace(it.ExerciseName),
			Category:     strings.TrimSpace(it.Category),
			DefaultSets:  sets,
			RestTime:     rest,
		})
	}
	if len(cleaned) == 0 {
		return nil, "", errors.New("模板至少需要包含一个动作")
	}
	raw, err := json.Marshal(cleaned)
	if err != nil {
		return nil, "", errors.New("序列化模板动作失败")
	}
	return cleaned, string(raw), nil
}

// WorkoutTemplateToDTO 将数据库记录转为响应 DTO
func WorkoutTemplateToDTO(tpl model.WorkoutTemplate) model.WorkoutTemplateDTO {
	var items []model.TemplateExerciseItem
	if tpl.ExercisesJSON != "" {
		_ = json.Unmarshal([]byte(tpl.ExercisesJSON), &items)
	}
	if items == nil {
		items = []model.TemplateExerciseItem{}
	}
	return model.WorkoutTemplateDTO{
		ID:          tpl.ID,
		Name:        tpl.Name,
		Description: tpl.Description,
		Exercises:   items,
		UseCount:    tpl.UseCount,
		UpdatedAt:   tpl.UpdatedAt,
	}
}

func (s *WorkoutTemplateService) List(userID uint) ([]model.WorkoutTemplateDTO, error) {
	rows, err := s.templateDAO.ListByUserID(userID)
	if err != nil {
		return nil, errors.New("获取训练模板失败")
	}
	res := make([]model.WorkoutTemplateDTO, 0, len(rows))
	for _, r := range rows {
		res = append(res, WorkoutTemplateToDTO(r))
	}
	return res, nil
}

func (s *WorkoutTemplateService) Create(userID uint, req *model.SaveWorkoutTemplateRequest) (*model.WorkoutTemplateDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("请输入模板名称")
	}
	_, raw, err := NormalizeTemplateExercises(req.Exercises)
	if err != nil {
		return nil, err
	}
	tpl := &model.WorkoutTemplate{
		UserID:        userID,
		Name:          name,
		Description:   strings.TrimSpace(req.Description),
		ExercisesJSON: raw,
	}
	if err := s.templateDAO.Create(tpl); err != nil {
		return nil, errors.New("保存训练模板失败")
	}
	dto := WorkoutTemplateToDTO(*tpl)
	return &dto, nil
}

func (s *WorkoutTemplateService) Update(id, userID uint, req *model.SaveWorkoutTemplateRequest) (*model.WorkoutTemplateDTO, error) {
	tpl, err := s.templateDAO.FindByID(id, userID)
	if err != nil {
		return nil, errors.New("训练模板不存在")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("请输入模板名称")
	}
	_, raw, err := NormalizeTemplateExercises(req.Exercises)
	if err != nil {
		return nil, err
	}
	tpl.Name = name
	tpl.Description = strings.TrimSpace(req.Description)
	tpl.ExercisesJSON = raw
	if err := s.templateDAO.Save(tpl); err != nil {
		return nil, errors.New("更新训练模板失败")
	}
	dto := WorkoutTemplateToDTO(*tpl)
	return &dto, nil
}

func (s *WorkoutTemplateService) Delete(id, userID uint) error {
	return s.templateDAO.Delete(id, userID)
}
