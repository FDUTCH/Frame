package permissions

// NewRank creates new Rank instance.
func NewRank(name string, options ...RankOption) *Rank {
	r := &Rank{name: name}

	for _, opt := range options {
		opt(r)
	}

	if r.perms == nil {
		r.perms = make(map[string]any)
	}
	return r
}

// Rank ...
type Rank struct {
	name   string
	parent *Rank
	perms  map[string]any
	root   bool
}

func (r *Rank) inherit(parent *Rank) {
	r.parent = parent
}

// Root returns true if rank is root.
func (r *Rank) Root() bool {
	return r.root
}

// Name ...
func (r *Rank) Name() string {
	return r.name
}

// Parent returns parent Rank.
func (r *Rank) Parent() *Rank {
	return r.parent
}

// Get returns raw value by its name.
func (r *Rank) Get(key string) any {
	val, ok := r.perms[key]
	if !ok && r.parent != nil {
		return r.parent.Get(key)
	}
	return val
}

// Allowed returns true if raw value of the key != nil or Rank has root perm.
func (r *Rank) Allowed(key string) bool {
	if r.root {
		return true
	}
	return r.Get(key) != nil
}

type RankOption = func(r *Rank)

func RankOptionRoot(root bool) RankOption {
	return func(r *Rank) {
		r.root = root
	}
}

func RankOptionParent(parent *Rank) RankOption {
	return func(r *Rank) {
		r.parent = parent
	}
}

func RankOptionPerms(perms map[string]any) RankOption {
	return func(r *Rank) {
		r.perms = perms
	}
}
