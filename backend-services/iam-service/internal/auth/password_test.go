package auth

import (
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashAndVerifyPassword(t *testing.T) {
	if _, err := HashPassword(""); !errors.Is(err, ErrEmptyPassword) {
		t.Fatalf("expected ErrEmptyPassword, got %v", err)
	}

	hash, err := HashPassword("s3cr3t-p@ss")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if !IsBcryptHash(hash) {
		t.Fatalf("expected bcrypt hash prefix, got %q", hash)
	}

	ok, needsRehash := VerifyPassword(hash, "s3cr3t-p@ss")
	if !ok || needsRehash {
		t.Errorf("valid bcrypt verify: ok=%v needsRehash=%v", ok, needsRehash)
	}

	ok, needsRehash = VerifyPassword(hash, "wrong")
	if ok || needsRehash {
		t.Errorf("wrong bcrypt verify: ok=%v needsRehash=%v", ok, needsRehash)
	}
}

func TestVerifyPassword_LegacyAndEdgeCases(t *testing.T) {
	// Empty stored (OAuth accounts) must never match
	if ok, _ := VerifyPassword("", "anything"); ok {
		t.Error("empty stored password must never match")
	}
	if ok, _ := VerifyPassword("stored", ""); ok {
		t.Error("empty input password must never match")
	}

	// Legacy plaintext matches and requests rehash
	ok, needsRehash := VerifyPassword("legacy-plain", "legacy-plain")
	if !ok || !needsRehash {
		t.Errorf("legacy plaintext: ok=%v needsRehash=%v, want true/true", ok, needsRehash)
	}

	// Lower cost bcrypt triggers rehash
	lowCostHash, err := bcrypt.GenerateFromPassword([]byte("upgrade-me"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("generate low cost: %v", err)
	}
	ok, needsRehash = VerifyPassword(string(lowCostHash), "upgrade-me")
	if !ok || !needsRehash {
		t.Errorf("low-cost bcrypt: ok=%v needsRehash=%v, want true/true", ok, needsRehash)
	}
}
