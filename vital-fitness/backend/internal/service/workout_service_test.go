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
