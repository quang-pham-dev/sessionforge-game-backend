package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sessionforge/internal/go/identity"
)

func TestAuthEndpointsRegisterAndLogin(t *testing.T) {
	service := identity.NewService(identity.NewMemoryRepository(), identity.NewPasswordHasher())
	server := NewServer(service, identity.NewTokenManager("test-secret-012345678901234567890123", "sessionforge", "sessionforge-client", time.Hour))

	register := request(t, server.Handler(), http.MethodPost, "/api/v1/auth/register", `{"email":"player@example.com","password":"correct-horse-battery"}`, "")
	if register.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d: %s", register.Code, http.StatusCreated, register.Body.String())
	}

	login := request(t, server.Handler(), http.MethodPost, "/api/v1/auth/login", `{"email":"player@example.com","password":"correct-horse-battery"}`, "")
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d: %s", login.Code, http.StatusOK, login.Body.String())
	}
	var response authResponse
	if err := json.Unmarshal(login.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if response.AccessToken == "" || response.PlayerID == "" {
		t.Fatalf("login response missing token or player id: %+v", response)
	}
}

func TestAuthenticatedHandlerPropagatesPlayerAndRequestIDs(t *testing.T) {
	service := identity.NewService(identity.NewMemoryRepository(), identity.NewPasswordHasher())
	manager := identity.NewTokenManager("test-secret-012345678901234567890123", "sessionforge", "sessionforge-client", time.Hour)
	player, err := service.Register(context.Background(), "player@example.com", "correct-horse-battery")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	token, err := manager.Issue(player, time.Now())
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	server := NewServer(service, manager)
	requestID := "req-test-123"
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-ID", requestID)
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("me status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if recorder.Header().Get("X-Request-ID") != requestID {
		t.Fatalf("response request id = %q, want %q", recorder.Header().Get("X-Request-ID"), requestID)
	}
	if !strings.Contains(recorder.Body.String(), player.ID) {
		t.Fatalf("me response does not contain player id: %s", recorder.Body.String())
	}
}

func TestAuthEndpointsUseGenericInvalidCredentialError(t *testing.T) {
	service := identity.NewService(identity.NewMemoryRepository(), identity.NewPasswordHasher())
	server := NewServer(service, identity.NewTokenManager("test-secret-012345678901234567890123", "sessionforge", "sessionforge-client", time.Hour))

	response := request(t, server.Handler(), http.MethodPost, "/api/v1/auth/login", `{"email":"unknown@example.com","password":"correct-horse-battery"}`, "")
	if response.Code != http.StatusUnauthorized || strings.Contains(strings.ToLower(response.Body.String()), "unknown") {
		t.Fatalf("invalid login response leaks account details: status=%d body=%s", response.Code, response.Body.String())
	}
}

func request(t *testing.T, handler http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}
