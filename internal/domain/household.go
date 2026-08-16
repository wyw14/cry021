package domain

import "time"

type HouseholdRole string

const (
	RoleOwner   HouseholdRole = "owner"
	RoleAdmin   HouseholdRole = "admin"
	RoleMember  HouseholdRole = "member"
	RoleVisitor HouseholdRole = "visitor"
)

type MembershipStatus string

const (
	MembershipInvited MembershipStatus = "invited"
	MembershipActive  MembershipStatus = "active"
	MembershipLeft    MembershipStatus = "left"
	MembershipRemoved MembershipStatus = "removed"
)

type Household struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	OwnerID   string    `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Membership struct {
	HouseholdID string           `json:"household_id"`
	UserID      string           `json:"user_id"`
	Role        HouseholdRole    `json:"role"`
	Status      MembershipStatus `json:"status"`
	JoinedAt    time.Time        `json:"joined_at"`
}

type InvitationStatus string

const (
	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationExpired  InvitationStatus = "expired"
	InvitationRevoked  InvitationStatus = "revoked"
)

type Invitation struct {
	ID          string           `json:"id"`
	HouseholdID string           `json:"household_id"`
	Email       string           `json:"email"`
	Role        HouseholdRole    `json:"role"`
	InvitedBy   string           `json:"invited_by"`
	Status      InvitationStatus `json:"status"`
	ExpiresAt   time.Time        `json:"expires_at"`
	CreatedAt   time.Time        `json:"created_at"`
}

func CanManageHousehold(user User, member *Membership) bool {
	if user.Role == PlatformAdmin {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}

func ValidateTransfer(owner Membership, target Membership) error {
	if owner.Status != MembershipActive || owner.Role != RoleOwner {
		return ErrForbidden
	}
	if target.Status != MembershipActive || target.Role == RoleVisitor {
		return ErrInvalidTransition
	}
	return nil
}
