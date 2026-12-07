package permissions

import "github.com/google/uuid"

// Database currently has no implementations inside the Frame pkg,
// but users can implement one on their own.
type Database interface {
	LoadPlayerPerms(uuid uuid.UUID) (PlayerPermsModel, error)
	SavePerms(model PlayerPermsModel) error
}

// PlayerPermsModel ...
type PlayerPermsModel struct {
	// User is a primary key.
	User uuid.UUID `json:"user" gorm:"type:uuid;primaryKey;column:uuid"`
	// Rank is a rank of the player.
	Rank string `json:"rank"`
	// Perms are custom permissions of the player.
	Perms map[string]any `json:"perms" gorm:"serializer:json"`
	// ParentRank is a parent rank of the player.
	ParentRank string `json:"parent_rank"`
}
