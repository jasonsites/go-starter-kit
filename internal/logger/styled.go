package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"sync"
)

const (
	reset     = "\033[0m"
	lightGray = "\033[37m"
	darkGray  = "\033[90m"
	blue      = "\033[34m"
	yellow    = "\033[33m"
	white     = "\033[97m"
)

func levelColor(level slog.Level) string {
	switch {
	case level <= slog.LevelDebug:
		return lightGray
	case level <= slog.LevelInfo:
		return "\033[32m" // green
	case level < slog.LevelWarn:
		return "\033[94m" // light blue
	case level < slog.LevelError:
		return "\033[93m" // light yellow
	case level <= slog.LevelError+1:
		return "\033[91m" // light red
	default:
		return "\033[95m" // light magenta
	}
}

// Derived JSON handlers share their writer. Keep encoding and reading its
// contents together, including for loggers created with With and WithGroup.
type attributeBuffer struct {
	sync.Mutex
	bytes.Buffer
}

type styledHandler struct {
	slog.Handler
	attrs   *attributeBuffer
	dst     io.Writer
	app     string
	version string
	grouped bool
}

func newStyledHandler(dst io.Writer, verbose bool) slog.Handler {
	attrs := new(attributeBuffer)
	encoder := slog.NewJSONHandler(attrs, &slog.HandlerOptions{
		AddSource: verbose,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 {
				switch a.Key {
				case slog.TimeKey, slog.LevelKey, slog.MessageKey, "pid":
					return slog.Attr{}
				}
			}
			return a
		},
	})
	return styledHandler{Handler: encoder, attrs: attrs, dst: dst}
}

func (h styledHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if !h.grouped {
		rest := attrs[:0]
		for _, a := range attrs {
			switch a.Key {
			case "app":
				h.app = a.Value.Resolve().String()
			case "version":
				h.version = a.Value.Resolve().String()
			default:
				rest = append(rest, a)
			}
		}
		attrs = rest
	}
	h.Handler = h.Handler.WithAttrs(attrs)
	return h
}

func (h styledHandler) WithGroup(name string) slog.Handler {
	h.grouped = h.grouped || name != ""
	h.Handler = h.Handler.WithGroup(name)
	return h
}

func (h styledHandler) Handle(ctx context.Context, r slog.Record) error {
	var line bytes.Buffer
	fmt.Fprintf(&line, "%s[%s]%s ", lightGray, r.Time.Format("15:04:05.000"), reset)
	if h.app != "" {
		fmt.Fprintf(&line, "%s%s%s ", blue, h.app, reset)
	}
	if h.version != "" {
		fmt.Fprintf(&line, "%s%s%s ", yellow, h.version, reset)
	}
	fmt.Fprintf(&line, "%s%s:%s %s%s%s", levelColor(r.Level), r.Level, reset, white, r.Message, reset)

	h.attrs.Lock()
	defer h.attrs.Unlock()
	defer h.attrs.Reset()
	if err := h.Handler.Handle(ctx, r); err != nil {
		return err
	}
	if fields := bytes.TrimSpace(h.attrs.Bytes()); !bytes.Equal(fields, []byte("{}")) {
		line.WriteString(" " + darkGray)
		if err := json.Indent(&line, fields, "", "  "); err != nil {
			return err
		}
		line.WriteString(reset)
	}
	line.WriteByte('\n')
	_, err := line.WriteTo(h.dst)
	return err
}
