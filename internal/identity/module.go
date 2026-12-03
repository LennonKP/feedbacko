package identity

import (
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Tenant struct {
	CanWrite bool   `json:"canWrite"`
	ID       string `json:"id"`
	Name     string `json:"nome"`
	Role     string `json:"role"`
}

type User struct {
	ID       string `json:"id"`
	TenantID string `json:"-"`
	Name     string `json:"nome"`
	Email    string `json:"email"`
}

type Session struct {
	User   User   `json:"usuario"`
	Tenant Tenant `json:"espaco"`
}

type Claims struct {
	UserID   string `json:"sub"`
	TenantID string `json:"tenant"`
	Expires  int64  `json:"exp"`
	Role     string `json:"-"`
}

var (
	ErrAccountNotFound    = errors.New("conta não encontrada")
	ErrInvalidCredentials = errors.New("credenciais inválidas")
)

// Account is the authentication record loaded through the persistence seam.
// PasswordHash never crosses the HTTP interface.
type Account struct {
	User         User
	Tenant       Tenant
	PasswordHash string
}

// Repository is the output port used by the identity module. Production uses
// Postgres; tests use the in-memory adapter.
type Repository interface {
	AccountByEmail(ctx context.Context, email string) (Account, error)
	AccountByMembership(ctx context.Context, userID, tenantID string) (Account, error)
}

type Module struct {
	secret     []byte
	repository Repository
}

func New(secret string, repository Repository) *Module {
	if repository == nil {
		panic("repositório de identidade é obrigatório")
	}
	return &Module{secret: []byte(secret), repository: repository}
}

func (m *Module) Login(ctx context.Context, email, password string) (Session, string, error) {
	account, err := m.repository.AccountByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, ErrAccountNotFound) || (err == nil && !PasswordMatches(account.PasswordHash, password)) {
		return Session{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, "", fmt.Errorf("consultar conta: %w", err)
	}
	return m.ForMembership(ctx, account.User.ID, account.Tenant.ID)
}

// ForMembership verifies membership before issuing a session for the selected space.
func (m *Module) ForMembership(ctx context.Context, userID, tenantID string) (Session, string, error) {
	account, err := m.repository.AccountByMembership(ctx, userID, tenantID)
	if err != nil {
		return Session{}, "", err
	}
	token, err := m.sign(Claims{UserID: account.User.ID, TenantID: account.Tenant.ID, Expires: time.Now().Add(12 * time.Hour).Unix()})
	return Session{User: account.User, Tenant: account.Tenant}, token, err
}

func (m *Module) Session(ctx context.Context, token string) (Session, error) {
	claims, err := m.Verify(token)
	if err != nil {
		return Session{}, err
	}
	account, err := m.repository.AccountByMembership(ctx, claims.UserID, claims.TenantID)
	if errors.Is(err, ErrAccountNotFound) {
		return Session{}, errors.New("usuário não encontrado")
	}
	if err != nil {
		return Session{}, fmt.Errorf("consultar sessão: %w", err)
	}
	return Session{User: account.User, Tenant: account.Tenant}, nil
}

func (m *Module) Verify(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, errors.New("token inválido")
	}
	headerPayload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Claims{}, errors.New("token inválido")
	}
	var header struct {
		Algorithm string `json:"alg"`
		Type      string `json:"typ"`
	}
	if json.Unmarshal(headerPayload, &header) != nil || header.Algorithm != "HS256" || header.Type != "JWT" {
		return Claims{}, errors.New("tipo de token inválido")
	}
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, mac.Sum(nil)) {
		return Claims{}, errors.New("assinatura inválida")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, errors.New("token inválido")
	}
	var claims Claims
	if json.Unmarshal(payload, &claims) != nil || claims.Expires < time.Now().Unix() {
		return Claims{}, errors.New("sessão expirada")
	}
	return claims, nil
}

func (m *Module) sign(claims Claims) (string, error) {
	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	unsigned := encode(header) + "." + encode(payload)
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(unsigned))
	return unsigned + "." + encode(mac.Sum(nil)), nil
}
func encode(value []byte) string { return base64.RawURLEncoding.EncodeToString(value) }
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("gerar salt: %w", err)
	}
	derived, err := pbkdf2.Key(sha256.New, password, salt, 210_000, 32)
	if err != nil {
		return "", fmt.Errorf("proteger senha: %w", err)
	}
	return encode(salt) + "." + encode(derived), nil
}
func PasswordMatches(encoded, password string) bool {
	parts := strings.Split(encoded, ".")
	if len(parts) != 2 {
		return false
	}
	salt, e1 := base64.RawURLEncoding.DecodeString(parts[0])
	expected, e2 := base64.RawURLEncoding.DecodeString(parts[1])
	if e1 != nil || e2 != nil {
		return false
	}
	derived, err := pbkdf2.Key(sha256.New, password, salt, 210_000, len(expected))
	return err == nil && hmac.Equal(derived, expected)
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
