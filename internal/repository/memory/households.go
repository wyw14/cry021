package memory

import (
	"context"
	"errors"

	"github.com/wyw14/cry021/internal/domain"
)

func (s *Store) CreateHousehold(ctx context.Context, ws domain.Household) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.households[ws.ID]; exists {
		return domain.ErrConflict
	}
	s.households[ws.ID] = ws
	return nil
}

func (s *Store) UpdateHousehold(ctx context.Context, ws domain.Household) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.households[ws.ID]; !exists {
		return domain.ErrNotFound
	}
	s.households[ws.ID] = ws
	return nil
}

func (s *Store) HouseholdByID(ctx context.Context, id string) (domain.Household, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Household{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.households[id]
	if !ok {
		return domain.Household{}, domain.ErrNotFound
	}
	return ws, nil
}

func (s *Store) ListHouseholds(ctx context.Context) ([]domain.Household, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Household, 0, len(s.households))
	for _, ws := range s.households {
		items = append(items, ws)
	}
	return items, nil
}

func (s *Store) UpsertMembership(ctx context.Context, member domain.Membership) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	if fail && member.Role == domain.RoleOwner {
		return errors.New("simulated membership update failure")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[member.HouseholdID] == nil {
		s.members[member.HouseholdID] = map[string]domain.Membership{}
	}
	s.members[member.HouseholdID][member.UserID] = member
	return nil
}

func (s *Store) Membership(ctx context.Context, householdID, userID string) (domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Membership{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[householdID][userID]
	if !ok {
		return domain.Membership{}, domain.ErrNotFound
	}
	return member, nil
}

func (s *Store) ListMemberships(ctx context.Context, householdID string) ([]domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Membership, 0, len(s.members[householdID]))
	for _, member := range s.members[householdID] {
		items = append(items, member)
	}
	return items, nil
}

func (s *Store) TransferOwnership(ctx context.Context, householdID, fromID, toID string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ws, ok := s.households[householdID]
	if !ok {
		return domain.ErrNotFound
	}
	from, fromOK := s.members[householdID][fromID]
	to, toOK := s.members[householdID][toID]
	if !fromOK || !toOK || ws.OwnerID != fromID {
		return domain.ErrInvalidTransition
	}
	ws.OwnerID = toID
	s.households[householdID] = ws
	if fail {
		return errors.New("simulated transaction failure")
	}
	from.Role = domain.RoleAdmin
	to.Role = domain.RoleOwner
	s.members[householdID][fromID] = from
	s.members[householdID][toID] = to
	return nil
}

func (s *Store) CreateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := s.wait(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; exists {
		return domain.ErrConflict
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Invitation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	invite, ok := s.invites[id]
	if !ok {
		return domain.Invitation{}, domain.ErrNotFound
	}
	return invite, nil
}

func (s *Store) UpdateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; !exists {
		return domain.ErrNotFound
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) ListInvitations(ctx context.Context, householdID string) ([]domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Invitation{}
	for _, invite := range s.invites {
		if invite.HouseholdID == householdID {
			items = append(items, invite)
		}
	}
	return items, nil
}
