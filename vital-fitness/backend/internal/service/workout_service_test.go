package service

import (
	"testing"

	"vital-fitness/backend/internal/model"
)

func TestSummarizeSets(t *testing.T) {
	t.Run("weighted multi-set summarizes max weight and count", func(t *testing.T) {
		sets := []model.SetItem{
			{Weight: 60, Reps: 10},
			{Weight: 70, Reps: 8},
			{Weight: 70, Reps: 9},
		}
		maxW, totalSets, bestReps, encoded, err := SummarizeSets(sets)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if maxW != 70 || totalSets != 3 || bestReps != 9 {
			t.Fatalf("got (%v, %v, %v), want (70, 3, 9)", maxW, totalSets, bestReps)
		}
		if encoded == "" {
			t.Fatalf("expected non-empty encoded JSON")
		}
	})

	t.Run("bodyweight sets with zero weight are valid", func(t *testing.T) {
		sets := []model.SetItem{
			{Weight: 0, Reps: 15},
			{Weight: 0, Reps: 12},
		}
		maxW, totalSets, bestReps, _, err := SummarizeSets(sets)
		if err != nil {
			t.Fatalf("expected bodyweight sets to succeed, got: %v", err)
		}
		if maxW != 0 || totalSets != 2 || bestReps != 15 {
			t.Fatalf("got (%v, %v, %v), want (0, 2, 15)", maxW, totalSets, bestReps)
		}
	})

	t.Run("empty or invalid sets fail", func(t *testing.T) {
		_, _, _, _, err := SummarizeSets([]model.SetItem{{Weight: -5, Reps: 10}, {Weight: 20, Reps: 0}})
		if err == nil {
			t.Fatalf("expected error for invalid sets")
		}
	})
}

func TestEstimate1RM(t *testing.T) {
	if got := Estimate1RM(100, 1); got != 100 {
		t.Fatalf("1 rep 1RM: got %v, want 100", got)
	}
	if got := Estimate1RM(60, 10); got != 80 {
		t.Fatalf("60x10 1RM: got %v, want 80", got)
	}
	if got := Estimate1RM(0, 15); got != 0 {
		t.Fatalf("bodyweight 1RM: got %v, want 0", got)
	}
}

func TestComputeExerciseHistory(t *testing.T) {
	workouts := []model.Workout{
		{
			ID:         2,
			ExerciseID: 1,
			Weight:     75,
			Sets:       2,
			Reps:       6,
			SetDetails: `[{"weight":60,"reps":10},{"weight":75,"reps":6}]`,
		},
		{
			ID:         1,
			ExerciseID: 1,
			Weight:     80,
			Sets:       3,
			Reps:       5,
		},
	}

	hist := ComputeExerciseHistory(1, workouts)
	if hist.TotalSessions != 2 {
		t.Fatalf("TotalSessions: got %d, want 2", hist.TotalSessions)
	}
	if len(hist.LastSets) != 2 || hist.LastSets[1].Weight != 75 {
		t.Fatalf("unexpected LastSets: %+v", hist.LastSets)
	}
	if hist.MaxWeight != 80 {
		t.Fatalf("MaxWeight: got %v, want 80", hist.MaxWeight)
	}
	if hist.MaxReps != 10 {
		t.Fatalf("MaxReps: got %d, want 10", hist.MaxReps)
	}
	// 80 * (1 + 5/30) = 93.333... -> 93.3
	if hist.Estimated1RM != 93.3 {
		t.Fatalf("Estimated1RM: got %v, want 93.3", hist.Estimated1RM)
	}
}

func TestComputeSetsVolume(t *testing.T) {
	sets := []model.SetItem{
		{Weight: 40, Reps: 12, SetType: "warmup"}, // 热身组不计入有效容量
		{Weight: 60, Reps: 10},
		{Weight: 72.5, Reps: 8, SetType: "failure"},
		{Weight: 0, Reps: 12},
		{Weight: -5, Reps: 5},
		{Weight: 50, Reps: 0},
	}
	vol, reps := ComputeSetsVolume(sets)
	if vol != 1180 {
		t.Fatalf("volume: got %v, want 1180", vol)
	}
	if reps != 30 {
		t.Fatalf("totalReps: got %d, want 30", reps)
	}
}

func TestNormalizeSetType(t *testing.T) {
	if got := NormalizeSetType("WARMUP"); got != "warmup" {
		t.Fatalf("got %q, want warmup", got)
	}
	if got := NormalizeSetType("dropset"); got != "dropset" {
		t.Fatalf("got %q, want dropset", got)
	}
	if got := NormalizeSetType("failure"); got != "failure" {
		t.Fatalf("got %q, want failure", got)
	}
	if got := NormalizeSetType("normal"); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestDetectNewPR(t *testing.T) {
	t.Run("first session always counts as PR", func(t *testing.T) {
		isPR, w, r, rm := DetectNewPR(&model.ExerciseHistoryResponse{TotalSessions: 0}, []model.SetItem{
			{Weight: 60, Reps: 10},
		})
		if !isPR || w != 60 || r != 10 || rm != 80 {
			t.Fatalf("got (%v, %v, %v, %v), want (true, 60, 10, 80)", isPR, w, r, rm)
		}
	})

	t.Run("higher estimated 1RM triggers PR even with lighter weight", func(t *testing.T) {
		prev := &model.ExerciseHistoryResponse{
			TotalSessions: 3,
			MaxWeight:     80,
			MaxReps:       8,
			Estimated1RM:  93.3,
		}
		// 75 * (1 + 10/30) = 100 > 93.3
		isPR, w, r, rm := DetectNewPR(prev, []model.SetItem{{Weight: 75, Reps: 10}})
		if !isPR || w != 75 || r != 10 || rm != 100 {
			t.Fatalf("got (%v, %v, %v, %v), want (true, 75, 10, 100)", isPR, w, r, rm)
		}
	})

	t.Run("below previous PR does not trigger PR", func(t *testing.T) {
		prev := &model.ExerciseHistoryResponse{
			TotalSessions: 3,
			MaxWeight:     80,
			MaxReps:       10,
			Estimated1RM:  106.7,
		}
		isPR, _, _, _ := DetectNewPR(prev, []model.SetItem{{Weight: 70, Reps: 8}})
		if isPR {
			t.Fatalf("expected isPR=false")
		}
	})

	t.Run("bodyweight exercise compares max reps", func(t *testing.T) {
		prev := &model.ExerciseHistoryResponse{
			TotalSessions: 2,
			MaxWeight:     0,
			MaxReps:       15,
		}
		isPR, w, r, rm := DetectNewPR(prev, []model.SetItem{{Weight: 0, Reps: 18}, {Weight: 0, Reps: 14}})
		if !isPR || w != 0 || r != 18 || rm != 0 {
			t.Fatalf("got (%v, %v, %v, %v), want (true, 0, 18, 0)", isPR, w, r, rm)
		}
		isPR2, _, _, _ := DetectNewPR(prev, []model.SetItem{{Weight: 0, Reps: 12}})
		if isPR2 {
			t.Fatalf("expected bodyweight lower reps to return isPR=false")
		}
	})
}
