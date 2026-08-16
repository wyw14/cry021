package domain

import "time"

type EquipmentItemVisibility string

const (
	VisibilityPublic    EquipmentItemVisibility = "public"
	VisibilityHousehold EquipmentItemVisibility = "household"
	VisibilityPrivate   EquipmentItemVisibility = "private"
)

type EquipmentItemStatus string

const (
	EquipmentItemDraft     EquipmentItemStatus = "draft"
	EquipmentItemPublished EquipmentItemStatus = "published"
	EquipmentItemArchived  EquipmentItemStatus = "archived"
)

type EquipmentItem struct {
	ID          string         `json:"id"`
	HouseholdID string         `json:"household_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  EquipmentItemVisibility `json:"visibility"`
	Status      EquipmentItemStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	EquipmentItemID    string    `json:"equipmentItem_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c EquipmentItem) CanTransition(to EquipmentItemStatus) bool {
	switch c.Status {
	case EquipmentItemDraft:
		return to == EquipmentItemPublished || to == EquipmentItemArchived
	case EquipmentItemPublished:
		return to == EquipmentItemArchived || to == EquipmentItemDraft
	case EquipmentItemArchived:
		return to == EquipmentItemDraft
	default:
		return false
	}
}

func CanViewEquipmentItem(actor User, equipmentItem EquipmentItem, member *Membership) bool {
	if actor.Status != UserActive || equipmentItem.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if equipmentItem.CreatorID == actor.ID || equipmentItem.AssigneeID == actor.ID {
		return true
	}
	switch equipmentItem.Visibility {
	case VisibilityPublic:
		return equipmentItem.Status == EquipmentItemPublished
	case VisibilityHousehold:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditEquipmentItem(actor User, equipmentItem EquipmentItem, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == equipmentItem.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
