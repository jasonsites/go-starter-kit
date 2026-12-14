package logger_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jasonsites/go-starter-kit/config"
	"github.com/jasonsites/go-starter-kit/internal/logger"
	"github.com/jasonsites/go-starter-kit/internal/requestctx"
)

func TestStyledOutput(t *testing.T) {
	var out bytes.Buffer
	log := logger.New(&out, func() config.Logger { return config.Logger{Format: "styled"} }).
		With("app", "go-starter-kit", "version", "local", "pid", 42)
	when := time.Date(2026, 12, 13, 14, 32, 18, 42000000, time.UTC)
	r := slog.NewRecord(when, slog.LevelInfo, "Incoming request", 0)
	r.Add("method", "POST", "count", int64(9007199254740993))
	ctx := requestctx.With(t.Context(), requestctx.Identity{TraceID: "abc", TenantID: "123", UserID: "789"})
	if err := log.Handler().Handle(ctx, r); err != nil {
		t.Fatal(err)
	}
	want := "\x1b[37m[14:32:18.042]\x1b[0m \x1b[34mgo-starter-kit\x1b[0m \x1b[33mlocal\x1b[0m " +
		"\x1b[32mINFO:\x1b[0m \x1b[97mIncoming request\x1b[0m \x1b[90m" + `{
  "method": "POST",
  "count": 9007199254740993,
  "trace_id": "abc",
  "tenant_id": "123",
  "user_id": "789"
}` + "\x1b[0m\n"
	if got := out.String(); got != want {
		t.Fatalf("Got %q, want %q", got, want)
	}
}

func TestStyledLevels(t *testing.T) {
	var out bytes.Buffer
	log := logger.New(&out, func() config.Logger { return config.Logger{Format: "styled", Level: "debug"} })
	for level, color := range map[slog.Level]int{
		slog.LevelDebug: 37, slog.LevelInfo: 32, 2: 94,
		slog.LevelWarn: 93, slog.LevelError: 91, 12: 95,
	} {
		out.Reset()
		log.Log(t.Context(), level, "Ready")
		want := fmt.Sprintf("\x1b[%dm%s:\x1b[0m \x1b[97mReady\x1b[0m\n", color, level)
		if !strings.HasSuffix(out.String(), want) {
			t.Errorf("Unexpected %s output: %q", level, out.String())
		}
	}
}

func TestStyledConcurrentGroups(t *testing.T) {
	var out bytes.Buffer
	log := logger.New(&out, func() config.Logger { return config.Logger{Format: "styled"} }).
		With("app", "kit", "version", "test").WithGroup("http")
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			log.With("version", i).Info("Result", "index", i)
		})
	}
	wg.Wait()
	got := out.String()
	if strings.Count(got, "\x1b[34mkit\x1b[0m \x1b[33mtest\x1b[0m") != 32 {
		t.Fatal("Lost application metadata")
	}
	for i := range 32 {
		want := fmt.Sprintf(`{
  "http": {
    "version": %d,
    "index": %d
  }
}`, i, i)
		if strings.Count(got, want) != 1 {
			t.Errorf("Missing or duplicate record: %s", want)
		}
	}
}
