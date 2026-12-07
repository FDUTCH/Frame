package permissions

import (
	"encoding/json"
	"fmt"

	"github.com/FDUTCH/Frame/systems"
)

// NewFromConfig creates new System from config.
func NewFromConfig(provider systems.ConfigProvider, db Database) (*System, error) {
	defer provider.Close()
	var cfg GroupConfig
	if err := json.NewDecoder(provider).Decode(&cfg); err != nil {
		return nil, err
	}
	g, err := cfg.New()
	if err != nil {
		return nil, err
	}
	return NewSystem(g, db), nil
}

// GroupConfig ...
type GroupConfig struct {
	BaseRole RankConfig   `json:"base_role"`
	Roles    []RankConfig `json:"roles"`
}

func (c GroupConfig) New() (Group, error) {
	ranks := make(map[string]*Rank)
	base := NewRank(c.BaseRole.Name, RankOptionPerms(c.BaseRole.Perms))
	ranks[c.BaseRole.Name] = base

	for _, cfg := range c.Roles {
		ranks[cfg.Name] = NewRank(cfg.Name, RankOptionPerms(cfg.Perms), RankOptionRoot(cfg.Root))
	}

	for _, cfg := range c.Roles {
		r := ranks[cfg.Name]
		if cfg.Parent != nil {
			r.inherit(ranks[*cfg.Parent])
			if r.parent == nil {
				return Group{}, fmt.Errorf("unable to get parent: %s, for: %s", *cfg.Parent, cfg.Name)
			}
		}
	}

	return Group{
		base:  base,
		ranks: ranks,
	}, nil
}

// RankConfig ...
type RankConfig struct {
	Name   string         `json:"name"`
	Parent *string        `json:"parent"`
	Perms  map[string]any `json:"perms"`
	Root   bool           `json:"root,omitempty"`
}
