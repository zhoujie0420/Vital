package service

import (
	"errors"
	"testing"
)

func TestValidateRegisterInput(t *testing.T) {
	if err := ValidateRegisterInput("ab", "123456"); !errors.Is(err, ErrInvalidUsername) {
		t.Fatalf("expected ErrInvalidUsername, got %v", err)
	}
	if err := ValidateRegisterInput("alice", "12345"); !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("expected ErrInvalidPassword, got %v", err)
	}
	if err := ValidateRegisterInput("alice", "secret123"); err != nil {
		t.Fatalf("expected valid input, got %v", err)
	}
}

func TestHashAndVerifyPassword(t *testing.T) {
	hashed, err := HashPassword("myStrongPass99")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if hashed == "myStrongPass99" {
		t.Fatalf("password must not be stored in plaintext")
	}
	if !VerifyPassword(hashed, "myStrongPass99") {
		t.Fatalf("expected password verification to succeed")
	}
	if VerifyPassword(hashed, "wrongPass") {
		t.Fatalf("expected wrong password verification to fail")
	}
	if VerifyPassword("", "myStrongPass99") {
		t.Fatalf("expected empty hash to fail")
	}
}

func TestEffectiveGoals(t *testing.T) {
	if got := EffectiveWeeklyGoal(0); got != 4 {
		t.Fatalf("expected default weekly goal 4, got %d", got)
	}
	if got := EffectiveWeeklyGoal(5); got != 5 {
		t.Fatalf("expected custom weekly goal 5, got %d", got)
	}
	if got := EffectiveWaterGoal(2500, 70); got != 2500 {
		t.Fatalf("expected custom water goal 2500, got %d", got)
	}
	if got := EffectiveWaterGoal(0, 70); got != 2450 {
		t.Fatalf("expected weight-based water goal 2450 for 70kg, got %d", got)
	}
	if got := EffectiveWaterGoal(0, 0); got != 2000 {
		t.Fatalf("expected default water goal 2000, got %d", got)
	}
}
