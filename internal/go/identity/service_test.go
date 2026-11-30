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
