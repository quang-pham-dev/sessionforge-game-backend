package identity

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	ErrDuplicateEmail     = errors.New("duplicate email")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidInput       = errors.New("invalid input")
	ErrExpiredToken       = errors.New("expired token")
	ErrInvalidToken       = errors.New("invalid token")
	ErrRevokedToken       = errors.New("revoked token")
	ErrRevocationStore    = errors.New("revocation store unavailable")
)

type Identity struct {
	ID           string    `json:"player_id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type Repository interface {
	Create(ctx context.Context, email, passwordHash string) (Identity, error)
	FindByEmail(ctx context.Context, email string) (Identity, error)
}

type Service struct {
	repository Repository
	hasher     PasswordHasher
}

func NewService(repository Repository, hasher PasswordHasher) *Service {
	return &Service{repository: repository, hasher: hasher}
}

func (s *Service) Register(ctx context.Context, email, password string) (Identity, error) {
	email = normalizeEmail(email)
	if !validEmail(email) || len(password) < 8 || len(password) > 128 {
		return Identity{}, ErrInvalidInput
	}
	if _, err := s.repository.FindByEmail(ctx, email); err == nil {
		return Identity{}, ErrDuplicateEmail
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return Identity{}, fmt.Errorf("hash password: %w", err)
	}
	return s.repository.Create(ctx, email, hash)
}

func (s *Service) Login(ctx context.Context, email, password string) (Identity, error) {
	identity, err := s.repository.FindByEmail(ctx, normalizeEmail(email))
	if err != nil || !s.hasher.Compare(identity.PasswordHash, password) {
		return Identity{}, ErrInvalidCredentials
	}
	return identity, nil
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func validEmail(email string) bool {
	parts := strings.Split(email, "@")
	return len(parts) == 2 && parts[0] != "" && parts[1] != "" && !strings.ContainsAny(email, " \t\r\n")
}

type PasswordHasher struct {
	Iterations int
}

func NewPasswordHasher() PasswordHasher { return PasswordHasher{Iterations: 120_000} }

func (h PasswordHasher) Hash(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	iterations := h.Iterations
	if iterations < 1 {
		iterations = 120_000
	}
	derived := pbkdf2SHA256([]byte(password), salt, iterations, 32)
	return fmt.Sprintf("sf-pbkdf2-sha256$%d$%s$%s", iterations, encode(salt), encode(derived)), nil
}

func (h PasswordHasher) Compare(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "sf-pbkdf2-sha256" {
		return false
	}
	var iterations int
	if _, err := fmt.Sscanf(parts[1], "%d", &iterations); err != nil || iterations < 1 {
		return false
	}
	salt, err1 := base64.RawURLEncoding.DecodeString(parts[2])
	expected, err2 := base64.RawURLEncoding.DecodeString(parts[3])
	if err1 != nil || err2 != nil {
		return false
	}
	actual := pbkdf2SHA256([]byte(password), salt, iterations, len(expected))
	return hmac.Equal(actual, expected)
}

func pbkdf2SHA256(password, salt []byte, iterations, keyLength int) []byte {
	result := make([]byte, 0, keyLength)
	for block := uint32(1); len(result) < keyLength; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < iterations; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		result = append(result, t...)
	}
	return result[:keyLength]
}

func encode(value []byte) string { return base64.RawURLEncoding.EncodeToString(value) }

type memoryRepository struct {
	mu      sync.RWMutex
	byEmail map[string]Identity
}

func NewMemoryRepository() Repository { return &memoryRepository{byEmail: make(map[string]Identity)} }

func (r *memoryRepository) Create(_ context.Context, email, passwordHash string) (Identity, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byEmail[email]; exists {
		return Identity{}, ErrDuplicateEmail
	}
	identity := Identity{ID: newID(), Email: email, PasswordHash: passwordHash, Role: "player", CreatedAt: time.Now().UTC()}
	r.byEmail[email] = identity
	return identity, nil
}

func (r *memoryRepository) FindByEmail(_ context.Context, email string) (Identity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	identity, exists := r.byEmail[email]
	if !exists {
		return Identity{}, ErrInvalidCredentials
	}
	return identity, nil
}

func newID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("player-%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%s-%s-%s-%s-%s", hex.EncodeToString(bytes[0:4]), hex.EncodeToString(bytes[4:6]), hex.EncodeToString(bytes[6:8]), hex.EncodeToString(bytes[8:10]), hex.EncodeToString(bytes[10:16]))
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository { return &PostgresRepository{db: db} }

func (r *PostgresRepository) Create(ctx context.Context, email, passwordHash string) (Identity, error) {
	var identity Identity
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO player_identities (player_id, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING player_id, email, password_hash, role, created_at`, newID(), email, passwordHash).
		Scan(&identity.ID, &identity.Email, &identity.PasswordHash, &identity.Role, &identity.CreatedAt)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return Identity{}, ErrDuplicateEmail
		}
		return Identity{}, err
	}
	return identity, nil
}

func (r *PostgresRepository) FindByEmail(ctx context.Context, email string) (Identity, error) {
	var identity Identity
	err := r.db.QueryRowContext(ctx, `
		SELECT player_id, email, password_hash, role, created_at
		FROM player_identities
		WHERE LOWER(email) = LOWER($1)`, email).
		Scan(&identity.ID, &identity.Email, &identity.PasswordHash, &identity.Role, &identity.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Identity{}, ErrInvalidCredentials
	}
	return identity, err
}

type TokenClaims struct {
	ID        string `json:"jti"`
	Subject   string `json:"sub"`
	Role      string `json:"role"`
	Issuer    string `json:"iss"`
	Audience  string `json:"aud"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

type TokenManager struct {
	secret   []byte
	issuer   string
	audience string
	ttl      time.Duration
	revoked  RevocationStore
}

func NewTokenManager(secret, issuer, audience string, ttl time.Duration) *TokenManager {
	return NewTokenManagerWithRevocationStore(secret, issuer, audience, ttl, NewMemoryRevocationStore())
}

func NewTokenManagerWithRevocationStore(secret, issuer, audience string, ttl time.Duration, revoked RevocationStore) *TokenManager {
	if revoked == nil {
		revoked = NewMemoryRevocationStore()
	}
	return &TokenManager{secret: []byte(secret), issuer: issuer, audience: audience, ttl: ttl, revoked: revoked}
}

func (m *TokenManager) Issue(identity Identity, now time.Time) (string, error) {
	if len(m.secret) < 32 {
		return "", errors.New("token secret must be at least 32 bytes")
	}
	now = now.UTC()
	claims := TokenClaims{ID: newID(), Subject: identity.ID, Role: identity.Role, Issuer: m.issuer, Audience: m.audience, IssuedAt: now.Unix(), ExpiresAt: now.Add(m.ttl).Unix()}
	header := encodeJSON(map[string]string{"alg": "HS256", "typ": "JWT"})
	payload := encodeJSON(claims)
	signingInput := header + "." + payload
	return signingInput + "." + m.sign(signingInput), nil
}

func (m *TokenManager) Parse(token string, now time.Time) (TokenClaims, error) {
	return m.ParseContext(context.Background(), token, now)
}

func (m *TokenManager) ParseContext(ctx context.Context, token string, now time.Time) (TokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || !hmac.Equal([]byte(parts[2]), []byte(m.sign(parts[0]+"."+parts[1]))) {
		return TokenClaims{}, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return TokenClaims{}, ErrInvalidToken
	}
	var claims TokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil || claims.ID == "" || claims.Subject == "" || claims.Issuer != m.issuer || claims.Audience != m.audience {
		return TokenClaims{}, ErrInvalidToken
	}
	if now.Unix() >= claims.ExpiresAt {
		return TokenClaims{}, ErrExpiredToken
	}
	revoked, err := m.revoked.IsRevoked(ctx, claims.ID, now)
	if err != nil {
		return TokenClaims{}, ErrRevocationStore
	}
	if revoked {
		return TokenClaims{}, ErrRevokedToken
	}
	return claims, nil
}

func (m *TokenManager) Revoke(token string, now time.Time) error {
	return m.RevokeContext(context.Background(), token, now)
}

func (m *TokenManager) RevokeContext(ctx context.Context, token string, now time.Time) error {
	claims, err := m.ParseContext(ctx, token, now)
	if err != nil {
		return err
	}
	return m.revoked.Revoke(ctx, claims.ID, time.Unix(claims.ExpiresAt, 0))
}

func (m *TokenManager) sign(input string) string {
	hash := hmac.New(sha256.New, m.secret)
	hash.Write([]byte(input))
	return encode(hash.Sum(nil))
}

func encodeJSON(value any) string {
	data, _ := json.Marshal(value)
	return encode(data)
}
