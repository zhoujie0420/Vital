package service

import (
	"testing"

	"vital-fitness/backend/internal/model"
)

func TestBuildRuleBasedWeeklyCoach(t *testing.T) {
	report := &model.WeeklyReportResponse{
		WeekStart:       "2026-12-14",
		WeekEnd:         "2026-12-20",
		Sessions:        4,
		PrevSessions:    3,
		WeeklyGoal:      4,
		TotalVolume:     18500,
		PrevVolume:      15000,
		VolumeChangePct: 23.3,
		TotalSets:       62,
		TopMuscle:       "胸部",
		AvgCalories:     2150,
		DietDays:        5,
		WaterDays:       6,
		LatestWeight:    71.2,
		WeightChange:    -0.5,
	}

	res := BuildRuleBasedWeeklyCoach(report)
	if res.Source != "smart" {
		t.Fatalf("expected source smart, got %q", res.Source)
	}
	if res.Summary == "" {
		t.Fatalf("expected non-empty summary")
	}
	if len(res.Highlights) < 2 {
		t.Fatalf("expected >= 2 highlights, got %v", res.Highlights)
	}
	if len(res.NextWeekTips) != 3 {
		t.Fatalf("expected 3 tips, got %d", len(res.NextWeekTips))
	}
}

func TestParseCoachJSONWithMarkdownFence(t *testing.T) {
	raw := "```json\n{\"summary\":\"本周表现很棒\",\"highlights\":[\"达成目标\"],\"next_week_tips\":[\"下周加重量\"]}\n```"
	parsed, err := parseCoachJSON(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.Summary != "本周表现很棒" || len(parsed.NextWeekTips) != 1 {
		t.Fatalf("unexpected parsed: %+v", parsed)
	}
}

func TestSanitizeMealComboItems(t *testing.T) {
	items := []model.MealComboItem{
		{Name: " 鸡胸肉 ", Grams: 150, Calories: 199.5, Protein: 36.9, Carbs: 0.8, Fat: 4.8},
		{Name: "", Grams: 100, Calories: 100},
		{Name: "燕麦片", Grams: 0, Calories: 100},
	}
	valid, cal, pro, carbs, fat, err := SanitizeMealComboItems(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(valid) != 1 || valid[0].Name != "鸡胸肉" {
		t.Fatalf("unexpected valid items: %+v", valid)
	}
	if cal != 199.5 || pro != 36.9 || carbs != 0.8 || fat != 4.8 {
		t.Fatalf("unexpected macros: cal=%v pro=%v carbs=%v fat=%v", cal, pro, carbs, fat)
	}
}
