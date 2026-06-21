package auth

import (
	"testing"
	"time"

	"library-app/backend/internal/models"
)

func TestSignAndParseToken(t *testing.T) {
	t.Parallel()
	secret := []byte("test-secret")
	token, err := SignToken(secret, 42, models.RoleUser, time.Hour)
	if err != nil {
		t.Fatalf("SignToken: %v", err)
	}
	claims, err := ParseToken(secret, token)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.UserID != 42 || claims.Role != models.RoleUser {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestParseTokenInvalidSecret(t *testing.T) {
	t.Parallel()
	token, err := SignToken([]byte("a"), 1, models.RoleUser, time.Hour)
	if err != nil {
		t.Fatalf("SignToken: %v", err)
	}
	if _, err := ParseToken([]byte("b"), token); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseTokenMalformed(t *testing.T) {
	t.Parallel()
	if _, err := ParseToken([]byte("secret"), "bad"); err == nil {
		t.Fatal("expected error")
	}
}
