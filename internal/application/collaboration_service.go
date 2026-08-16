package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry021/internal/domain"
)

type CollaborationService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewCollaborationService(repo Repository, clock Clock, ids IDGenerator) *CollaborationService {
	return &CollaborationService{repo: repo, clock: clock, ids: ids}
}

func (s *CollaborationService) Comment(ctx context.Context, actorID, equipmentItemID, body string, mentions []string, meta RequestMeta) (domain.Comment, error) {
	equipmentItem, err := s.repo.EquipmentItemByID(ctx, equipmentItemID)
	if err != nil {
		return domain.Comment{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Comment{}, err
	}
	member, _ := s.repo.Membership(ctx, equipmentItem.HouseholdID, actorID)
	if !domain.CanViewEquipmentItem(actor, equipmentItem, &member) || strings.TrimSpace(body) == "" {
		return domain.Comment{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	comment := domain.Comment{ID: s.ids.New(), EquipmentItemID: equipmentItemID, AuthorID: actorID, Body: strings.TrimSpace(body), Mentions: append([]string(nil), mentions...), CreatedAt: now}
	if err := s.repo.CreateComment(ctx, comment); err != nil {
		return domain.Comment{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), HouseholdID: equipmentItem.HouseholdID, ActorID: actorID, EquipmentItemID: equipmentItem.ID, Kind: "comment.created", CreatedAt: now})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, HouseholdID: equipmentItem.HouseholdID, Action: "comment.create", TargetType: "comment", TargetID: comment.ID, RequestID: meta.RequestID, CreatedAt: now})
	return comment, nil
}

func (s *CollaborationService) Comments(ctx context.Context, actorID, equipmentItemID string) ([]domain.Comment, error) {
	equipmentItem, err := s.repo.EquipmentItemByID(ctx, equipmentItemID)
	if err != nil {
		return nil, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, equipmentItem.HouseholdID, actorID)
	if !domain.CanViewEquipmentItem(actor, equipmentItem, &member) {
		return nil, domain.ErrForbidden
	}
	return s.repo.ListComments(ctx, equipmentItemID)
}
