package observability

import (
	"io"
	"log/slog"
)

// NewLogger creates the provider-neutral structured logger used by services.
// A JSON handler keeps logs machine-readable without coupling the project to a
// specific telemetry vendor.
func NewLogger(service string, output io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{AddSource: false})).With(
		slog.String("service", service),
	)
}

// WithFields adds the identifiers shared by request, session, and event logs.
func WithFields(logger *slog.Logger, requestID, playerID, roomID, ticketID, eventID, protocolVersion string) *slog.Logger {
	return logger.With(
		slog.String("request_id", requestID),
		slog.String("player_id", playerID),
		slog.String("room_id", roomID),
		slog.String("ticket_id", ticketID),
		slog.String("event_id", eventID),
		slog.String("protocol_version", protocolVersion),
	)
}
