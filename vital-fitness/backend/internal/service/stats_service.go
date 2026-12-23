package service

import (
	"math"
	"sort"
	"strings"
	"time"

	"vital-fitness/backend/internal/model"
)

// WorkoutSessionKey 计算训练记录所属的场次标识（优先 session_id，旧记录按日期兜底）
func WorkoutSessionKey(w model.Workout) string {
	if sid := strings.TrimSpace(w.SessionID); sid != "" {
		return sid
	}
	return w.WorkoutDate.Format("2006-01-02")
}

// ComputeSessionStats 按训练场次（而非动作条数）统计总场次、今日场次与按天场次映射
func ComputeSessionStats(workouts []model.Workout, now time.Time) (totalSessions int, todaySessions int, daySessionCounts map[string]int) {
	todayKey := now.Format("2006-01-02")
	allKeys := make(map[string]struct{})
	byDayKeys := make(map[string]map[string]struct{})

	for _, w := range workouts {
		day := w.WorkoutDate.Format("2006-01-02")
		sKey := WorkoutSessionKey(w)
		allKeys[sKey] = struct{}{}
		if byDayKeys[day] == nil {
			byDayKeys[day] = make(map[string]struct{})
		}
		byDayKeys[day][sKey] = struct{}{}
	}

	daySessionCounts = make(map[string]int, len(byDayKeys))
	for day, set := range byDayKeys {
		daySessionCounts[day] = len(set)
	}
	return len(allKeys), daySessionCounts[todayKey], daySessionCounts
}

// ComputeWorkoutStreak 根据训练日期计数映射计算当前连续打卡、历史最长连胜与近 30 天点阵
// dateCounts 的 key 为 "YYYY-MM-DD"，value 为当日训练记录数
func ComputeWorkoutStreak(dateCounts map[string]int, now time.Time) model.StreakSummary {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	summary := model.StreakSummary{
		Recent30Days: make([]model.StreakDayItem, 0, 30),
	}

	// 1. 构建近 30 天点阵（含今天，按日期升序）
	for i := 29; i >= 0; i-- {
		d := today.AddDate(0, 0, -i)
		key := d.Format("2006-01-02")
		cnt := dateCounts[key]
		active := cnt > 0
		if active {
			summary.ActiveDays30++
		}
		summary.Recent30Days = append(summary.Recent30Days, model.StreakDayItem{
			Date:     key,
			Workouts: cnt,
			Active:   active,
		})
	}

	// 2. 计算当前连续训练天数（若今日尚未训练但昨日有训练，连续记录仍保持）
	todayKey := today.Format("2006-01-02")
	yesterday := today.AddDate(0, 0, -1)
	yesterdayKey := yesterday.Format("2006-01-02")

	var cursor time.Time
	if dateCounts[todayKey] > 0 {
		cursor = today
	} else if dateCounts[yesterdayKey] > 0 {
		cursor = yesterday
	}
	if !cursor.IsZero() {
		for {
			if dateCounts[cursor.Format("2006-01-02")] > 0 {
				summary.CurrentStreak++
				cursor = cursor.AddDate(0, 0, -1)
			} else {
				break
			}
		}
	}

	// 3. 计算历史最长连续训练天数
	activeDays := make([]time.Time, 0, len(dateCounts))
	for k, cnt := range dateCounts {
		if cnt <= 0 {
			continue
		}
		if t, err := time.ParseInLocation("2006-01-02", k, now.Location()); err == nil {
			activeDays = append(activeDays, t)
		}
	}
	sort.Slice(activeDays, func(i, j int) bool {
		return activeDays[i].Before(activeDays[j])
	})

	run := 0
	for i, d := range activeDays {
		if i == 0 {
			run = 1
		} else {
			prev := activeDays[i-1]
			if d.Equal(prev.AddDate(0, 0, 1)) {
				run++
			} else if !d.Equal(prev) {
				run = 1
			}
		}
		if run > summary.LongestStreak {
			summary.LongestStreak = run
		}
	}

	return summary
}

// ComputeWeeklyStreak 计算连续达成每周训练目标（weeklyGoal）的周数。
// 若本周已达标则计入本周并向前连续累加；若本周尚未结束且暂未达标，则从上周起向前统计，避免合理休息日打断连胜。
func ComputeWeeklyStreak(dateCounts map[string]int, weeklyGoal int, now time.Time) int {
	goal := EffectiveWeeklyGoal(weeklyGoal)
	monday, _ := WeekBounds(now)

	weekTotal := func(weekStart time.Time) int {
		sum := 0
		for i := 0; i < 7; i++ {
			sum += dateCounts[weekStart.AddDate(0, 0, i).Format("2006-01-02")]
		}
		return sum
	}

	streak := 0
	cursor := monday
	if weekTotal(cursor) >= goal {
		streak++
		cursor = cursor.AddDate(0, 0, -7)
	} else {
		cursor = monday.AddDate(0, 0, -7)
	}

	for i := 0; i < 104; i++ {
		if weekTotal(cursor) >= goal {
			streak++
			cursor = cursor.AddDate(0, 0, -7)
		} else {
			break
		}
	}
	return streak
}

// ComputeMuscleVolumeDistribution 计算肌群有效容量与组数分布（排除热身组）
func ComputeMuscleVolumeDistribution(workouts []model.Workout) (stats []model.MuscleVolumeStat, totalVolume float64, totalSets int) {
	byCat := make(map[string]*model.MuscleVolumeStat)

	for _, w := range workouts {
		cat := strings.TrimSpace(w.Exercise.Category)
		if cat == "" {
			cat = "其他"
		}
		entry, ok := byCat[cat]
		if !ok {
			entry = &model.MuscleVolumeStat{Category: cat}
			byCat[cat] = entry
		}

		sets := ParseWorkoutSets(w)
		vol, _ := ComputeSetsVolume(sets)
		effSets := 0
		for _, s := range sets {
			if s.Reps <= 0 || s.Weight < 0 {
				continue
			}
			if NormalizeSetType(s.SetType) == "warmup" {
				continue
			}
			effSets++
		}
		// 若全为热身组，则按原始组数兜底记录会话，但不虚增有效容量
		entry.Volume += vol
		entry.Sets += effSets
		entry.Sessions++

		totalVolume += vol
		totalSets += effSets
	}

	totalVolume = math.Round(totalVolume*10) / 10
	stats = make([]model.MuscleVolumeStat, 0, len(byCat))
	for _, entry := range byCat {
		entry.Volume = math.Round(entry.Volume*10) / 10
		if totalVolume > 0 {
			entry.Percentage = math.Round((entry.Volume/totalVolume)*1000) / 10
		} else if totalSets > 0 {
			entry.Percentage = math.Round((float64(entry.Sets)/float64(totalSets))*1000) / 10
		}
		stats = append(stats, *entry)
	}

	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Volume != stats[j].Volume {
			return stats[i].Volume > stats[j].Volume
		}
		if stats[i].Sets != stats[j].Sets {
			return stats[i].Sets > stats[j].Sets
		}
		return stats[i].Category < stats[j].Category
	})

	return stats, totalVolume, totalSets
}

// ComputeTrainedExercises 汇总用户训练过的动作清单（按训练频次和最近日期排序）
func ComputeTrainedExercises(workouts []model.Workout) []model.TrainedExerciseOption {
	type agg struct {
		opt      model.TrainedExerciseOption
		lastDate time.Time
	}
	byID := make(map[uint]*agg)

	for _, w := range workouts {
		if w.ExerciseID == 0 {
			continue
		}
		item, ok := byID[w.ExerciseID]
		if !ok {
			name := strings.TrimSpace(w.Exercise.Name)
			if name == "" {
				name = "未命名动作"
			}
			item = &agg{
				opt: model.TrainedExerciseOption{
					ExerciseID: w.ExerciseID,
					Name:       name,
					Category:   strings.TrimSpace(w.Exercise.Category),
				},
			}
			byID[w.ExerciseID] = item
		}
		item.opt.Sessions++
		if w.WorkoutDate.After(item.lastDate) {
			item.lastDate = w.WorkoutDate
		}
		for _, s := range ParseWorkoutSets(w) {
			if s.Reps <= 0 || s.Weight < 0 || NormalizeSetType(s.SetType) == "warmup" {
				continue
			}
			if s.Weight > item.opt.MaxWeight {
				item.opt.MaxWeight = s.Weight
			}
			if rm := Estimate1RM(s.Weight, s.Reps); rm > item.opt.Estimated1RM {
				item.opt.Estimated1RM = rm
			}
		}
	}

	list := make([]*agg, 0, len(byID))
	for _, a := range byID {
		list = append(list, a)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].opt.Sessions != list[j].opt.Sessions {
			return list[i].opt.Sessions > list[j].opt.Sessions
		}
		if !list[i].lastDate.Equal(list[j].lastDate) {
			return list[i].lastDate.After(list[j].lastDate)
		}
		return list[i].opt.ExerciseID < list[j].opt.ExerciseID
	})

	result := make([]model.TrainedExerciseOption, 0, len(list))
	for _, a := range list {
		result = append(result, a.opt)
	}
	return result
}

// ComputeExerciseProgression 根据单动作的历史训练记录构建按天聚合的重量与预估 1RM 进步序列
func ComputeExerciseProgression(exerciseID uint, exerciseName, category, period string, workouts []model.Workout) model.ExerciseProgressResponse {
	resp := model.ExerciseProgressResponse{
		ExerciseID:    exerciseID,
		ExerciseName:  exerciseName,
		Category:      category,
		Period:        period,
		TotalSessions: len(workouts),
		Points:        []model.ExerciseProgressPoint{},
	}
	if len(workouts) == 0 {
		return resp
	}

	byDay := make(map[string]*model.ExerciseProgressPoint)
	for _, w := range workouts {
		if resp.ExerciseName == "" && w.Exercise.Name != "" {
			resp.ExerciseName = w.Exercise.Name
		}
		if resp.Category == "" && w.Exercise.Category != "" {
			resp.Category = w.Exercise.Category
		}

		day := w.WorkoutDate.Format("2006-01-02")
		pt, ok := byDay[day]
		if !ok {
			pt = &model.ExerciseProgressPoint{Date: day}
			byDay[day] = pt
		}

		sets := ParseWorkoutSets(w)
		working := make([]model.SetItem, 0, len(sets))
		for _, s := range sets {
			if s.Reps <= 0 || s.Weight < 0 {
				continue
			}
			if NormalizeSetType(s.SetType) != "warmup" {
				working = append(working, s)
			}
		}
		// 若全为热身组，则兜底取原始组，避免当日掉点
		effective := working
		if len(effective) == 0 {
			effective = sets
		}

		for _, s := range effective {
			if s.Reps <= 0 || s.Weight < 0 {
				continue
			}
			pt.Sets++
			pt.Volume += s.Weight * float64(s.Reps)
			if s.Weight > pt.MaxWeight || (s.Weight == pt.MaxWeight && s.Reps > pt.BestReps) {
				pt.MaxWeight = s.Weight
				pt.BestReps = s.Reps
			}
			if rm := Estimate1RM(s.Weight, s.Reps); rm > pt.Estimated1RM {
				pt.Estimated1RM = rm
			}
		}
	}

	days := make([]string, 0, len(byDay))
	for d := range byDay {
		days = append(days, d)
	}
	sort.Strings(days)

	for _, d := range days {
		pt := byDay[d]
		pt.Volume = math.Round(pt.Volume*10) / 10
		pt.MaxWeight = math.Round(pt.MaxWeight*10) / 10
		pt.Estimated1RM = math.Round(pt.Estimated1RM*10) / 10
		resp.Points = append(resp.Points, *pt)

		if pt.Estimated1RM > resp.Best1RM {
			resp.Best1RM = pt.Estimated1RM
		}
		if pt.MaxWeight > resp.BestWeight {
			resp.BestWeight = pt.MaxWeight
		}
	}

	if n := len(resp.Points); n > 0 {
		first := resp.Points[0]
		last := resp.Points[n-1]
		resp.Current1RM = last.Estimated1RM
		if n >= 2 {
			resp.Delta1RM = math.Round((last.Estimated1RM-first.Estimated1RM)*10) / 10
			resp.DeltaWeight = math.Round((last.MaxWeight-first.MaxWeight)*10) / 10
		}
	}

	return resp
}

// ComputeBodyMeasurementTrend 按日期聚合身体围度与体脂率趋势（过滤掉无任何围度/体脂数据的纯体重记录）
func ComputeBodyMeasurementTrend(records []model.WeightRecord) []model.BodyMeasurementPoint {
	byDay := make(map[string]*model.BodyMeasurementPoint)
	for _, r := range records {
		if r.BodyFat <= 0 && r.Waist <= 0 && r.Chest <= 0 && r.Arm <= 0 && r.Hip <= 0 && r.Thigh <= 0 {
			continue
		}
		day := r.RecordDate.Format("2006-01-02")
		pt, ok := byDay[day]
		if !ok {
			pt = &model.BodyMeasurementPoint{Day: day}
			byDay[day] = pt
		}
		// 同一天若多次记录，按时间升序以最新非零值覆盖
		if r.BodyFat > 0 {
			pt.BodyFat = round1(r.BodyFat)
		}
		if r.Waist > 0 {
			pt.Waist = round1(r.Waist)
		}
		if r.Chest > 0 {
			pt.Chest = round1(r.Chest)
		}
		if r.Arm > 0 {
			pt.Arm = round1(r.Arm)
		}
		if r.Hip > 0 {
			pt.Hip = round1(r.Hip)
		}
		if r.Thigh > 0 {
			pt.Thigh = round1(r.Thigh)
		}
	}

	days := make([]string, 0, len(byDay))
	for d := range byDay {
		days = append(days, d)
	}
	sort.Strings(days)

	points := make([]model.BodyMeasurementPoint, 0, len(days))
	for _, d := range days {
		points = append(points, *byDay[d])
	}
	return points
}

// WeekBounds 计算给定时间所在自然周（周一 00:00 至周日 23:59:59）的起止日期
func WeekBounds(now time.Time) (monday time.Time, sunday time.Time) {
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	monday = today.AddDate(0, 0, -(weekday - 1))
	sunday = monday.AddDate(0, 0, 6)
	return monday, sunday
}

// ComputeWeeklyReport 计算本周与上周对比的健身周报汇总
func ComputeWeeklyReport(
	now time.Time,
	weeklyGoal int,
	workouts []model.Workout,
	diets []model.DietRecord,
	weights []model.WeightRecord,
	water []model.WaterRecord,
) model.WeeklyReportResponse {
	monday, sunday := WeekBounds(now)
	prevMonday := monday.AddDate(0, 0, -7)
	nextMonday := monday.AddDate(0, 0, 7)

	resp := model.WeeklyReportResponse{
		WeekStart:  monday.Format("2006-01-02"),
		WeekEnd:    sunday.Format("2006-01-02"),
		WeeklyGoal: EffectiveWeeklyGoal(weeklyGoal),
	}

	var thisWorkouts, prevWorkouts []model.Workout
	thisSessionDur := make(map[string]int)
	for _, w := range workouts {
		d := time.Date(w.WorkoutDate.Year(), w.WorkoutDate.Month(), w.WorkoutDate.Day(), 0, 0, 0, 0, now.Location())
		if !d.Before(monday) && d.Before(nextMonday) {
			thisWorkouts = append(thisWorkouts, w)
			sKey := WorkoutSessionKey(w)
			if w.DurationSeconds > thisSessionDur[sKey] {
				thisSessionDur[sKey] = w.DurationSeconds
			}
		} else if !d.Before(prevMonday) && d.Before(monday) {
			prevWorkouts = append(prevWorkouts, w)
		}
	}

	resp.Sessions, _, _ = ComputeSessionStats(thisWorkouts, now)
	resp.PrevSessions, _, _ = ComputeSessionStats(prevWorkouts, now)

	muscleDist, thisVol, thisSets := ComputeMuscleVolumeDistribution(thisWorkouts)
	_, prevVol, _ := ComputeMuscleVolumeDistribution(prevWorkouts)
	resp.TotalVolume = thisVol
	resp.PrevVolume = prevVol
	resp.TotalSets = thisSets
	if len(muscleDist) > 0 {
		resp.TopMuscle = muscleDist[0].Category
	}
	if prevVol > 0 {
		resp.VolumeChangePct = math.Round(((thisVol-prevVol)/prevVol)*1000) / 10
	}
	for _, dur := range thisSessionDur {
		resp.TotalDurationSeconds += dur
	}

	// 本周饮食热量按日汇总
	dietByDay := make(map[string]float64)
	for _, dr := range diets {
		d := time.Date(dr.RecordDate.Year(), dr.RecordDate.Month(), dr.RecordDate.Day(), 0, 0, 0, 0, now.Location())
		if !d.Before(monday) && d.Before(nextMonday) {
			dietByDay[d.Format("2006-01-02")] += dr.TotalCalories
		}
	}
	resp.DietDays = len(dietByDay)
	if resp.DietDays > 0 {
		sumCal := 0.0
		for _, c := range dietByDay {
			sumCal += c
		}
		resp.AvgCalories = math.Round(sumCal / float64(resp.DietDays))
	}

	// 本周饮水打卡天数
	waterDaysSet := make(map[string]struct{})
	for _, wr := range water {
		if wr.AmountML <= 0 || len(wr.RecordDate) < 10 {
			continue
		}
		if wr.RecordDate[:10] >= resp.WeekStart && wr.RecordDate[:10] <= resp.WeekEnd {
			waterDaysSet[wr.RecordDate[:10]] = struct{}{}
		}
	}
	resp.WaterDays = len(waterDaysSet)

	// 本周最新体重 & 与上周最新体重对比
	var thisLatest, prevLatest *model.WeightRecord
	for i := range weights {
		w := weights[i]
		d := time.Date(w.RecordDate.Year(), w.RecordDate.Month(), w.RecordDate.Day(), 0, 0, 0, 0, now.Location())
		if !d.Before(monday) && d.Before(nextMonday) {
			if thisLatest == nil || w.RecordDate.After(thisLatest.RecordDate) {
				cp := w
				thisLatest = &cp
			}
		} else if !d.Before(prevMonday) && d.Before(monday) {
			if prevLatest == nil || w.RecordDate.After(prevLatest.RecordDate) {
				cp := w
				prevLatest = &cp
			}
		}
	}
	if thisLatest != nil {
		resp.LatestWeight = round1(thisLatest.Weight)
		if prevLatest != nil {
			resp.WeightChange = round1(thisLatest.Weight - prevLatest.Weight)
		}
	}

	return resp
}
