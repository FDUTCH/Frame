package events

import (
	"github.com/FDUTCH/go-event/event"
)

// PublishMultiple publishes to multiple buses.
func PublishMultiple[T any](buses []*event.Bus, event T) {
	for _, b := range buses {
		b.Publish(event)
	}
}
