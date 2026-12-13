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
