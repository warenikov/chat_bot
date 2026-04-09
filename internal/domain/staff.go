package domain

import (
	"time"

	"github.com/google/uuid"
)

// Role defines the access level of a staff user.
type Role string

const (
	RoleSuperAdmin Role = "superadmin"
	RoleOwner      Role = "owner"
	RoleManager    Role = "manager"
)

// StaffUser represents an admin or manager who accesses the control panel.
// SuperAdmins have TenantID == uuid.Nil.
type StaffUser struct {
	ID              uuid.UUID
	TenantID        uuid.UUID // uuid.Nil for superadmin
	Email           string
	PasswordHash    string
	TelegramID      *int64
	Role            Role
	IsActive        bool
	EmailVerifiedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// IsSuperAdmin returns true when the staff user has system-wide access.
func (s *StaffUser) IsSuperAdmin() bool {
	return s.Role == RoleSuperAdmin
}

// BelongsTo returns true when the staff user belongs to the given tenant.
func (s *StaffUser) BelongsTo(tenantID uuid.UUID) bool {
	return s.TenantID == tenantID
}
