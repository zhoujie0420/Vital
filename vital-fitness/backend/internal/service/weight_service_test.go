package service

import (
	"testing"

	"vital-fitness/backend/internal/model"
)

func TestComputeBMI(t *testing.T) {
	tests := []struct {
		name   string
		weight float64
		height float64
		want   float64
	}{
		{"normal adult", 70, 175, 22.9},
		{"lean adult", 55, 170, 19.0},
		{"zero height returns 0", 70, 0, 0},
		{"negative weight returns 0", -10, 175, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ComputeBMI(tc.weight, tc.height); got != tc.want {
				t.Fatalf("ComputeBMI(%v, %v) = %v, want %v", tc.weight, tc.height, got, tc.want)
			}
		})
	}
}

func TestSanitizeBodyMeasurements(t *testing.T) {
	t.Run("accepts valid measurements and rounds to 1 decimal", func(t *testing.T) {
		req := &model.CreateWeightRequest{
			Weight:  72.34,
			BodyFat: 16.46,
			Waist:   79.84,
			Chest:   98.25,
			Arm:     36.56,
			Hip:     95.12,
			Thigh:   56.78,
			Note:    "  晨起空腹  ",
		}
		if err := SanitizeBodyMeasurements(req); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if req.BodyFat != 16.5 || req.Waist != 79.8 || req.Arm != 36.6 || req.Note != "晨起空腹" {
			t.Fatalf("unexpected sanitized values: %+v", req)
		}
	})

	t.Run("rejects out-of-range body fat", func(t *testing.T) {
		req := &model.CreateWeightRequest{Weight: 70, BodyFat: 85}
		if err := SanitizeBodyMeasurements(req); err == nil {
			t.Fatal("expected error for body fat > 70")
		}
	})

	t.Run("rejects out-of-range waist", func(t *testing.T) {
		req := &model.CreateWeightRequest{Weight: 70, Waist: 10}
		if err := SanitizeBodyMeasurements(req); err == nil {
			t.Fatal("expected error for waist < 30")
		}
	})
}
