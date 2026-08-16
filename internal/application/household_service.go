package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry021/internal/domain"
)

type HouseholdService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewHouseholdService(repo Repository, clock Clock, ids IDGenerator) *HouseholdService {
	return &HouseholdService{repo: repo, clock: clock, ids: ids}
}

func (s *HouseholdService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Household, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Household{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Household{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateHousehold(ctx, ws); err != nil {
		return domain.Household{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{HouseholdID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.Household{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, HouseholdID: ws.ID, Action: "household.create", TargetType: "household", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *HouseholdService) Invite(ctx context.Context, actorID, householdID, email string, role domain.HouseholdRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, householdID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageHousehold(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), HouseholdID: householdID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, HouseholdID: householdID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *HouseholdService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{HouseholdID: invite.HouseholdID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *HouseholdService) TransferOwnership(ctx context.Context, actorID, householdID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, householdID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, householdID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	household, err := s.repo.HouseholdByID(ctx, householdID)
	if err != nil {
		return err
	}
	household.OwnerID = targetID
	household.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateHousehold(ctx, household); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, HouseholdID: householdID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
