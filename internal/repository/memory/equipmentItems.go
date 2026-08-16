package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry021/internal/domain"
)

func (s *Store) CreateEquipmentItem(ctx context.Context, equipmentItem domain.EquipmentItem) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.equipmentItems[equipmentItem.ID]; exists {
		return domain.ErrConflict
	}
	s.equipmentItems[equipmentItem.ID] = cloneEquipmentItem(equipmentItem)
	return nil
}

func (s *Store) UpdateEquipmentItem(ctx context.Context, equipmentItem domain.EquipmentItem) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.equipmentItems[equipmentItem.ID]; !exists {
		return domain.ErrNotFound
	}
	s.equipmentItems[equipmentItem.ID] = cloneEquipmentItem(equipmentItem)
	return nil
}

func (s *Store) EquipmentItemByID(ctx context.Context, id string) (domain.EquipmentItem, error) {
	if err := checkContext(ctx); err != nil {
		return domain.EquipmentItem{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	equipmentItem, ok := s.equipmentItems[id]
	if !ok {
		return domain.EquipmentItem{}, domain.ErrNotFound
	}
	return cloneEquipmentItem(equipmentItem), nil
}

func (s *Store) ListEquipmentItems(ctx context.Context, householdID string) ([]domain.EquipmentItem, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.EquipmentItem, 0, len(s.equipmentItems))
	for _, equipmentItem := range s.equipmentItems {
		if equipmentItem.HouseholdID == householdID && equipmentItem.DeletedAt == nil {
			items = append(items, cloneEquipmentItem(equipmentItem))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.equipmentItems[comment.EquipmentItemID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.EquipmentItemID] = append(s.comments[comment.EquipmentItemID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, equipmentItemID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[equipmentItemID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.HouseholdID] = append(s.activities[activity.HouseholdID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, householdID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[householdID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
