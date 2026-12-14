package service

import (
	"testing"
	"time"
)

func TestNormalizeWaterDate(t *testing.T) {
	if got := normalizeWaterDate("2026-12-14"); got != "2026-12-14" {
		t.Fatalf("plain date: got %q, want 2026-12-14", got)
	}
	if got := normalizeWaterDate("2026-12-14T08:30:00Z"); got != "2026-12-14" {
		t.Fatalf("iso timestamp: got %q, want 2026-12-14", got)
	}
	today := time.Now().Format("2006-01-02")
	if got := normalizeWaterDate(""); got != today {
		t.Fatalf("empty date: got %q, want %q", got, today)
	}
	if got := normalizeWaterDate("2026"); got != today {
		t.Fatalf("short invalid date: got %q, want %q", got, today)
	}
}
