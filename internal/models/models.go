package models

import "time"

type UserRole string

const (
	RoleManager UserRole = "manager"
	RoleMember  UserRole = "member"
)

type Permission string

const (
	PermissionRead  Permission = "read"
	PermissionWrite Permission = "write"
)

type AssetType string

const (
	AssetTypeFolder AssetType = "folder"
	AssetTypeNote   AssetType = "note"
)

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"not null" json:"username"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Role         UserRole  `gorm:"type:varchar(20);not null" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Team struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Name          string    `gorm:"not null" json:"name"`
	MainManagerID uint      `gorm:"not null;index" json:"main_manager_id"`
	MainManager   User      `gorm:"foreignKey:MainManagerID" json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type TeamMembership struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TeamID    uint      `gorm:"not null;index:idx_team_user,unique" json:"team_id"`
	UserID    uint      `gorm:"not null;index:idx_team_user,unique" json:"user_id"`
	Role      UserRole  `gorm:"type:varchar(20);not null" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Folder struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	OwnerID   uint      `gorm:"not null;index" json:"owner_id"`
	Name      string    `gorm:"not null" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Note struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	FolderID  uint      `gorm:"not null;index" json:"folder_id"`
	OwnerID   uint      `gorm:"not null;index" json:"owner_id"`
	Title     string    `gorm:"not null" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Share struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	AssetType  AssetType  `gorm:"type:varchar(20);not null;index:idx_share_target,unique" json:"asset_type"`
	AssetID    uint       `gorm:"not null;index:idx_share_target,unique" json:"asset_id"`
	UserID     uint       `gorm:"not null;index:idx_share_target,unique" json:"user_id"`
	Permission Permission `gorm:"type:varchar(20);not null" json:"permission"`
	CreatedBy  uint       `gorm:"not null" json:"created_by"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type AuditLog struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	EventType   string    `gorm:"not null;index" json:"event_type"`
	RoutingKey  string    `gorm:"not null" json:"routing_key"`
	ActorID     *uint     `json:"actor_id"`
	Payload     string    `gorm:"type:jsonb;not null" json:"payload"`
	ProcessedAt time.Time `gorm:"not null" json:"processed_at"`
}

type RevokedToken struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TokenID   string    `gorm:"uniqueIndex;not null" json:"token_id"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}
