package logging

import (
	"context"
	"log/slog"

	"github.com/TylerWon/hike-log/backend/src/middleware"
)

// customLogHandler is an implementation of the slog.Handler interface. Provides logging behavior unavailable with the
// default slog handlers.
type customLogHandler struct {
	handler slog.Handler
}

// Creates a custom slog.Handler by wrapping the given slog.Handler.
func NewCustomLogHandler(h slog.Handler) slog.Handler {
	return &customLogHandler{handler: h}
}

func (h *customLogHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.handler.Enabled(ctx, level)
}

// Includes the request_id context attribute in the log line if it exists.
func (h *customLogHandler) Handle(ctx context.Context, r slog.Record) error {
	if ctx != nil {
		if id, ok := ctx.Value(middleware.RequestIDKey).(string); ok && id != "" {
			r.AddAttrs(slog.String(middleware.RequestIDKey, id))
		}
	}
	return h.handler.Handle(ctx, r)
}

func (h *customLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &customLogHandler{handler: h.handler.WithAttrs(attrs)}
}

func (h *customLogHandler) WithGroup(name string) slog.Handler {
	return &customLogHandler{handler: h.handler.WithGroup(name)}
}
