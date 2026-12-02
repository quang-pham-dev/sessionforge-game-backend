package identity

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestServiceRejectsDuplicateRegistration(t *testing.T) {
	service := NewService(NewMemoryRepository(), NewPasswordHasher())

	if _, err := service.Register(context.Background(), "Player@Example.com", "correct-horse-battery"); err != nil {
		t.Fatalf("first registration: %v", err)
	}
	if _, err := service.Register(context.Background(), "player@example.com", "correct-horse-battery"); err != ErrDuplicateEmail {
		t.Fatalf("duplicate registration error = %v, want %v", err, ErrDuplicateEmail)
	}
}

func TestServiceDoesNotRevealInvalidCredentials(t *testing.T) {
	service := NewService(NewMemoryRepository(), NewPasswordHasher())
	if _, err := service.Register(context.Background(), "player@example.com", "correct-horse-battery"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	for _, tc := range []struct {
		name     string
		email    string
		password string
	}{
		{name: "unknown email", email: "unknown@example.com", password: "correct-horse-battery"},
		{name: "wrong password", email: "player@example.com", password: "wrong-password"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := service.Login(context.Background(), tc.email, tc.password); err != ErrInvalidCredentials {
				t.Fatalf("login error = %v, want %v", err, ErrInvalidCredentials)
			}
		})
	}
}

func TestTokenManagerRejectsExpiredTokens(t *testing.T) {
	manager := NewTokenManager("test-secret-012345678901234567890123", "sessionforge", "sessionforge-client", 10*time.Millisecond)
	token, err := manager.Issue(Identity{ID: "player-1", Role: "player"}, time.Now())
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	time.Sleep(20 * time.Millisecond)
	if _, err := manager.Parse(token, time.Now()); err != ErrExpiredToken {
		t.Fatalf("parse error = %v, want %v", err, ErrExpiredToken)
	}
}

func TestTokenManagerRevokesTokens(t *testing.T) {
	manager := NewTokenManager("test-secret-012345678901234567890123", "sessionforge", "sessionforge-client", time.Hour)
	now := time.Now()
	token, err := manager.Issue(Identity{ID: "player-1", Role: "player"}, now)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	if _, err := manager.Parse(token, now); err != nil {
		t.Fatalf("parse before revoke: %v", err)
	}
	if err := manager.Revoke(token, now); err != nil {
		t.Fatalf("revoke token: %v", err)
	}
	if _, err := manager.Parse(token, now); err != ErrRevokedToken {
		t.Fatalf("parse after revoke = %v, want %v", err, ErrRevokedToken)
	}
}

func TestTokenManagerRejectsMalformedIssuerAudienceAndSecret(t *testing.T) {
	now := time.Now()
	manager := NewTokenManager("test-secret-012345678901234567890123", "sessionforge", "sessionforge-client", time.Hour)
	issuerMismatch := NewTokenManager("test-secret-012345678901234567890123", "other-issuer", "sessionforge-client", time.Hour)
	token, err := issuerMismatch.Issue(Identity{ID: "player-1", Role: "player"}, now)
	if err != nil {
		t.Fatalf("issue issuer-mismatch token: %v", err)
	}
	if _, err := manager.Parse(token, now); err != ErrInvalidToken {
		t.Fatalf("issuer mismatch error = %v, want %v", err, ErrInvalidToken)
	}
	audienceMismatch := NewTokenManager("test-secret-012345678901234567890123", "sessionforge", "other-audience", time.Hour)
	token, err = audienceMismatch.Issue(Identity{ID: "player-1", Role: "player"}, now)
	if err != nil {
		t.Fatalf("issue audience-mismatch token: %v", err)
	}
	if _, err := manager.Parse(token, now); err != ErrInvalidToken {
		t.Fatalf("audience mismatch error = %v, want %v", err, ErrInvalidToken)
	}
	if _, err := manager.Parse("not-a-jwt", now); err != ErrInvalidToken {
		t.Fatalf("malformed token error = %v, want %v", err, ErrInvalidToken)
	}
	if _, err := NewTokenManager("short", "sessionforge", "sessionforge-client", time.Hour).Issue(Identity{ID: "player-1"}, now); err == nil {
		t.Fatal("short signing secret was accepted")
	}
}

func TestPasswordHashDoesNotContainPlaintext(t *testing.T) {
	hasher := NewPasswordHasher()
	password := "correct-horse-battery"
	hash, err := hasher.Hash(password)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if strings.Contains(hash, password) {
		t.Fatal("password hash contains plaintext password")
	}
	if !hasher.Compare(hash, password) || hasher.Compare(hash, "wrong-password") {
		t.Fatal("password comparison result is incorrect")
	}
}
