package logger

import (
	"context"
	"io"
	"log/slog"
	"sync"

	"github.com/jasonsites/go-starter-kit/config"
	"github.com/jasonsites/go-starter-kit/internal/requestctx"
)

type handler struct {
	settings func() config.Logger
	// One encoder for each combination of format and source reporting.
	encoders [4]slog.Handler
}

// The encoders have independent locks but share a destination.
type output struct {
	mu sync.Mutex
	w  io.Writer
}

func (o *output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.w.Write(p)
}

func New(w io.Writer, settings func() config.Logger) *slog.Logger {
	dst := &output{w: w}
	h := handler{settings: settings}
	for i := range h.encoders {
		opts := &slog.HandlerOptions{AddSource: i&1 != 0}
		if i < 2 {
			h.encoders[i] = slog.NewJSONHandler(dst, opts)
		} else {
			h.encoders[i] = slog.NewTextHandler(dst, opts)
		}
	}
	return slog.New(h)
}

func (h handler) Enabled(_ context.Context, level slog.Level) bool {
	var min slog.Level
	switch h.settings().Level {
	case "debug":
		min = slog.LevelDebug
	case "warn":
		min = slog.LevelWarn
	case "error":
		min = slog.LevelError
	default:
		min = slog.LevelInfo
	}
	return level >= min
}

func (h handler) Handle(ctx context.Context, r slog.Record) error {
	id := requestctx.From(ctx)
	if id.TraceID != "" {
		r.AddAttrs(slog.String("trace_id", id.TraceID))
	}
	if id.TenantID != "" {
		r.AddAttrs(slog.String("tenant_id", id.TenantID))
	}
	if id.UserID != "" {
		r.AddAttrs(slog.String("user_id", id.UserID))
	}
	cfg := h.settings()
	i := 0
	if cfg.Format == "text" {
		i += 2
	}
	if cfg.Verbose {
		i++
	}
	return h.encoders[i].Handle(ctx, r)
}

func (h handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	for i, enc := range h.encoders {
		h.encoders[i] = enc.WithAttrs(append([]slog.Attr(nil), attrs...))
	}
	return h
}

func (h handler) WithGroup(name string) slog.Handler {
	for i, enc := range h.encoders {
		h.encoders[i] = enc.WithGroup(name)
	}
	return h
}
