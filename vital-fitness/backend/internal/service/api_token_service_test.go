package service

import (
	"strings"
	"testing"
)

func TestGenerateAndHashAPIToken(t *testing.T) {
	t1, err := GenerateRawAPIToken()
	if err != nil {
		t.Fatalf("expected token generation success, got %v", err)
	}
	t2, err := GenerateRawAPIToken()
	if err != nil {
		t.Fatalf("expected second token generation success, got %v", err)
	}

	if !strings.HasPrefix(t1, APITokenPrefix) {
		t.Fatalf("expected prefix %q, got %q", APITokenPrefix, t1)
	}
	if len(t1) != len(APITokenPrefix)+64 {
		t.Fatalf("expected length %d, got %d", len(APITokenPrefix)+64, len(t1))
	}
	if t1 == t2 {
		t.Fatalf("expected unique random tokens")
	}

	h1 := HashAPIToken(t1)
	if len(h1) != 64 {
		t.Fatalf("expected 64-char sha256 hex digest, got %d", len(h1))
	}
	if h1 != HashAPIToken("  "+t1+"\n") {
		t.Fatalf("expected hash to trim whitespace consistently")
	}
	if h1 == HashAPIToken(t2) {
		t.Fatalf("different tokens must produce different hashes")
	}

	prefix := BuildTokenDisplayPrefix(t1)
	if !strings.HasPrefix(prefix, APITokenPrefix) || !strings.HasSuffix(prefix, "...") {
		t.Fatalf("unexpected display prefix %q", prefix)
	}
	if len(prefix) >= len(t1) {
		t.Fatalf("display prefix must mask raw token")
	}
}

func TestNormalizeTokenName(t *testing.T) {
	if got := normalizeTokenName("   "); got != "MCP 客户端" {
		t.Fatalf("expected default name, got %q", got)
	}
	if got := normalizeTokenName("  Claude Desktop  "); got != "Claude Desktop" {
		t.Fatalf("expected trimmed name, got %q", got)
	}
	longName := strings.Repeat("训", 80)
	if got := len([]rune(normalizeTokenName(longName))); got != 60 {
		t.Fatalf("expected truncated rune length 60, got %d", got)
	}
}
