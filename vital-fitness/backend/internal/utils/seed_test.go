package utils

import "testing"

func TestDefaultSeedDataIntegrity(t *testing.T) {
	validExerciseCats := map[string]bool{
		"胸部": true, "背部": true, "腿部": true, "肩部": true, "手臂": true, "核心": true, "有氧": true,
	}
	exercises := DefaultExercises()
	if len(exercises) < 110 {
		t.Fatalf("expected at least 110 default exercises, got %d", len(exercises))
	}
	seenEx := map[string]bool{}
	for _, ex := range exercises {
		if ex.Name == "" {
			t.Fatalf("exercise has empty name")
		}
		if !validExerciseCats[ex.Category] {
			t.Fatalf("exercise %q has unexpected category %q", ex.Name, ex.Category)
		}
		if ex.Equipment == "" || ex.PrimaryMuscle == "" || ex.TutorialSteps == "" || ex.CommonMistakes == "" || ex.BreathingCue == "" {
			t.Fatalf("exercise %q missing tutorial metadata", ex.Name)
		}
		if seenEx[ex.Name] {
			t.Fatalf("duplicate default exercise: %q", ex.Name)
		}
		seenEx[ex.Name] = true
	}

	validFoodCats := map[string]bool{
		"主食": true, "肉类": true, "蔬菜": true, "水果": true, "奶制品": true, "饮品": true, "零食": true, "轻食外卖": true,
	}
	seenFood := map[string]bool{}
	foods := DefaultFoods()
	if len(foods) < 120 {
		t.Fatalf("expected at least 120 default foods, got %d", len(foods))
	}
	for _, f := range foods {
		if f.Name == "" {
			t.Fatalf("food has empty name")
		}
		if !validFoodCats[f.Category] {
			t.Fatalf("food %q has unexpected category %q", f.Name, f.Category)
		}
		if f.Calories < 0 || f.Protein < 0 || f.Carbs < 0 || f.Fat < 0 {
			t.Fatalf("food %q has negative nutrition values", f.Name)
		}
		if f.UserID != 0 || f.IsCustom {
			t.Fatalf("food %q must be a system food (user_id=0, is_custom=false)", f.Name)
		}
		if seenFood[f.Name] {
			t.Fatalf("duplicate default food: %q", f.Name)
		}
		seenFood[f.Name] = true
	}
}
