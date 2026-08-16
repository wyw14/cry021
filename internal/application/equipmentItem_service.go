package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry021/internal/domain"
)

type EquipmentItemService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateEquipmentItemInput struct {
	HouseholdID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.EquipmentItemVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewEquipmentItemService(repo Repository, clock Clock, ids IDGenerator) *EquipmentItemService {
	return &EquipmentItemService{repo: repo, clock: clock, ids: ids}
}

func (s *EquipmentItemService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateEquipmentItemInput, meta RequestMeta) (domain.EquipmentItem, error) {
	member, err := s.repo.Membership(ctx, in.HouseholdID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.EquipmentItem{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.EquipmentItem{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.HouseholdID, actorID, "equipmentItem.create", idempotencyKey)
	equipmentItemID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		equipmentItem := domain.EquipmentItem{ID: s.ids.New(), HouseholdID: in.HouseholdID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.EquipmentItemDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateEquipmentItem(ctx, equipmentItem); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), HouseholdID: in.HouseholdID, ActorID: actorID, EquipmentItemID: equipmentItem.ID, Kind: "equipmentItem.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, HouseholdID: in.HouseholdID, Action: "equipmentItem.create", TargetType: "equipmentItem", TargetID: equipmentItem.ID, RequestID: meta.RequestID, CreatedAt: now})
		return equipmentItem.ID, nil
	})
	if err != nil {
		return domain.EquipmentItem{}, err
	}
	return s.repo.EquipmentItemByID(ctx, equipmentItemID)
}

func (s *EquipmentItemService) Transition(ctx context.Context, actorID, equipmentItemID string, to domain.EquipmentItemStatus, meta RequestMeta) (domain.EquipmentItem, error) {
	equipmentItem, err := s.repo.EquipmentItemByID(ctx, equipmentItemID)
	if err != nil {
		return domain.EquipmentItem{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.EquipmentItem{}, err
	}
	member, _ := s.repo.Membership(ctx, equipmentItem.HouseholdID, actorID)
	if !domain.CanEditEquipmentItem(actor, equipmentItem, &member) || !equipmentItem.CanTransition(to) {
		return domain.EquipmentItem{}, domain.ErrForbidden
	}
	equipmentItem.Status = to
	equipmentItem.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateEquipmentItem(ctx, equipmentItem); err != nil {
		return domain.EquipmentItem{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), HouseholdID: equipmentItem.HouseholdID, ActorID: actorID, EquipmentItemID: equipmentItem.ID, Kind: "equipmentItem." + string(to), CreatedAt: equipmentItem.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, HouseholdID: equipmentItem.HouseholdID, Action: "equipmentItem.transition", TargetType: "equipmentItem", TargetID: equipmentItem.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: equipmentItem.UpdatedAt})
	return equipmentItem, nil
}
