package permissions

import (
	"github.com/FDUTCH/Frame"
	"github.com/FDUTCH/Frame/targets"
	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
)

func (s *System) RegisterCommands() {
	// TODO: move registration to a dedicated system.
	cmd.Register(cmd.New("setrank", "sets player's rank", nil, SetRankTarget{s: s}, SetRankTarget{s: s}, SetRankTargetEnum{s: s}, SetRankByNameEnum{s: s}))
}

type SetRankTarget struct {
	Target []cmd.Target `cmd:"target"`
	Rank   string       `cmd:"rank"`
	s      *System
}

func (s SetRankTarget) Allow(src cmd.Source) bool {
	return Allowed(SetRankPermission, src)
}

func (s SetRankTarget) Run(src cmd.Source, o *cmd.Output, tx *world.Tx) {
	r, ok := s.s.RankByName(s.Rank)
	if !ok {
		o.Error(noSuchRankErrMsg)
		return
	}
	target := targets.SinglePlayer(o, s.Target)
	if target == nil {
		return
	}

	s.s.SetRank(target, r)
}

type SetRankByName struct {
	Target string `cmd:"target"`
	Rank   string `cmd:"rank"`
	s      *System
}

func (s SetRankByName) Allow(src cmd.Source) bool {
	return Allowed(SetRankPermission, src)
}

func (s SetRankByName) Run(src cmd.Source, o *cmd.Output, tx *world.Tx) {
	r, ok := s.s.RankByName(s.Rank)
	if !ok {
		o.Error(noSuchRankErrMsg)
		return
	}
	targets.CallByName(s.s.f.Server(), o, s.Target, func(_ *world.Tx, pl *player.Player) {
		s.s.SetRank(pl, r)
	})
}

type SetRankTargetEnum struct {
	Target []cmd.Target `cmd:"target"`
	Rank   RankEnum     `cmd:"rank"`
	s      *System
}

func (s SetRankTargetEnum) Allow(src cmd.Source) bool {
	return Allowed(SetRankPermission, src)
}

func (s SetRankTargetEnum) Run(src cmd.Source, o *cmd.Output, tx *world.Tx) {
	r, ok := s.s.RankByName(string(s.Rank))
	if !ok {
		o.Error(noSuchRankErrMsg)
		return
	}
	target := targets.SinglePlayer(o, s.Target)
	if target == nil {
		return
	}

	s.s.SetRank(target, r)
}

type SetRankByNameEnum struct {
	Target string   `cmd:"target"`
	Rank   RankEnum `cmd:"rank"`
	s      *System
}

func (s SetRankByNameEnum) Allow(src cmd.Source) bool {
	return Allowed(SetRankPermission, src)
}

func (s SetRankByNameEnum) Run(src cmd.Source, o *cmd.Output, tx *world.Tx) {
	r, ok := s.s.RankByName(string(s.Rank))
	if !ok {
		o.Error(noSuchRankErrMsg)
		return
	}
	targets.CallByName(s.s.f.Server(), o, s.Target, func(_ *world.Tx, pl *player.Player) {
		s.s.SetRank(pl, r)
	})
}

type RankEnum string

func (r RankEnum) Type() string {
	return "rank"
}

func (r RankEnum) Options(source cmd.Source) []string {
	pl, ok := source.(*player.Player)
	if !ok {
		return nil
	}
	f := Frame.FromPlayer(pl)
	return f.GetSystem[*System]().GetAllRanks()
}
