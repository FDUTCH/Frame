package permissions

// Group is a collection of ranks.
type Group struct {
	base  *Rank
	ranks map[string]*Rank
}

// Base returns a base (default) Rank.
func (g Group) Base() *Rank {
	return g.base
}

func (g Group) RankByName(name string) (*Rank, bool) {
	r, ok := g.ranks[name]
	return r, ok
}

// groupWrapper is a wrapper that allows you to embed a Group while keeping the field private.
type groupWrapper struct {
	Group
}
