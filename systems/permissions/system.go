package permissions

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"time"

	"github.com/FDUTCH/Frame"
	"github.com/FDUTCH/Frame/events"
	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft/text"
)

// System manages permissions of the players.
type System struct {
	f  *Frame.Frame
	db Database

	groupWrapper
}

// NewSystem ...
func NewSystem(group Group, database Database) *System {
	return &System{Group: group, db: database}
}

// HandlePlayerChat formats player's nickname in the chat.
func (s *System) HandlePlayerChat(ev events.PlayerChatEvent) {
	pl := ev.Ctx.Player()
	r, ok := Frame.GetPlayerValue[*Rank](pl)
	if !ok {
		return
	}
	if formatting, ok := RankKeyChatFormating.Get(r); ok {
		_, _ = chat.Global.WriteString(text.Colourf(formatting, pl.Name(), *ev.Message))
		ev.Ctx.Cancel()
	}
}

// HandlePlayerJoin starts asynchronous loading of the player's rank.
func (s *System) HandlePlayerJoin(ev events.PlayerJoinEvent) {
	s.SetRank(ev.Player, nil)
	go s.loadPlayerRank(player.NewRef(ev.Player.H()))
}

// loadPlayerRank loads rank for the player.
func (s *System) loadPlayerRank(ref player.Ref) {
	perms, err := s.db.LoadPlayerPerms(ref.Handle().UUID())
	if err != nil {
		return
	}

	r, ok := s.RankByName(perms.Rank)
	if !ok {
		r = NewRank(perms.Rank, RankOptionPerms(perms.Perms))
		if parent, hasParent := s.RankByName(perms.ParentRank); hasParent {
			r.inherit(parent)
		}
	}

	// dragonfly does not allow as to .
	s.trySetPlayerRank(ref, r, 10)
}

// trySetPlayerRank attempts to set player's rank.
func (s *System) trySetPlayerRank(ref player.Ref, rank *Rank, attempts int) {
	for range attempts {
		err := ref.Do(func(_ *world.Tx, pl *player.Player) {
			s.setRank(pl, rank)
		}).Err()
		if err != nil {
			if !errors.Is(err, world.ErrEntityClosed) {
				return
			}
			time.Sleep(time.Second)
		}
	}
}

// SetRank sets the player's rank.
func (s *System) SetRank(pl *player.Player, rank *Rank) {
	if rank == nil {
		rank = s.Base()
	} else {
		s.f.GeneralBus().Publish(SetPlayerRankEvent{
			Player: pl,
			Rank:   rank,
		})
		go s.updateRank(pl.UUID(), rank)
	}
	s.setRank(pl, rank)
}

// updateRank updates rank in the database.
func (s *System) updateRank(user uuid.UUID, r *Rank) {
	model := PlayerPermsModel{
		User: user,
		Rank: r.Name(),
	}

	// if this is a custom rank, we need to save all of its data.
	if _, ordinal := s.RankByName(r.Name()); !ordinal {
		model.Perms = r.perms
		if p := r.Parent(); p != nil {
			model.ParentRank = p.Name()
		}
	}

	_ = s.db.SavePerms(model)
}

// setRank saves the player's rank to internal storage and sets the player's formatted nickname.
func (s *System) setRank(pl *player.Player, rank *Rank) {
	var nameTag string
	if formatting, ok := RankKeyNametagFormating.Get(rank); ok {
		nameTag = text.Colourf(formatting, pl.Name())
	} else {
		nameTag = fmt.Sprintf("%s %s", rank.Name(), pl.Name())
	}

	s.f.GeneralBus().Publish(UpdatePlayerNameTagEvent{
		Player:  pl,
		NameTag: &nameTag,
	})

	pl.SetNameTag(nameTag)

	Frame.SetPlayerValue(pl, rank)
}

// Get returns perm value of a source.
func Get(perm any, source cmd.Source) any {
	pl, ok := source.(*player.Player)
	if !ok {
		return true
	}
	r, ok := Frame.GetPlayerValue[*Rank](pl)
	if !ok {
		return false
	}
	return r.Get(toPermName(perm))
}

// Allowed returns true if source is allowed for perm.
func Allowed(perm any, src cmd.Source) bool {
	pl, ok := src.(*player.Player)
	if !ok {
		return true
	}
	r, ok := Frame.GetPlayerValue[*Rank](pl)
	if !ok {
		return false
	}
	// Allowed checks for a root.
	return r.Allowed(toPermName(perm))
}

func toPermName(some any) string {
	switch val := some.(type) {
	case string:
		return val
	case fmt.Stringer:
		return val.String()
	default:
		return reflect.TypeOf(some).Name()
	}
}

// GetAllRanks returns names of all ranks.
func (s *System) GetAllRanks() []string {
	return slices.Collect(maps.Keys(s.ranks))
}

// Init ...
func (s *System) Init(f *Frame.Frame) {
	s.f = f

	s.f.GeneralBus().Subscribe(s.HandlePlayerJoin)
	s.f.GeneralBus().Subscribe(s.HandlePlayerChat)

	s.RegisterCommands()
}

// Close ...
func (s *System) Close() error {
	return nil
}
