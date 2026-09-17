package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// NewServer returns an http.Server with explicit timeouts; the zero values
// let a slow client hold a connection open forever.
func NewServer(addr string, h http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
}

// ContextLogHandler adds the request ID from the context to every record, so
// handlers only need to log with the request context.
type ContextLogHandler struct {
	slog.Handler
}

// Handle implements slog.Handler.
func (h ContextLogHandler) Handle(ctx context.Context, record slog.Record) error {
	if id := RequestIDFrom(ctx); id != "" {
		record.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, record)
}

// WithAttrs implements slog.Handler.
func (h ContextLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return ContextLogHandler{Handler: h.Handler.WithAttrs(attrs)}
}

// WithGroup implements slog.Handler.
func (h ContextLogHandler) WithGroup(name string) slog.Handler {
	return ContextLogHandler{Handler: h.Handler.WithGroup(name)}
}
