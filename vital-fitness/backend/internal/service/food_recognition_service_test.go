package service

import (
	"encoding/base64"
	"errors"
	"testing"
)

func TestValidateImageFormat(t *testing.T) {
	jpegBytes := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}
	pngBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A}
	gifBytes := []byte{0x47, 0x49, 0x46, 0x38, 0x39, 0x61}

	mime, err := validateImageFormat(base64.StdEncoding.EncodeToString(jpegBytes))
	if err != nil || mime != "image/jpeg" {
		t.Fatalf("expected image/jpeg, got (%q, %v)", mime, err)
	}

	mime, err = validateImageFormat(base64.StdEncoding.EncodeToString(pngBytes))
	if err != nil || mime != "image/png" {
		t.Fatalf("expected image/png, got (%q, %v)", mime, err)
	}

	_, err = validateImageFormat(base64.StdEncoding.EncodeToString(gifBytes))
	if !errors.Is(err, ErrInvalidImageFormat) {
		t.Fatalf("expected ErrInvalidImageFormat for GIF, got %v", err)
	}

	_, err = validateImageFormat("short")
	if !errors.Is(err, ErrInvalidBase64) {
		t.Fatalf("expected ErrInvalidBase64 for short string, got %v", err)
	}
}

func TestParseModelResponse(t *testing.T) {
	t.Run("markdown json block", func(t *testing.T) {
		raw := "```json\n{\"foods\":[{\"name\":\"鸡胸肉\",\"estimated_grams\":150,\"calories_per_100g\":133,\"protein_per_100g\":24.6,\"carbs_per_100g\":0.5,\"fat_per_100g\":3.2,\"confidence\":0.92}]}\n```"
		foods, err := parseModelResponse(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(foods) != 1 || foods[0].Name != "鸡胸肉" || foods[0].EstimatedGrams != 150 {
			t.Fatalf("unexpected foods: %+v", foods)
		}
	})

	t.Run("invalid text returns ErrParseFailure", func(t *testing.T) {
		_, err := parseModelResponse("not valid json at all")
		if !errors.Is(err, ErrParseFailure) {
			t.Fatalf("expected ErrParseFailure, got %v", err)
		}
	})
}
