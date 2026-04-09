package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository/postgres"
)

func newTestTenant(t *testing.T, ctx context.Context) *domain.Tenant {
	t.Helper()
	repo := postgres.NewTenantRepository(testPool)
	tenant := &domain.Tenant{
		ID: uuid.New(), Slug: "t-" + uuid.New().String()[:8],
		Name: "Test Tenant", IsActive: true,
		Settings: domain.DefaultTenantSettings(),
	}
	require.NoError(t, repo.Create(ctx, tenant))
	return tenant
}

func TestStaffRepository_CreateAndGetByEmail(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewStaffRepository(testPool)

	staff := &domain.StaffUser{
		ID:           uuid.New(),
		TenantID:     tenant.ID,
		Email:        "owner-" + uuid.New().String()[:8] + "@test.com",
		PasswordHash: "hash",
		Role:         domain.RoleOwner,
		IsActive:     true,
	}
	require.NoError(t, repo.Create(ctx, staff))

	got, err := repo.GetByEmail(ctx, staff.Email)
	require.NoError(t, err)
	assert.Equal(t, staff.ID, got.ID)
	assert.Equal(t, domain.RoleOwner, got.Role)
	assert.Equal(t, tenant.ID, got.TenantID)
}

func TestStaffRepository_Superadmin_NilTenantID(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewStaffRepository(testPool)

	superadmin := &domain.StaffUser{
		ID:           uuid.New(),
		TenantID:     uuid.Nil, // superadmin has no tenant
		Email:        "super-" + uuid.New().String()[:8] + "@test.com",
		PasswordHash: "hash",
		Role:         domain.RoleSuperAdmin,
		IsActive:     true,
	}
	require.NoError(t, repo.Create(ctx, superadmin))

	got, err := repo.GetByID(ctx, superadmin.ID)
	require.NoError(t, err)
	assert.Equal(t, uuid.Nil, got.TenantID)
	assert.True(t, got.IsSuperAdmin())
}

func TestStaffRepository_GetByEmail_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewStaffRepository(testPool)

	_, err := repo.GetByEmail(ctx, "nobody@nowhere.com")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestStaffRepository_ListByTenant(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewStaffRepository(testPool)

	for i := range 3 {
		s := &domain.StaffUser{
			ID:           uuid.New(),
			TenantID:     tenant.ID,
			Email:        "mgr" + string(rune('0'+i)) + "-" + uuid.New().String()[:6] + "@test.com",
			PasswordHash: "hash",
			Role:         domain.RoleManager,
			IsActive:     true,
		}
		require.NoError(t, repo.Create(ctx, s))
	}

	list, err := repo.ListByTenant(ctx, tenant.ID)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(list), 3)
}

func TestStaffRepository_Update(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewStaffRepository(testPool)

	staff := &domain.StaffUser{
		ID:           uuid.New(),
		TenantID:     tenant.ID,
		Email:        "upd-" + uuid.New().String()[:8] + "@test.com",
		PasswordHash: "oldhash",
		Role:         domain.RoleOwner,
		IsActive:     true,
	}
	require.NoError(t, repo.Create(ctx, staff))

	staff.PasswordHash = "newhash"
	staff.IsActive = false
	require.NoError(t, repo.Update(ctx, staff))

	got, err := repo.GetByID(ctx, staff.ID)
	require.NoError(t, err)
	assert.Equal(t, "newhash", got.PasswordHash)
	assert.False(t, got.IsActive)
}

func TestStaffRepository_Delete(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewStaffRepository(testPool)

	staff := &domain.StaffUser{
		ID:           uuid.New(),
		TenantID:     tenant.ID,
		Email:        "del-" + uuid.New().String()[:8] + "@test.com",
		PasswordHash: "hash",
		Role:         domain.RoleManager,
		IsActive:     true,
	}
	require.NoError(t, repo.Create(ctx, staff))
	require.NoError(t, repo.Delete(ctx, staff.ID))

	_, err := repo.GetByID(ctx, staff.ID)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}
