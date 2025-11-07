package core

import (
	"log/slog"

	"github.com/kousha/gometa/internal/events"
)

// Type aliases for backward compatibility with code using core.EventBus
type (
	Event            = events.Event
	EventHandler     = events.EventHandler
	EventBus         = events.EventBus
	EventBusMetrics  = events.EventBusMetrics
)

// NewEventBus creates a new event bus instance.
// This is a convenience wrapper around internal/events.NewEventBus.
func NewEventBus(logger *slog.Logger) *EventBus {
	return events.NewEventBus(logger)
}
