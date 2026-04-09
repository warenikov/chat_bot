package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/warenikov/chat_bot/internal/config"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository/mocks"
	"github.com/warenikov/chat_bot/internal/service"
	"golang.org/x/crypto/bcrypt"
)

func jwtConfig() config.JWTConfig {
	return config.JWTConfig{
		Secret:          "test-secret-key",
		AccessTokenTTL:  time.Hour,
		RefreshTokenTTL: 24 * time.Hour,
	}
}

func TestAuthService_RegisterOwner_Success(t *testing.T) {
	staffRepo := &mocks.StaffRepository{}
	tenantRepo := &mocks.TenantRepository{}
	ctx := context.Background()

	staffRepo.On("GetByEmail", ctx, "owner@test.com").Return(nil, domain.ErrNotFound)
	tenantRepo.On("Create", ctx, mockAnything).Return(nil)
	staffRepo.On("Create", ctx, mockAnything).Return(nil)

	svc := service.NewAuthService(staffRepo, tenantRepo, jwtConfig())

	staff, tenant, err := svc.RegisterOwner(ctx, service.RegisterOwnerRequest{
		Email:      "owner@test.com",
		Password:   "password123",
		TenantName: "Beer Shop",
		TenantSlug: "beer-shop",
	})

	require.NoError(t, err)
	assert.NotNil(t, staff)
	assert.NotNil(t, tenant)
	assert.Equal(t, domain.RoleOwner, staff.Role)
	assert.Equal(t, "Beer Shop", tenant.Name)
	staffRepo.AssertExpectations(t)
	tenantRepo.AssertExpectations(t)
}

func TestAuthService_RegisterOwner_EmailAlreadyExists(t *testing.T) {
	staffRepo := &mocks.StaffRepository{}
	tenantRepo := &mocks.TenantRepository{}
	ctx := context.Background()

	existing := &domain.StaffUser{ID: uuid.New(), Email: "owner@test.com"}
	staffRepo.On("GetByEmail", ctx, "owner@test.com").Return(existing, nil)

	svc := service.NewAuthService(staffRepo, tenantRepo, jwtConfig())

	_, _, err := svc.RegisterOwner(ctx, service.RegisterOwnerRequest{
		Email:      "owner@test.com",
		Password:   "password123",
		TenantName: "Beer Shop",
		TenantSlug: "beer-shop",
	})

	assert.ErrorIs(t, err, domain.ErrAlreadyExists)
	staffRepo.AssertExpectations(t)
}

func TestAuthService_Login_Success(t *testing.T) {
	staffRepo := &mocks.StaffRepository{}
	tenantRepo := &mocks.TenantRepository{}
	ctx := context.Background()

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	tenantID := uuid.New()
	staff := &domain.StaffUser{
		ID:           uuid.New(),
		TenantID:     tenantID,
		Email:        "owner@test.com",
		PasswordHash: string(hash),
		Role:         domain.RoleOwner,
		IsActive:     true,
	}

	staffRepo.On("GetByEmail", ctx, "owner@test.com").Return(staff, nil)

	svc := service.NewAuthService(staffRepo, tenantRepo, jwtConfig())
	pair, err := svc.Login(ctx, service.LoginRequest{
		Email:    "owner@test.com",
		Password: "password123",
	})

	require.NoError(t, err)
	assert.NotEmpty(t, pair.AccessToken)
	assert.NotEmpty(t, pair.RefreshToken)
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	staffRepo := &mocks.StaffRepository{}
	tenantRepo := &mocks.TenantRepository{}
	ctx := context.Background()

	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	staff := &domain.StaffUser{
		ID:           uuid.New(),
		Email:        "owner@test.com",
		PasswordHash: string(hash),
		IsActive:     true,
	}

	staffRepo.On("GetByEmail", ctx, "owner@test.com").Return(staff, nil)

	svc := service.NewAuthService(staffRepo, tenantRepo, jwtConfig())
	_, err := svc.Login(ctx, service.LoginRequest{
		Email:    "owner@test.com",
		Password: "wrong-password",
	})

	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestAuthService_Login_NotFound(t *testing.T) {
	staffRepo := &mocks.StaffRepository{}
	tenantRepo := &mocks.TenantRepository{}
	ctx := context.Background()

	staffRepo.On("GetByEmail", ctx, "nobody@test.com").Return(nil, domain.ErrNotFound)

	svc := service.NewAuthService(staffRepo, tenantRepo, jwtConfig())
	_, err := svc.Login(ctx, service.LoginRequest{Email: "nobody@test.com", Password: "x"})

	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestAuthService_Login_InactiveUser(t *testing.T) {
	staffRepo := &mocks.StaffRepository{}
	tenantRepo := &mocks.TenantRepository{}
	ctx := context.Background()

	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	staff := &domain.StaffUser{
		ID:           uuid.New(),
		Email:        "owner@test.com",
		PasswordHash: string(hash),
		IsActive:     false,
	}

	staffRepo.On("GetByEmail", ctx, "owner@test.com").Return(staff, nil)

	svc := service.NewAuthService(staffRepo, tenantRepo, jwtConfig())
	_, err := svc.Login(ctx, service.LoginRequest{Email: "owner@test.com", Password: "password"})

	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}

func TestAuthService_ParseAccessToken_Valid(t *testing.T) {
	staffRepo := &mocks.StaffRepository{}
	tenantRepo := &mocks.TenantRepository{}
	ctx := context.Background()

	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	tenantID := uuid.New()
	staff := &domain.StaffUser{
		ID:           uuid.New(),
		TenantID:     tenantID,
		Email:        "owner@test.com",
		PasswordHash: string(hash),
		Role:         domain.RoleOwner,
		IsActive:     true,
	}
	staffRepo.On("GetByEmail", ctx, "owner@test.com").Return(staff, nil)

	svc := service.NewAuthService(staffRepo, tenantRepo, jwtConfig())
	pair, err := svc.Login(ctx, service.LoginRequest{Email: "owner@test.com", Password: "password"})
	require.NoError(t, err)

	claims, err := svc.ParseAccessToken(pair.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, staff.ID, claims.UserID)
	assert.Equal(t, tenantID, claims.TenantID)
	assert.Equal(t, domain.RoleOwner, claims.Role)
}

func TestAuthService_RefreshToken_Success(t *testing.T) {
	staffRepo := &mocks.StaffRepository{}
	tenantRepo := &mocks.TenantRepository{}
	ctx := context.Background()

	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	staff := &domain.StaffUser{
		ID:           uuid.New(),
		TenantID:     uuid.New(),
		Email:        "owner@test.com",
		PasswordHash: string(hash),
		Role:         domain.RoleOwner,
		IsActive:     true,
	}
	staffRepo.On("GetByEmail", ctx, "owner@test.com").Return(staff, nil)
	staffRepo.On("GetByID", ctx, staff.ID).Return(staff, nil)

	svc := service.NewAuthService(staffRepo, tenantRepo, jwtConfig())
	pair, _ := svc.Login(ctx, service.LoginRequest{Email: "owner@test.com", Password: "password"})

	newPair, err := svc.RefreshToken(ctx, pair.RefreshToken)
	require.NoError(t, err)
	assert.NotEmpty(t, newPair.AccessToken)
}

// mockAnything is a testify matcher that accepts any value.
var mockAnything = mock.MatchedBy(func(any) bool { return true })
