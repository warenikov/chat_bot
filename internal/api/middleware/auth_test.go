package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	apimw "github.com/warenikov/chat_bot/internal/api/middleware"
	"github.com/warenikov/chat_bot/internal/config"
	"github.com/warenikov/chat_bot/internal/domain"
	repomocks "github.com/warenikov/chat_bot/internal/repository/mocks"
	"github.com/warenikov/chat_bot/internal/service"
)

const testSecret = "test-secret-32byteslong!!!!!!!"

func newAuthSvc(t *testing.T) service.AuthService {
	t.Helper()
	return service.NewAuthService(
		&repomocks.StaffRepository{},
		&repomocks.TenantRepository{},
		config.JWTConfig{Secret: testSecret, AccessTokenTTL: time.Hour, RefreshTokenTTL: 720 * time.Hour},
	)
}

func makeToken(t *testing.T, role domain.Role, tenantID uuid.UUID) string {
	t.Helper()
	claims := service.Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.New().String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		UserID:   uuid.New(),
		TenantID: tenantID,
		Role:     role,
		Email:    "test@example.com",
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return tok
}

func TestAuthenticate_ValidToken(t *testing.T) {
	svc := newAuthSvc(t)
	tenantID := uuid.New()
	tok := makeToken(t, domain.RoleOwner, tenantID)

	var capturedClaims *service.Claims
	handler := apimw.Authenticate(svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedClaims = apimw.ClaimsFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotNil(t, capturedClaims)
	assert.Equal(t, domain.RoleOwner, capturedClaims.Role)
}

func TestAuthenticate_MissingHeader(t *testing.T) {
	svc := newAuthSvc(t)

	handler := apimw.Authenticate(svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthenticate_InvalidToken(t *testing.T) {
	svc := newAuthSvc(t)

	handler := apimw.Authenticate(svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRequireRole_Allowed(t *testing.T) {
	svc := newAuthSvc(t)
	tenantID := uuid.New()
	tok := makeToken(t, domain.RoleOwner, tenantID)

	handler := apimw.Authenticate(svc)(
		apimw.RequireRole(domain.RoleOwner)(
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		),
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequireRole_Forbidden(t *testing.T) {
	svc := newAuthSvc(t)
	tok := makeToken(t, domain.RoleManager, uuid.New())

	handler := apimw.Authenticate(svc)(
		apimw.RequireRole(domain.RoleOwner)(
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		),
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

var _ = mock.Anything // silence unused import lint
