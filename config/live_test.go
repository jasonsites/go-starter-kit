package config_test

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jasonsites/go-starter-kit/config"
	"github.com/jasonsites/go-starter-kit/internal/logger"
)

type messages chan string

func (m messages) Write(p []byte) (int, error) { m <- string(p); return len(p), nil }

func TestLiveSettings(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/starter_test")
	for _, key := range []string{"HTTP_ADDR", "HTTP_DEFAULT_LIMIT", "LOGGER_LEVEL", "LOGGER_FORMAT", "LOGGER_VERBOSE"} {
		t.Setenv(key, "")
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	save := func(text string) {
		t.Helper()
		if err := os.WriteFile(path+".tmp", []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(path+".tmp", path); err != nil {
			t.Fatal(err)
		}
	}
	events := make(messages, 20)
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(slog.New(slog.NewTextHandler(events, nil)))
	expect := func(message string) {
		t.Helper()
		select {
		case line := <-events:
			if !strings.Contains(line, message) {
				t.Fatalf("Wanted %q, got %s", message, line)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("Missing %s", message)
		}
	}
	save(`databaseURL="postgres://ignored/file"`)
	live, err := config.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	initial := live.Current()
	if initial.DatabaseURL != os.Getenv("DATABASE_URL") {
		t.Fatal("Environment did not override file")
	}
	var buf bytes.Buffer
	log := logger.New(&buf, func() config.Logger { return live.Current().Logger }).With("test", true)
	log.Debug("hidden")
	log.Info("first")
	if strings.Contains(buf.String(), "hidden") || !strings.Contains(buf.String(), `"msg":"first"`) || strings.Contains(buf.String(), "source") {
		t.Fatal(buf.String())
	}
	save(`logger.level="debug"
logger.format="text"
logger.verbose=true
http.addr="localhost:8000"
http.router.paging.defaultLimit=1`)
	expect("restart required")
	expect("configuration reloaded")
	current := live.Current()
	if current.HTTP.Addr != initial.HTTP.Addr || current.HTTP.Router.Paging.DefaultLimit != 1 {
		t.Fatal("Incorrect live settings")
	}
	buf.Reset()
	log.Debug("visible")
	if !strings.Contains(buf.String(), "msg=visible") || !strings.Contains(buf.String(), "source=") {
		t.Fatal(buf.String())
	}
	save(`logger.format="styled"
logger.verbose=true`)
	expect("configuration reloaded")
	buf.Reset()
	log.Info("Styled")
	if !strings.Contains(buf.String(), "\x1b[32mINFO:") || !strings.Contains(buf.String(), `"source": {`) || !strings.Contains(buf.String(), `"test": true`) {
		t.Fatal(buf.String())
	}
	current = live.Current()
	for _, bad := range []string{`logger.format="invalid"`, `logger.level="invalid"`, `logger.level=`, `http.router.paging.defaultLimit=101`} {
		save(bad)
		expect("Configuration rejected")
		if live.Current() != current {
			t.Fatal("Invalid edit replaced valid settings")
		}
	}
	save(`logger.level="warn"`)
	expect("configuration reloaded")
	if live.Current().Logger.Level != "warn" {
		t.Fatal("Did not recover after invalid change")
	}
	buf.Reset()
	log.Warn("Restored")
	if !strings.Contains(buf.String(), `"msg":"Restored"`) || strings.Contains(buf.String(), "\x1b") {
		t.Fatal(buf.String())
	}
}
