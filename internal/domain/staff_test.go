package domain_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/warenikov/chat_bot/internal/domain"
)

func TestStaffUser_IsSuperAdmin(t *testing.T) {
	superadmin := &domain.StaffUser{Role: domain.RoleSuperAdmin}
	owner := &domain.StaffUser{Role: domain.RoleOwner}

	assert.True(t, superadmin.IsSuperAdmin())
	assert.False(t, owner.IsSuperAdmin())
}

func TestStaffUser_BelongsTo(t *testing.T) {
	tenantID := uuid.New()
	other := uuid.New()

	u := &domain.StaffUser{TenantID: tenantID, Role: domain.RoleOwner}

	assert.True(t, u.BelongsTo(tenantID))
	assert.False(t, u.BelongsTo(other))
}
