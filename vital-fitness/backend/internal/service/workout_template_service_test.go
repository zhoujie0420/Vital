package service

import (
	"testing"

	"vital-fitness/backend/internal/model"
)

func TestNormalizeTemplateExercises(t *testing.T) {
	t.Run("normalizes defaults and drops invalid zero id", func(t *testing.T) {
		items := []model.TemplateExerciseItem{
			{ExerciseID: 0, ExerciseName: "invalid"},
			{ExerciseID: 1, ExerciseName: " 杠铃卧推 ", Category: "胸部", DefaultSets: 0, RestTime: 0},
			{ExerciseID: 2, ExerciseName: "上斜哑铃卧推", DefaultSets: 4, RestTime: 120},
		}
		cleaned, raw, err := NormalizeTemplateExercises(items)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cleaned) != 2 {
			t.Fatalf("len: got %d, want 2", len(cleaned))
		}
		if cleaned[0].ExerciseName != "杠铃卧推" || cleaned[0].DefaultSets != 3 || cleaned[0].RestTime != 90 {
			t.Fatalf("unexpected normalized first item: %+v", cleaned[0])
		}
		if cleaned[1].DefaultSets != 4 || cleaned[1].RestTime != 120 {
			t.Fatalf("unexpected second item: %+v", cleaned[1])
		}
		if raw == "" {
			t.Fatalf("expected non-empty JSON")
		}
	})

	t.Run("empty valid list fails", func(t *testing.T) {
		_, _, err := NormalizeTemplateExercises([]model.TemplateExerciseItem{{ExerciseID: 0}})
		if err == nil {
			t.Fatalf("expected error for empty valid exercises")
		}
	})
}

func TestWorkoutTemplateToDTO(t *testing.T) {
	tpl := model.WorkoutTemplate{
		ID:            7,
		Name:          "推日模板",
		Description:   "胸肩三头",
		ExercisesJSON: `[{"exercise_id":1,"exercise_name":"杠铃卧推","default_sets":4,"rest_time":90}]`,
		UseCount:      3,
	}
	dto := WorkoutTemplateToDTO(tpl)
	if dto.ID != 7 || dto.Name != "推日模板" || len(dto.Exercises) != 1 || dto.Exercises[0].ExerciseName != "杠铃卧推" {
		t.Fatalf("unexpected DTO: %+v", dto)
	}
}
