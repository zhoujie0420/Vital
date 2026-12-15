package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"strings"

	"vital-fitness/backend/internal/dao"
	"vital-fitness/backend/internal/model"
)

type WorkoutService struct {
	workoutDAO  *dao.WorkoutDAO
	templateDAO *dao.WorkoutTemplateDAO
}

func NewWorkoutService() *WorkoutService {
	return &WorkoutService{
		workoutDAO:  dao.NewWorkoutDAO(),
		templateDAO: dao.NewWorkoutTemplateDAO(),
	}
}

// NormalizeSetType 规范化组类型（normal / warmup / dropset / failure）
func NormalizeSetType(st string) string {
	switch strings.ToLower(strings.TrimSpace(st)) {
	case "warmup":
		return "warmup"
	case "dropset":
		return "dropset"
	case "failure":
		return "failure"
	default:
		return ""
	}
}

// SummarizeSets 校验并从逐组明细中汇总最大重量、组数和对应次数
func SummarizeSets(sets []model.SetItem) (maxWeight float64, totalSets int, bestReps int, encoded string, err error) {
	valid := make([]model.SetItem, 0, len(sets))
	for _, s := range sets {
		if s.Weight < 0 || s.Reps <= 0 {
			continue
		}
		s.SetType = NormalizeSetType(s.SetType)
		if s.RPE < 5 || s.RPE > 10 {
			s.RPE = 0
		} else {
			s.RPE = math.Round(s.RPE*2) / 2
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
	resp.RecentSessions = make([]model.ExerciseRecentSession, 0, 5)

	for idx, w := range workouts {
		if resp.LastNote == "" && strings.TrimSpace(w.Notes) != "" {
			resp.LastNote = strings.TrimSpace(w.Notes)
		}
		sets := ParseWorkoutSets(w)
		var sessionMaxW, sessionBest1RM float64
		for _, s := range sets {
			if s.Weight > resp.MaxWeight {
				resp.MaxWeight = s.Weight
			}
			if s.Reps > resp.MaxReps {
				resp.MaxReps = s.Reps
			}
			if rm := Estimate1RM(s.Weight, s.Reps); rm > resp.Estimated1RM {
				resp.Estimated1RM = rm
			}
			if NormalizeSetType(s.SetType) != "warmup" {
				if s.Weight > sessionMaxW {
					sessionMaxW = s.Weight
				}
				if rm := Estimate1RM(s.Weight, s.Reps); rm > sessionBest1RM {
					sessionBest1RM = rm
				}
			}
		}
		if idx < 5 {
			vol, _ := ComputeSetsVolume(sets)
			dateStr := ""
			if !w.WorkoutDate.IsZero() {
				dateStr = w.WorkoutDate.Format("2006-01-02")
			}
			resp.RecentSessions = append(resp.RecentSessions, model.ExerciseRecentSession{
				Date:         dateStr,
				MaxWeight:    sessionMaxW,
				Estimated1RM: sessionBest1RM,
				Volume:       vol,
				Sets:         sets,
				Notes:        strings.TrimSpace(w.Notes),
			})
		}
	}
	return resp
}

// ComputeSetsVolume 计算逐组有效总容量 (Σ weight × reps，自动排除热身组 warmup) 与总次数
func ComputeSetsVolume(sets []model.SetItem) (volume float64, totalReps int) {
	for _, s := range sets {
		if s.Reps <= 0 || s.Weight < 0 {
			continue
		}
		if NormalizeSetType(s.SetType) == "warmup" {
			continue
		}
		totalReps += s.Reps
		volume += s.Weight * float64(s.Reps)
	}
	return math.Round(volume*10) / 10, totalReps
}

// DetectNewPR 判断本次某动作的正式组数据是否打破了历史最高重量或预估 1RM（自重动作比较单组最多次数，自动跳过热身组）
func DetectNewPR(prev *model.ExerciseHistoryResponse, sets []model.SetItem) (isPR bool, bestWeight float64, bestReps int, best1RM float64) {
	for _, s := range sets {
		if s.Reps <= 0 || s.Weight < 0 || NormalizeSetType(s.SetType) == "warmup" {
			continue
		}
		if s.Weight > bestWeight || (s.Weight == bestWeight && s.Reps > bestReps) {
			bestWeight = s.Weight
			bestReps = s.Reps
		}
		if rm := Estimate1RM(s.Weight, s.Reps); rm > best1RM {
			best1RM = rm
		}
	}
	if bestReps == 0 {
		return false, 0, 0, 0
	}
	if prev == nil || prev.TotalSessions == 0 {
		return true, bestWeight, bestReps, best1RM
	}
	if bestWeight > 0 {
		if bestWeight > prev.MaxWeight || best1RM > prev.Estimated1RM {
			return true, bestWeight, bestReps, best1RM
		}
		return false, bestWeight, bestReps, best1RM
	}
	// 自重动作：按单组最多次数判定 PR
	maxRepsThis := 0
	for _, s := range sets {
		if NormalizeSetType(s.SetType) == "warmup" {
			continue
		}
		if s.Reps > maxRepsThis {
			maxRepsThis = s.Reps
		}
	}
	return maxRepsThis > prev.MaxReps, 0, maxRepsThis, 0
}

func generateSessionID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "ws_" + hex.EncodeToString(b)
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
		UserID:          userID,
		ExerciseID:      req.ExerciseID,
		WorkoutDate:     req.WorkoutDate,
		Weight:          weight,
		Sets:            sets,
		Reps:            reps,
		SetDetails:      setDetailsJSON,
		RestTime:        req.RestTime,
		DurationSeconds: req.DurationSeconds,
		SessionID:       req.SessionID,
		SessionTitle:    strings.TrimSpace(req.SessionTitle),
		SupersetGroup:   strings.TrimSpace(req.SupersetGroup),
		Feeling:         req.Feeling,
		Notes:           req.Notes,
	}
	if err := s.workoutDAO.Create(workout); err != nil {
		return nil, errors.New("创建训练记录失败")
	}
	return s.workoutDAO.FindByID(workout.ID, userID)
}

// CreateWorkoutSession 一次保存多个训练动作并自动计算时长、容量与新 PR 战报
func (s *WorkoutService) CreateWorkoutSession(userID uint, req *model.CreateWorkoutSessionRequest) (*model.WorkoutSessionSummary, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("请至少完成一个动作")
	}

	sessionID := generateSessionID()
	title := strings.TrimSpace(req.SessionTitle)
	if title == "" {
		title = "自由训练"
	}

	summary := &model.WorkoutSessionSummary{
		SessionID:       sessionID,
		SessionTitle:    title,
		WorkoutDate:     req.WorkoutDate,
		DurationSeconds: req.DurationSeconds,
		NewPRs:          make([]model.NewPRInfo, 0),
		Workouts:        make([]model.Workout, 0, len(req.Items)),
	}

	for _, item := range req.Items {
		maxW, totalSets, bestReps, encoded, err := SummarizeSets(item.SetDetails)
		if err != nil {
			continue
		}

		// 先查历史 PR，再写入本次记录
		prevHist, _ := s.GetExerciseHistory(userID, item.ExerciseID)
		isPR, prW, prR, pr1RM := DetectNewPR(prevHist, item.SetDetails)

		notes := strings.TrimSpace(item.Notes)
		if notes == "" {
			notes = strings.TrimSpace(req.Notes)
		}

		superset := strings.TrimSpace(item.SupersetGroup)
		if len(superset) > 16 {
			superset = superset[:16]
		}

		w := &model.Workout{
			UserID:          userID,
			ExerciseID:      item.ExerciseID,
			WorkoutDate:     req.WorkoutDate,
			Weight:          maxW,
			Sets:            totalSets,
			Reps:            bestReps,
			SetDetails:      encoded,
			RestTime:        item.RestTime,
			DurationSeconds: req.DurationSeconds,
			SessionID:       sessionID,
			SessionTitle:    title,
			SupersetGroup:   superset,
			Notes:           notes,
		}
		if err := s.workoutDAO.Create(w); err != nil {
			return nil, errors.New("保存训练会话失败")
		}
		loaded, err := s.workoutDAO.FindByID(w.ID, userID)
		if err != nil {
			loaded = w
		}

		vol, repsCount := ComputeSetsVolume(item.SetDetails)
		summary.Workouts = append(summary.Workouts, *loaded)
		summary.ExerciseCount++
		summary.TotalSets += totalSets
		summary.TotalReps += repsCount
		summary.TotalVolume = math.Round((summary.TotalVolume+vol)*10) / 10

		if isPR {
			summary.NewPRs = append(summary.NewPRs, model.NewPRInfo{
				ExerciseID:   item.ExerciseID,
				ExerciseName: loaded.Exercise.Name,
				Weight:       prW,
				Reps:         prR,
				Estimated1RM: pr1RM,
			})
		}
	}

	if summary.ExerciseCount == 0 {
		return nil, errors.New("请至少填写一组有效训练数据")
	}

	if req.TemplateID > 0 && s.templateDAO != nil {
		_ = s.templateDAO.IncrementUseCount(req.TemplateID, userID)
	}

	return summary, nil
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

func (s *WorkoutService) GetExercises(userID uint, category string) ([]model.Exercise, error) {
	return s.workoutDAO.FindAllExercises(userID, category)
}

func (s *WorkoutService) CreateExercise(userID uint, req *model.Exercise) error {
	req.Name = strings.TrimSpace(req.Name)
	req.Category = strings.TrimSpace(req.Category)
	if req.Name == "" {
		return errors.New("动作名称不能为空")
	}
	if len([]rune(req.Name)) > 60 {
		return errors.New("动作名称不能超过 60 个字符")
	}
	if req.Category == "" {
		req.Category = "其他"
	}
	req.UserID = userID
	req.IsCustom = true
	return s.workoutDAO.CreateExercise(req)
}

func (s *WorkoutService) DeleteExercise(id uint, userID uint) error {
	affected, err := s.workoutDAO.DeleteCustomExercise(id, userID)
	if err != nil {
		return errors.New("删除动作失败")
	}
	if affected == 0 {
		return errors.New("动作不存在或无权删除系统预置动作")
	}
	return nil
}
