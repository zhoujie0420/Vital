package service

import (
	"encoding/json"
	"errors"
	"math"

	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"
)

type WorkoutService struct {
	workoutDAO *dao.WorkoutDAO
}

func NewWorkoutService() *WorkoutService {
	return &WorkoutService{workoutDAO: dao.NewWorkoutDAO()}
}

// SummarizeSets 校验并从逐组明细中汇总最大重量、组数和对应次数
func SummarizeSets(sets []model.SetItem) (maxWeight float64, totalSets int, bestReps int, encoded string, err error) {
	valid := make([]model.SetItem, 0, len(sets))
	for _, s := range sets {
		if s.Weight < 0 || s.Reps <= 0 {
			continue
		}
		valid = append(valid, s)
	}
	if len(valid) == 0 {
		return 0, 0, 0, "", errors.New("请至少填写一组有效训练数据")
	}

	maxWeight = valid[0].Weight
	bestReps = valid[0].Reps
	for _, s := range valid[1:] {
		if s.Weight > maxWeight || (s.Weight == maxWeight && s.Reps > bestReps) {
			maxWeight = s.Weight
			bestReps = s.Reps
		}
	}

	raw, marshalErr := json.Marshal(valid)
	if marshalErr != nil {
		return 0, 0, 0, "", errors.New("序列化组数据失败")
	}
	return maxWeight, len(valid), bestReps, string(raw), nil
}

// ParseWorkoutSets 解析单条训练记录的逐组明细，兼容旧记录
func ParseWorkoutSets(w model.Workout) []model.SetItem {
	if w.SetDetails != "" {
		var sets []model.SetItem
		if err := json.Unmarshal([]byte(w.SetDetails), &sets); err == nil && len(sets) > 0 {
			return sets
		}
	}
	count := w.Sets
	if count < 1 {
		count = 1
	}
	sets := make([]model.SetItem, count)
	for i := 0; i < count; i++ {
		sets[i] = model.SetItem{Weight: w.Weight, Reps: w.Reps}
	}
	return sets
}

// Estimate1RM 使用 Epley 公式计算预估极限重量 (1RM)
func Estimate1RM(weight float64, reps int) float64 {
	if weight <= 0 || reps <= 0 {
		return 0
	}
	if reps == 1 {
		return math.Round(weight*10) / 10
	}
	return math.Round(weight*(1+float64(reps)/30.0)*10) / 10
}

// ComputeExerciseHistory 根据某动作的历史训练列表（按时间倒序）汇总上次记录和 PR
func ComputeExerciseHistory(exerciseID uint, workouts []model.Workout) *model.ExerciseHistoryResponse {
	resp := &model.ExerciseHistoryResponse{
		ExerciseID:    exerciseID,
		TotalSessions: int64(len(workouts)),
	}
	if len(workouts) == 0 {
		return resp
	}

	latest := workouts[0]
	resp.LastWorkout = &latest
	resp.LastSets = ParseWorkoutSets(latest)

	for _, w := range workouts {
		for _, s := range ParseWorkoutSets(w) {
			if s.Weight > resp.MaxWeight {
				resp.MaxWeight = s.Weight
			}
			if s.Reps > resp.MaxReps {
				resp.MaxReps = s.Reps
			}
			if rm := Estimate1RM(s.Weight, s.Reps); rm > resp.Estimated1RM {
				resp.Estimated1RM = rm
			}
		}
	}
	return resp
}

func (s *WorkoutService) CreateWorkout(userID uint, req *model.CreateWorkoutRequest) (*model.Workout, error) {
	weight := req.Weight
	sets := req.Sets
	reps := req.Reps
	setDetailsJSON := ""

	if len(req.SetDetails) > 0 {
		w, st, r, encoded, err := SummarizeSets(req.SetDetails)
		if err != nil {
			return nil, err
		}
		weight, sets, reps, setDetailsJSON = w, st, r, encoded
	} else {
		if weight < 0 {
			return nil, errors.New("重量不能为负数")
		}
		if sets < 1 || reps < 1 {
			return nil, errors.New("组数和次数必须大于0")
		}
	}

	workout := &model.Workout{
		UserID:      userID,
		ExerciseID:  req.ExerciseID,
		WorkoutDate: req.WorkoutDate,
		Weight:      weight,
		Sets:        sets,
		Reps:        reps,
		SetDetails:  setDetailsJSON,
		RestTime:    req.RestTime,
		Feeling:     req.Feeling,
		Notes:       req.Notes,
	}
	if err := s.workoutDAO.Create(workout); err != nil {
		return nil, errors.New("创建训练记录失败")
	}
	return s.workoutDAO.FindByID(workout.ID, userID)
}

func (s *WorkoutService) GetWorkouts(userID uint, category string, page, pageSize int) ([]model.Workout, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return s.workoutDAO.FindByUserID(userID, category, page, pageSize)
}

func (s *WorkoutService) GetWorkout(id uint, userID uint) (*model.Workout, error) {
	return s.workoutDAO.FindByID(id, userID)
}

func (s *WorkoutService) GetExerciseHistory(userID uint, exerciseID uint) (*model.ExerciseHistoryResponse, error) {
	workouts, err := s.workoutDAO.FindAllByExercise(userID, exerciseID)
	if err != nil {
		return nil, errors.New("查询动作历史失败")
	}
	return ComputeExerciseHistory(exerciseID, workouts), nil
}

func (s *WorkoutService) UpdateWorkout(id uint, userID uint, req *model.UpdateWorkoutRequest) (*model.Workout, error) {
	workout, err := s.workoutDAO.FindByID(id, userID)
	if err != nil {
		return nil, errors.New("训练记录不存在")
	}

	if req.ExerciseID != 0 {
		workout.ExerciseID = req.ExerciseID
	}
	if !req.WorkoutDate.IsZero() {
		workout.WorkoutDate = req.WorkoutDate
	}
	if len(req.SetDetails) > 0 {
		w, st, r, encoded, err := SummarizeSets(req.SetDetails)
		if err != nil {
			return nil, err
		}
		workout.Weight = w
		workout.Sets = st
		workout.Reps = r
		workout.SetDetails = encoded
	} else {
		if req.Weight != nil && *req.Weight >= 0 {
			workout.Weight = *req.Weight
		}
		if req.Sets > 0 {
			workout.Sets = req.Sets
		}
		if req.Reps > 0 {
			workout.Reps = req.Reps
		}
	}
	if req.RestTime != 0 {
		workout.RestTime = req.RestTime
	}
	if req.Feeling != 0 {
		workout.Feeling = req.Feeling
	}
	if req.Notes != nil {
		workout.Notes = *req.Notes
	}

	if err := s.workoutDAO.Update(workout); err != nil {
		return nil, errors.New("更新失败")
	}
	return workout, nil
}

func (s *WorkoutService) DeleteWorkout(id uint, userID uint) error {
	return s.workoutDAO.Delete(id, userID)
}

func (s *WorkoutService) GetExercises(category string) ([]model.Exercise, error) {
	return s.workoutDAO.FindAllExercises(category)
}

func (s *WorkoutService) CreateExercise(req *model.Exercise) error {
	return s.workoutDAO.CreateExercise(req)
}
