package events

import (
	"encoding/json"
	"time"
)

const (
	ExchangeTeam  = "team.activity"
	ExchangeAsset = "asset.changes"

	TeamCreated    = "TEAM_CREATED"
	MemberAdded    = "MEMBER_ADDED"
	MemberRemoved  = "MEMBER_REMOVED"
	ManagerAdded   = "MANAGER_ADDED"
	ManagerRemoved = "MANAGER_REMOVED"

	FolderCreated = "FOLDER_CREATED"
	FolderUpdated = "FOLDER_UPDATED"
	FolderDeleted = "FOLDER_DELETED"
	FolderShared  = "FOLDER_SHARED"
	NoteCreated   = "NOTE_CREATED"
	NoteUpdated   = "NOTE_UPDATED"
	NoteDeleted   = "NOTE_DELETED"
	NoteShared    = "NOTE_SHARED"
	ShareRevoked  = "SHARE_REVOKED"
)

type Event struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	ActorID   uint           `json:"actor_id"`
	EntityID  uint           `json:"entity_id"`
	Entity    string         `json:"entity"`
	Payload   map[string]any `json:"payload"`
	CreatedAt time.Time      `json:"created_at"`
}

func New(eventType string, actorID uint, entity string, entityID uint, payload map[string]any) Event {
	return Event{
		ID:        time.Now().UTC().Format("20060102150405.000000000"),
		Type:      eventType,
		ActorID:   actorID,
		Entity:    entity,
		EntityID:  entityID,
		Payload:   payload,
		CreatedAt: time.Now().UTC(),
	}
}

func (e Event) Marshal() ([]byte, error) { return json.Marshal(e) }
