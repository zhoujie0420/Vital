package service

import (
	"testing"
	"time"

	"vital-fitness/backend/internal/model"
)

func TestComputeWorkoutStreak(t *testing.T) {
	loc := time.Local
	now := time.Date(2026, 12, 15, 14, 0, 0, 0, loc)

	t.Run("active streak ending today with earlier longer streak", func(t *testing.T) {
		dates := map[string]int{
			"2026-12-15": 2,
			"2026-12-14": 1,
			"2026-12-13": 1,
			// gap on Dec 12
			"2026-12-10": 1,
			"2026-12-09": 1,
			"2026-12-08": 1,
			"2026-12-07": 1,
			"2026-12-06": 1,
		}
		res := ComputeWorkoutStreak(dates, now)
		if res.CurrentStreak != 3 {
			t.Fatalf("expected current_streak=3, got %d", res.CurrentStreak)
		}
		if res.LongestStreak != 5 {
			t.Fatalf("expected longest_streak=5, got %d", res.LongestStreak)
		}
		if res.ActiveDays30 != 8 {
			t.Fatalf("expected active_days_30=8, got %d", res.ActiveDays30)
		}
		if len(res.Recent30Days) != 30 {
			t.Fatalf("expected 30 days in heatmap, got %d", len(res.Recent30Days))
		}
		if res.Recent30Days[29].Date != "2026-12-15" || !res.Recent30Days[29].Active || res.Recent30Days[29].Workouts != 2 {
			t.Fatalf("unexpected last day entry: %+v", res.Recent30Days[29])
		}
		if res.Recent30Days[0].Date != "2026-11-16" {
			t.Fatalf("expected first day 2026-11-16, got %s", res.Recent30Days[0].Date)
		}
	})

	t.Run("streak stays alive when worked out yesterday but not yet today", func(t *testing.T) {
		dates := map[string]int{
			"2026-12-14": 1,
			"2026-12-13": 1,
		}
		res := ComputeWorkoutStreak(dates, now)
		if res.CurrentStreak != 2 {
			t.Fatalf("expected current_streak=2, got %d", res.CurrentStreak)
		}
		if res.LongestStreak != 2 {
			t.Fatalf("expected longest_streak=2, got %d", res.LongestStreak)
		}
	})

	t.Run("streak resets when last workout was 2 days ago", func(t *testing.T) {
		dates := map[string]int{
			"2026-12-13": 1,
			"2026-12-12": 1,
		}
		res := ComputeWorkoutStreak(dates, now)
		if res.CurrentStreak != 0 {
			t.Fatalf("expected current_streak=0, got %d", res.CurrentStreak)
		}
		if res.LongestStreak != 2 {
			t.Fatalf("expected longest_streak=2, got %d", res.LongestStreak)
		}
	})
}

func TestComputeMuscleVolumeDistribution(t *testing.T) {
	workouts := []model.Workout{
		{
			ExerciseID: 1,
			Exercise:   model.Exercise{Name: "杠铃卧推", Category: "胸"},
			SetDetails: `[{"weight":40,"reps":10,"set_type":"warmup"},{"weight":80,"reps":10,"set_type":"normal"},{"weight":80,"reps":8,"set_type":"failure"}]`,
		},
		{
			ExerciseID: 2,
			Exercise:   model.Exercise{Name: "深蹲", Category: "腿"},
			SetDetails: `[{"weight":100,"reps":10},{"weight":100,"reps":10}]`,
		},
		{
			ExerciseID: 3,
			Exercise:   model.Exercise{Name: "自定义动作", Category: ""},
			Weight:     20,
			Sets:       2,
			Reps:       10,
		},
	}

	dist, totalVol, totalSets := ComputeMuscleVolumeDistribution(workouts)
	// 腿: 2000 (2 sets), 胸: 80*10 + 80*8 = 1440 (2 sets, warmup excluded), 其他: 20*10*2 = 400 (2 sets)
	if totalVol != 3840 {
		t.Fatalf("expected totalVol=3840, got %.1f", totalVol)
	}
	if totalSets != 6 {
		t.Fatalf("expected totalSets=6, got %d", totalSets)
	}
	if len(dist) != 3 {
		t.Fatalf("expected 3 categories, got %d", len(dist))
	}
	if dist[0].Category != "腿" || dist[0].Volume != 2000 || dist[0].Sets != 2 {
		t.Fatalf("unexpected top category: %+v", dist[0])
	}
	if dist[1].Category != "胸" || dist[1].Volume != 1440 || dist[1].Sets != 2 {
		t.Fatalf("unexpected second category (warmup should be excluded): %+v", dist[1])
	}
	if dist[2].Category != "其他" || dist[2].Volume != 400 {
		t.Fatalf("unexpected fallback category: %+v", dist[2])
	}
}

func TestComputeExerciseProgressionAndTrainedExercises(t *testing.T) {
	d1 := time.Date(2026, 11, 20, 10, 0, 0, 0, time.Local)
	d2 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	d3 := time.Date(2026, 12, 10, 18, 0, 0, 0, time.Local)

	workouts := []model.Workout{
		{
			ExerciseID:  1,
			Exercise:    model.Exercise{Name: "杠铃卧推", Category: "胸"},
			WorkoutDate: d1,
			SetDetails:  `[{"weight":40,"reps":10,"set_type":"warmup"},{"weight":60,"reps":10}]`,
		},
		{
			ExerciseID:  1,
			Exercise:    model.Exercise{Name: "杠铃卧推", Category: "胸"},
			WorkoutDate: d2,
			SetDetails:  `[{"weight":70,"reps":8},{"weight":75,"reps":6}]`,
		},
		{
			// 同一天第二条记录，应按天聚合取最高 1RM 与累加容量
			ExerciseID:  1,
			Exercise:    model.Exercise{Name: "杠铃卧推", Category: "胸"},
			WorkoutDate: d2.Add(2 * time.Hour),
			SetDetails:  `[{"weight":80,"reps":5}]`,
		},
		{
			ExerciseID:  1,
			Exercise:    model.Exercise{Name: "杠铃卧推", Category: "胸"},
			WorkoutDate: d3,
			SetDetails:  `[{"weight":80,"reps":8}]`,
		},
	}

	prog := ComputeExerciseProgression(1, "杠铃卧推", "胸", "quarter", workouts)
	if len(prog.Points) != 3 {
		t.Fatalf("expected 3 daily points, got %d", len(prog.Points))
	}
	// d1: 60*(1+10/30)=80.0
	if prog.Points[0].Estimated1RM != 80.0 || prog.Points[0].MaxWeight != 60 {
		t.Fatalf("unexpected d1 point: %+v", prog.Points[0])
	}
	// d2: max(70*1.2667=88.7, 75*1.2=90, 80*1.1667=93.3) = 93.3, volume = 560+450+400 = 1410
	if prog.Points[1].Estimated1RM != 93.3 || prog.Points[1].Volume != 1410 || prog.Points[1].Sets != 3 {
		t.Fatalf("unexpected merged d2 point: %+v", prog.Points[1])
	}
	// d3: 80*(1+8/30)=101.3
	if prog.Points[2].Estimated1RM != 101.3 || prog.Best1RM != 101.3 || prog.Current1RM != 101.3 {
		t.Fatalf("unexpected d3 point/summary: %+v", prog)
	}
	if prog.Delta1RM != 21.3 || prog.DeltaWeight != 20 {
		t.Fatalf("expected delta1RM=21.3 deltaWeight=20, got %.1f / %.1f", prog.Delta1RM, prog.DeltaWeight)
	}

	trained := ComputeTrainedExercises(workouts)
	if len(trained) != 1 || trained[0].Sessions != 4 || trained[0].Estimated1RM != 101.3 {
		t.Fatalf("unexpected trained exercises: %+v", trained)
	}
}

func TestComputeBodyMeasurementTrend(t *testing.T) {
	d1 := time.Date(2026, 12, 1, 8, 0, 0, 0, time.Local)
	d2 := time.Date(2026, 12, 5, 8, 0, 0, 0, time.Local)
	d3 := time.Date(2026, 12, 10, 8, 0, 0, 0, time.Local)

	records := []model.WeightRecord{
		{RecordDate: d1, Weight: 72.0, BodyFat: 18.2, Waist: 82.0},
		{RecordDate: d2, Weight: 71.5}, // 纯体重记录，应跳过
		{RecordDate: d3, Weight: 71.0, BodyFat: 17.4, Waist: 80.5, Arm: 36.2},
	}

	pts := ComputeBodyMeasurementTrend(records)
	if len(pts) != 2 {
		t.Fatalf("expected 2 measurement points, got %d", len(pts))
	}
	if pts[0].Day != "2026-12-01" || pts[0].BodyFat != 18.2 || pts[0].Waist != 82.0 {
		t.Fatalf("unexpected first point: %+v", pts[0])
	}
	if pts[1].Day != "2026-12-10" || pts[1].BodyFat != 17.4 || pts[1].Arm != 36.2 {
		t.Fatalf("unexpected second point: %+v", pts[1])
	}
}

func TestComputeSessionStats(t *testing.T) {
	loc := time.Local
	now := time.Date(2026, 12, 15, 18, 0, 0, 0, loc)
	workouts := []model.Workout{
		// 同一 session 下的 2 个动作 -> 计 1 场
		{ID: 1, WorkoutDate: now, SessionID: "sess_today_am"},
		{ID: 2, WorkoutDate: now, SessionID: "sess_today_am"},
		// 同一天晚上的第二场 -> 计第 2 场
		{ID: 3, WorkoutDate: now, SessionID: "sess_today_pm"},
		// 昨天无 session_id 的两条旧记录 -> 按日合并为 1 场
		{ID: 4, WorkoutDate: now.AddDate(0, 0, -1), SessionID: ""},
		{ID: 5, WorkoutDate: now.AddDate(0, 0, -1), SessionID: ""},
	}
	total, todayCnt, byDay := ComputeSessionStats(workouts, now)
	if total != 3 {
		t.Fatalf("expected total=3 sessions, got %d", total)
	}
	if todayCnt != 2 {
		t.Fatalf("expected today=2 sessions, got %d", todayCnt)
	}
	if byDay["2026-12-15"] != 2 || byDay["2026-12-14"] != 1 {
		t.Fatalf("unexpected byDay session map: %+v", byDay)
	}
}

func TestComputeWeeklyReport(t *testing.T) {
	loc := time.Local
	// 2026-12-15 是周二，本周周一为 2026-12-14，周日为 2026-12-20
	now := time.Date(2026, 12, 15, 16, 0, 0, 0, loc)
	workouts := []model.Workout{
		{
			ID: 1, SessionID: "s_prev", WorkoutDate: time.Date(2026, 12, 10, 10, 0, 0, 0, loc),
			Exercise:   model.Exercise{Name: "卧推", Category: "胸部"},
			SetDetails: `[{"weight":60,"reps":10}]`, DurationSeconds: 1800,
		},
		{
			ID: 2, SessionID: "s_this_1", WorkoutDate: time.Date(2026, 12, 14, 10, 0, 0, 0, loc),
			Exercise:   model.Exercise{Name: "卧推", Category: "胸部"},
			SetDetails: `[{"weight":60,"reps":10},{"weight":60,"reps":10}]`, DurationSeconds: 2400,
		},
	}
	diets := []model.DietRecord{
		{RecordDate: time.Date(2026, 12, 14, 12, 0, 0, 0, loc), TotalCalories: 1800},
		{RecordDate: time.Date(2026, 12, 15, 12, 0, 0, 0, loc), TotalCalories: 2000},
	}
	weights := []model.WeightRecord{
		{RecordDate: time.Date(2026, 12, 10, 8, 0, 0, 0, loc), Weight: 71.0},
		{RecordDate: time.Date(2026, 12, 15, 8, 0, 0, 0, loc), Weight: 70.2},
	}
	water := []model.WaterRecord{
		{RecordDate: "2026-12-15", AmountML: 500},
	}

	rep := ComputeWeeklyReport(now, 4, workouts, diets, weights, water)
	if rep.WeekStart != "2026-12-14" || rep.WeekEnd != "2026-12-20" {
		t.Fatalf("unexpected week bounds: %s ~ %s", rep.WeekStart, rep.WeekEnd)
	}
	if rep.Sessions != 1 || rep.PrevSessions != 1 || rep.TotalVolume != 1200 || rep.VolumeChangePct != 100 {
		t.Fatalf("unexpected weekly volume/sessions: %+v", rep)
	}
	if rep.TopMuscle != "胸部" || rep.AvgCalories != 1900 || rep.DietDays != 2 || rep.WaterDays != 1 || rep.WeightChange != -0.8 {
		t.Fatalf("unexpected weekly metrics: %+v", rep)
	}
}

func TestComputeWeeklyStreak(t *testing.T) {
	loc := time.Local
	// Wednesday 2026-12-23 (Monday is 2026-12-21)
	now := time.Date(2026, 12, 23, 18, 0, 0, 0, loc)

	// Last 2 completed weeks met goal=3, current week has only 1 session so far (mid-week rest shouldn't break streak)
	dateCounts := map[string]int{
		"2026-12-21": 1, // current week (1/3)
		"2026-12-14": 1, "2026-12-16": 1, "2026-12-18": 1, // prev week 1 (3/3)
		"2026-12-07": 1, "2026-12-09": 1, "2026-12-11": 1, // prev week 2 (3/3)
		"2026-12-01": 1, // prev week 3 (1/3 -> stops)
	}
	if got := ComputeWeeklyStreak(dateCounts, 3, now); got != 2 {
		t.Fatalf("expected 2 consecutive completed weeks, got %d", got)
	}

	// Once current week hits goal=3, streak increments to 3
	dateCounts["2026-12-22"] = 1
	dateCounts["2026-12-23"] = 1
	if got := ComputeWeeklyStreak(dateCounts, 3, now); got != 3 {
		t.Fatalf("expected 3 consecutive completed weeks, got %d", got)
	}
}
