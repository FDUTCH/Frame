package events

import (
	"github.com/FDUTCH/go-event/event"
	"github.com/df-mc/dragonfly/server/world"
)

type WorldBusProvider interface {
	WorldBus(w *world.World) (*event.Bus, bool)
}
