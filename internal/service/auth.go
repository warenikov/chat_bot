package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/warenikov/chat_bot/internal/config"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// Claims is the JWT payload.
type Claims struct {
	jwt.RegisteredClaims
	UserID   uuid.UUID   `json:"user_id"`
	TenantID uuid.UUID   `json:"tenant_id"` // uuid.Nil for superadmin
	Role     domain.Role `json:"role"`
	Email    string      `json:"email"`
}

// TokenPair holds access and refresh tokens.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// RegisterOwnerRequest carries data for new tenant + owner registration.
type RegisterOwnerRequest struct {
	Email      string
	Password   string
	TenantName string
	TenantSlug string
}

// LoginRequest carries credentials for login.
type LoginRequest struct {
	Email    string
	Password string
}

// TelegramAuthRequest carries Telegram Login Widget data.
type TelegramAuthRequest struct {
	TelegramID int64
	Username   string
	FirstName  string
	LastName   string
	Hash       string // Telegram auth hash for verification
}

// AuthService handles registration, login and token management.
type AuthService interface {
	RegisterOwner(ctx context.Context, req RegisterOwnerRequest) (*domain.StaffUser, *domain.Tenant, error)
	Login(ctx context.Context, req LoginRequest) (*TokenPair, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error)
	ParseAccessToken(tokenStr string) (*Claims, error)
}

type authService struct {
	staffRepo  repository.StaffRepository
	tenantRepo repository.TenantRepository
	cfg        config.JWTConfig
}

// NewAuthService creates a new AuthService.
func NewAuthService(staffRepo repository.StaffRepository, tenantRepo repository.TenantRepository, cfg config.JWTConfig) AuthService {
	return &authService{staffRepo: staffRepo, tenantRepo: tenantRepo, cfg: cfg}
}

func (s *authService) RegisterOwner(ctx context.Context, req RegisterOwnerRequest) (*domain.StaffUser, *domain.Tenant, error) {
	existing, err := s.staffRepo.GetByEmail(ctx, req.Email)
	if err != nil && err != domain.ErrNotFound {
		return nil, nil, fmt.Errorf("check email: %w", err)
	}
	if existing != nil {
		return nil, nil, domain.ErrAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, fmt.Errorf("hash password: %w", err)
	}

	tenant := &domain.Tenant{
		ID:       uuid.New(),
		Slug:     req.TenantSlug,
		Name:     req.TenantName,
		Settings: domain.DefaultTenantSettings(),
		IsActive: true,
	}
	if err := s.tenantRepo.Create(ctx, tenant); err != nil {
		return nil, nil, fmt.Errorf("create tenant: %w", err)
	}

	staff := &domain.StaffUser{
		ID:           uuid.New(),
		TenantID:     tenant.ID,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         domain.RoleOwner,
		IsActive:     true,
	}
	if err := s.staffRepo.Create(ctx, staff); err != nil {
		return nil, nil, fmt.Errorf("create staff: %w", err)
	}

	return staff, tenant, nil
}

func (s *authService) Login(ctx context.Context, req LoginRequest) (*TokenPair, error) {
	staff, err := s.staffRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if err == domain.ErrNotFound {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("get staff: %w", err)
	}

	if !staff.IsActive {
		return nil, domain.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(staff.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	return s.issueTokenPair(staff)
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
	claims, err := s.parseToken(refreshToken)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}

	staff, err := s.staffRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	if !staff.IsActive {
		return nil, domain.ErrUnauthorized
	}

	return s.issueTokenPair(staff)
}

func (s *authService) ParseAccessToken(tokenStr string) (*Claims, error) {
	return s.parseToken(tokenStr)
}

func (s *authService) issueTokenPair(staff *domain.StaffUser) (*TokenPair, error) {
	now := time.Now()

	accessClaims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   staff.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.AccessTokenTTL)),
		},
		UserID:   staff.ID,
		TenantID: staff.TenantID,
		Role:     staff.Role,
		Email:    staff.Email,
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(s.cfg.Secret))
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	refreshClaims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   staff.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.RefreshTokenTTL)),
		},
		UserID:   staff.ID,
		TenantID: staff.TenantID,
		Role:     staff.Role,
		Email:    staff.Email,
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(s.cfg.Secret))
	if err != nil {
		return nil, fmt.Errorf("sign refresh token: %w", err)
	}

	return &TokenPair{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func (s *authService) parseToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(s.cfg.Secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, domain.ErrUnauthorized
	}

	return claims, nil
}
