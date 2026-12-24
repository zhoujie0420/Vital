package service

import (
	"testing"
	"time"
)

func TestComputeCohortRetention(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

	users := []CohortUserRecord{
		// 1. Mature (35 days old), activated within 48h AND retained in W4 (day 23)
		{
			UserID:   1,
			SignupAt: now.Add(-35 * 24 * time.Hour),
			Events: []time.Time{
				now.Add(-35*24*time.Hour + 6*time.Hour),
				now.Add(-12 * 24 * time.Hour), // day 23
			},
		},
		// 2. Mature (30 days old), NOT activated within 48h, NOT retained in W4
		{
			UserID:   2,
			SignupAt: now.Add(-30 * 24 * time.Hour),
			Events:   []time.Time{now.Add(-25 * 24 * time.Hour)}, // day 5
		},
		// 3. Immature for W4 (10 days old), mature for 48h and activated
		{
			UserID:   3,
			SignupAt: now.Add(-10 * 24 * time.Hour),
			Events:   []time.Time{now.Add(-10*24*time.Hour + 2*time.Hour)},
		},
		// 4. Brand new (5 hours old) -> excluded from both mature denominators
		{
			UserID:   4,
			SignupAt: now.Add(-5 * time.Hour),
			Events:   nil,
		},
	}

	rep := ComputeCohortRetention(users, now)
	if rep.TotalSignups != 4 {
		t.Fatalf("expected 4 total signups, got %d", rep.TotalSignups)
	}
	if rep.Mature48hSignups != 3 || rep.Activated48h != 2 || rep.ActivationRatePct != 66.7 {
		t.Fatalf("unexpected 48h activation metrics: %+v", rep)
	}
	if rep.MatureW4Signups != 2 || rep.RetainedW4 != 1 || rep.W4RetentionPct != 50.0 {
		t.Fatalf("unexpected W4 retention metrics: %+v", rep)
	}
}
