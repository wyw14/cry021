package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	HouseholdID string         `json:"household_id"`
	ActorID     string         `json:"actor_id"`
	EquipmentItemID      string         `json:"equipmentItem_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	HouseholdID string         `json:"household_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	Households    int            `json:"active_households"`
	Published     int            `json:"published_equipmentItems"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisibleEquipmentItems  int            `json:"visible_equipmentItems"`
	PrivateHidden int            `json:"-"`
}
