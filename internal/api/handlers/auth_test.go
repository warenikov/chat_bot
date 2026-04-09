package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/warenikov/chat_bot/internal/api/dto"
	"github.com/warenikov/chat_bot/internal/api/handlers"
	"github.com/warenikov/chat_bot/internal/config"
	"github.com/warenikov/chat_bot/internal/domain"
	repomocks "github.com/warenikov/chat_bot/internal/repository/mocks"
	"github.com/warenikov/chat_bot/internal/service"
)

func newAuthService(t *testing.T) (service.AuthService, *repomocks.StaffRepository, *repomocks.TenantRepository) {
	t.Helper()
	staffRepo := &repomocks.StaffRepository{}
	tenantRepo := &repomocks.TenantRepository{}
	cfg := config.JWTConfig{
		Secret:          "test-secret-32byteslong!!!!!!!",
		AccessTokenTTL:  3600000000000,
		RefreshTokenTTL: 720 * 3600000000000,
	}
	svc := service.NewAuthService(staffRepo, tenantRepo, cfg)
	return svc, staffRepo, tenantRepo
}

func mustBcrypt(password string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		panic(err)
	}
	return string(hash)
}

func TestAuthHandler_Login_Success(t *testing.T) {
	svc, staffRepo, _ := newAuthService(t)

	staffRepo.On("GetByEmail", mock.Anything, "owner@example.com").
		Return(&domain.StaffUser{
			Email:        "owner@example.com",
			PasswordHash: mustBcrypt("password123"),
			Role:         domain.RoleOwner,
			IsActive:     true,
		}, nil)

	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(dto.LoginRequest{Email: "owner@example.com", Password: "password123"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp dto.TokenPair
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	svc, staffRepo, _ := newAuthService(t)

	staffRepo.On("GetByEmail", mock.Anything, "owner@example.com").
		Return(nil, domain.ErrNotFound)

	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(dto.LoginRequest{Email: "owner@example.com", Password: "wrong"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_Login_BadRequest(t *testing.T) {
	svc, _, _ := newAuthService(t)
	h := handlers.NewAuthHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{invalid json`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_Refresh_InvalidToken(t *testing.T) {
	svc, _, _ := newAuthService(t)
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(dto.RefreshRequest{RefreshToken: "not-a-valid-token"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Refresh(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
