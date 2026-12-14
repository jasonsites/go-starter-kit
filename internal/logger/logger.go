package logger

import (
	"context"
	"io"
	"log/slog"
	"sync"

	"github.com/jasonsites/go-starter-kit/config"
	"github.com/jasonsites/go-starter-kit/internal/requestctx"
)

const (
	jsonFormat = iota
	textFormat
	styledFormat
	formatCount
)

type handler struct {
	settings func() config.Logger
	// Each format has a normal and a verbose encoder.
	encoders [formatCount][2]slog.Handler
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
	for i := range h.encoders[jsonFormat] {
		opts := &slog.HandlerOptions{AddSource: i == 1}
		h.encoders[jsonFormat][i] = slog.NewJSONHandler(dst, opts)
		h.encoders[textFormat][i] = slog.NewTextHandler(dst, opts)
		h.encoders[styledFormat][i] = newStyledHandler(dst, opts.AddSource)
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
	format := jsonFormat
	switch cfg.Format {
	case "text":
		format = textFormat
	case "styled":
		format = styledFormat
	}
	verbose := 0
	if cfg.Verbose {
		verbose = 1
	}
	return h.encoders[format][verbose].Handle(ctx, r)
}

func (h handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	for i, pair := range h.encoders {
		for j, enc := range pair {
			h.encoders[i][j] = enc.WithAttrs(append([]slog.Attr(nil), attrs...))
		}
	}
	return h
}

func (h handler) WithGroup(name string) slog.Handler {
	for i, pair := range h.encoders {
		for j, enc := range pair {
			h.encoders[i][j] = enc.WithGroup(name)
		}
	}
	return h
}
