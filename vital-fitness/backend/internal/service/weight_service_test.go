package service

import "testing"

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
