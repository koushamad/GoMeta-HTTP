package events

import (
	"log/slog"

	"github.com/kousha/gometa/internal/events"
)

// Type aliases for backward compatibility with code using core.EventBus
// Deprecated: Use internal/events types directly for new code.
type (
	Event           = events.Event
	EventHandler    = events.EventHandler
	EventBus        = events.EventBus
	EventBusMetrics = events.EventBusMetrics
)

// NewEventBus creates a new event bus instance.
// Deprecated: Use internal/events.NewEventBus directly for new code.
// This wrapper maintains backward compatibility with existing core package usage.
func NewEventBus(logger *slog.Logger) *EventBus {
	return events.NewEventBus(logger)
}
