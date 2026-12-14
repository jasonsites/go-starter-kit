package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jasonsites/go-starter-kit/internal/app"
	"github.com/jasonsites/go-starter-kit/internal/task"
)

func database(t *testing.T) pgx.Tx {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL or run docker compose run --build --rm test")
	}
	ctx := t.Context()
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil || cfg.Database != "starter_test" {
		t.Fatal("expected a dedicated starter_test database")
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
	sql, err := os.ReadFile("../../database/migrations/000001_tasks.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, string(sql)); err != nil {
		t.Fatal(err)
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

func TestTaskLifecycle(t *testing.T) {
	id := uuid.MustParse("018f1397-d594-71cf-b2e6-f4ba2736de77")
	calls := 0
	h := app.NewHandler(app.Dependencies{
		DB:           database(t),
		NewID:        func() (uuid.UUID, error) { calls++; return id, nil },
		DefaultLimit: func() int { return 20 },
	})
	request(t, h, "GET", "/health", "", 204)
	request(t, h, "POST", "/tasks", `{"title":" "}`, 400)
	w := request(t, h, "POST", "/tasks", `{"title":"  Ship it  "}`, 201)
	path := "/tasks/" + id.String()
	if calls != 1 || w.Header().Get("Location") != path {
		t.Fatalf("unexpected generator calls or location: %d, %s", calls, w.Header())
	}
	w = request(t, h, "GET", path, "", 200)
	var record task.Task
	if err := json.Unmarshal(w.Body.Bytes(), &record); err != nil || record.ID != id || record.Title != "Ship it" || record.Completed {
		t.Fatalf("read: %s", w.Body)
	}
	request(t, h, "PUT", path, `{"title":"Shipped","completed":true}`, 200)
	w = request(t, h, "GET", "/tasks", "", 200)
	var list []task.Task
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0].Title != "Shipped" || !list[0].Completed {
		t.Fatalf("list: %s", w.Body)
	}
	request(t, h, "DELETE", path, "", 204)
	request(t, h, "GET", path, "", 404)
	request(t, h, "DELETE", path, "", 404)
	request(t, h, "PUT", path, `{"title":"Gone"}`, 404)
	request(t, h, "GET", "/tasks/bad-id", "", 400)
}

func TestTaskPaging(t *testing.T) {
	limit := 2
	h := app.NewHandler(app.Dependencies{DB: database(t), NewID: uuid.NewV7, DefaultLimit: func() int { return limit }})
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
	h := app.NewHandler(app.Dependencies{DefaultLimit: func() int { return 20 }})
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
