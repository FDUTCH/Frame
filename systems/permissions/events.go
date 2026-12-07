package permissions

import "github.com/df-mc/dragonfly/server/player"

type SetPlayerRankEvent struct {
	Player *player.Player
	Rank   *Rank
}

// UpdatePlayerNameTagEvent is an event triggered by setting a new name tag.
// I don't think any other system should take priority over permissions,
// so this event is located here.
type UpdatePlayerNameTagEvent struct {
	Player  *player.Player
	NameTag *string
}
