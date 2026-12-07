package permissions

import (
	"github.com/FDUTCH/Frame"
	"github.com/df-mc/dragonfly/server/player"
)

// PermKey represents a key that can be used to get typed value from a Rank.
type PermKey[T int | string | float64 | bool] string

// Get returns value assigned to this key.
func (r PermKey[T]) Get(rank *Rank) (T, bool) {
	var (
		val T
		ok  bool
	)
	if rank == nil {
		return val, false
	}

	v := rank.Get(string(r))
	if v == nil {
		return val, false
	}
	val, ok = v.(T)
	return val, ok
}

// FromPlayer returns perm key value from player's Rank.
func (r PermKey[T]) FromPlayer(pl *player.Player) (T, bool) {
	rank, ok := Frame.GetPlayerValue[*Rank](pl)
	var empty T
	if !ok {
		return empty, false
	}
	return r.Get(rank)
}

const (
	// RankKeyNametagFormating is the key responsible for formatting nicknames in game.
	RankKeyNametagFormating = PermKey[string]("nametag_formating")
	// RankKeyChatFormating is the key responsible for formatting nicknames in chat.
	RankKeyChatFormating = PermKey[string]("chat_formating")
)
