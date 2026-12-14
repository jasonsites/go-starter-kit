package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jasonsites/go-starter-kit/config"
	"github.com/jasonsites/go-starter-kit/internal/app"
	"github.com/jasonsites/go-starter-kit/internal/logger"
	"github.com/jasonsites/go-starter-kit/internal/modules/task"
	"github.com/jasonsites/go-starter-kit/internal/requestctx"
)

func database(t *testing.T) pgx.Tx {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("Set TEST_DATABASE_URL or run docker compose run --build --rm test")
	}
	ctx := t.Context()
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil || cfg.Database != "starter_test" {
		t.Fatal("Expected a dedicated starter_test database")
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := tx.Rollback(context.Background()); err != nil {
			t.Error(err)
		}
	})
	schema := pgx.Identifier{"test_" + uuid.NewString()}.Sanitize()
	if _, err := tx.Exec(ctx, "CREATE SCHEMA "+schema+"; SET LOCAL search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob("../../database/migrations/*.up.sql")
	if err != nil || len(paths) == 0 {
		t.Fatalf("Cannot find migrations: %v", err)
	}
	for _, path := range paths {
		sql, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	return tx
}

func request(t *testing.T, h http.Handler, method, path, body string, want int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body.String())
	}
	return w
}

// Use the production composition root, substituting only external dependencies.
func testApp(t *testing.T, newID func() (uuid.UUID, error), limit func() int) http.Handler {
	t.Helper()
	return app.New(app.Dependencies{DB: database(t), NewID: newID, DefaultLimit: limit}).Handler()
}

func TestTaskLifecycle(t *testing.T) {
	id := uuid.MustParse("018f1397-d594-71cf-b2e6-f4ba2736de77")
	calls := 0
	h := testApp(t, func() (uuid.UUID, error) { calls++; return id, nil }, func() int { return 20 })
	request(t, h, "GET", "/health", "", 204)
	request(t, h, "POST", "/tasks", `{"title":" "}`, 400)
	w := request(t, h, "POST", "/tasks", `{"title":"  Ship it  "}`, 201)
	path := "/tasks/" + id.String()
	if calls != 1 || w.Header().Get("Location") != path {
		t.Fatalf("Unexpected generator calls or location: %d, %s", calls, w.Header())
	}
	w = request(t, h, "GET", path, "", 200)
	var record task.Task
	if err := json.Unmarshal(w.Body.Bytes(), &record); err != nil || record.ID != id || record.Title != "Ship it" || record.Completed {
		t.Fatalf("Read: %s", w.Body)
	}
	request(t, h, "PUT", path, `{"title":"Shipped","completed":true}`, 200)
	w = request(t, h, "GET", "/tasks", "", 200)
	var list []task.Task
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0].Title != "Shipped" || !list[0].Completed {
		t.Fatalf("List: %s", w.Body)
	}
	request(t, h, "DELETE", path, "", 204)
	request(t, h, "GET", path, "", 404)
	request(t, h, "DELETE", path, "", 404)
	request(t, h, "PUT", path, `{"title":"Gone"}`, 404)
	request(t, h, "GET", "/tasks/bad-id", "", 400)
}

func TestTaskPaging(t *testing.T) {
	limit := 2
	h := testApp(t, uuid.NewV7, func() int { return limit })
	for _, body := range []string{`{"title":"B"}`, `{"title":"A"}`, `{"title":"Z","completed":true}`} {
		request(t, h, "POST", "/tasks", body, 201)
	}
	check := func(query string, want string) {
		t.Helper()
		w := request(t, h, "GET", "/tasks?"+query, "", 200)
		var items []task.Task
		if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
			t.Fatal(err)
		}
		var got string
		for _, item := range items {
			got += item.Title
		}
		if got != want {
			t.Fatalf("%s: want %s, got %s", query, want, got)
		}
	}
	check("sort=completed,-title", "BA")
	limit = 1
	check("sort=completed,-title", "B")
	check("sort=completed,-title&offset=1&limit=2", "AZ")
	request(t, h, "GET", "/tasks?sort=title,bad", "", 400)
}

func TestBadRequests(t *testing.T) {
	h := app.New(app.Dependencies{DefaultLimit: func() int { return 20 }}).Handler()
	for field, body := range map[string]string{"title": `{"title":123}`, "completed": `{"title":"valid","completed":"yes"}`} {
		w := request(t, h, "POST", "/tasks", body, 400)
		if !strings.Contains(w.Body.String(), `"pointer":"/`+field+`"`) {
			t.Fatal(w.Body)
		}
	}
	for _, body := range []string{`{"title":" "}`, `{}`, `{"title":"bad\u0000"}`} {
		w := request(t, h, "POST", "/tasks", body, 400)
		if !strings.Contains(w.Body.String(), `"pointer":"/title"`) {
			t.Fatal(w.Body)
		}
	}
	for _, body := range []string{`{`, `{"unknown":true}`, `{} {}`} {
		request(t, h, "POST", "/tasks", body, 400)
	}
}

func TestHTTPIdentity(t *testing.T) {
	var out bytes.Buffer
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(logger.New(&out, func() config.Logger { return config.Logger{Level: "info", Format: "json"} }))
	h := app.New(app.Dependencies{}).Handler()
	var group sync.WaitGroup
	var ids sync.Map
	for i := range 32 {
		group.Go(func() {
			id := requestctx.Identity{UserID: fmt.Sprint(i), TenantID: fmt.Sprint(i % 3)}
			ctx := requestctx.With(t.Context(), id)
			r := httptest.NewRequestWithContext(ctx, "GET", "/health", nil)
			r.Header.Set("X-Tenant-ID", "untrusted")
			r.Header.Set("X-User-ID", "untrusted")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			trace := w.Header().Get("X-Trace-ID")
			if _, ok := ids.LoadOrStore(trace, id); ok || trace == "" {
				t.Error("Missing or repeated trace")
			}
		})
	}
	group.Wait()
	lines := bytes.Split(bytes.TrimSpace(out.Bytes()), []byte("\n"))
	if len(lines) != 32 {
		t.Fatalf("Got %d log lines", len(lines))
	}
	for _, line := range lines {
		var event map[string]any
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatal(err)
		}
		id, ok := ids.LoadAndDelete(event["trace_id"])
		if !ok || id.(requestctx.Identity).TenantID != event["tenant_id"] || id.(requestctx.Identity).UserID != event["user_id"] {
			t.Fatalf("Unexpected context %s", line)
		}
	}
}
