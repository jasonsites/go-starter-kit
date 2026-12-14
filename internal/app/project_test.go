package app_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jasonsites/go-starter-kit/internal/app"
	"github.com/jasonsites/go-starter-kit/internal/modules/task"
)

type projectResponse struct {
	ID    uuid.UUID   `json:"id"`
	Name  string      `json:"name"`
	Tasks []task.Task `json:"tasks"`
}

func TestProjectTasks(t *testing.T) {
	limit := 1
	h := testApp(t, uuid.NewV7, func() int { return limit })
	w := request(t, h, "POST", "/projects", `{"name":"  Launch  ","tasks":[{"title":"  Design  "},{"title":"Ship","completed":true}]}`, 201)
	var created projectResponse
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.Name != "Launch" || len(created.Tasks) != 2 || created.Tasks[0].Title != "Design" || !created.Tasks[1].Completed {
		t.Fatalf("Create: %s", w.Body)
	}
	path := w.Header().Get("Location")
	if created.ID == uuid.Nil || path != "/projects/"+created.ID.String() {
		t.Fatalf("Unexpected project location %s", path)
	}
	for _, item := range created.Tasks {
		if item.ProjectID == nil || *item.ProjectID != created.ID {
			t.Fatalf("Incorrect project: %+v", item)
		}
		request(t, h, "GET", "/tasks/"+item.ID.String(), "", 200)
	}
	request(t, h, "POST", path+"/tasks", `{"title":"Review"}`, 201)
	request(t, h, "POST", "/tasks", `{"title":"Standalone"}`, 201)
	other := request(t, h, "POST", "/projects", `{"name":"Other","tasks":[{"title":"Unrelated"}]}`, 201)
	request(t, h, "GET", other.Header().Get("Location")+"?include=tasks", "", 200)
	w = request(t, h, "GET", path, "", 200)
	if strings.Contains(w.Body.String(), `"tasks"`) {
		t.Fatalf("Unexpected expansion: %s", w.Body)
	}

	checkPage := func(query string, count int) {
		t.Helper()
		w := request(t, h, "GET", path+"?include=tasks"+query, "", 200)
		var result projectResponse
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Tasks == nil || len(result.Tasks) != count {
			t.Fatalf("Expansion: %s", w.Body)
		}
		for _, item := range result.Tasks {
			if item.ProjectID == nil || *item.ProjectID != created.ID {
				t.Fatalf("Project boundary crossed: %s", w.Body)
			}
		}
	}
	checkPage("", 1)
	limit = 20
	checkPage("", 3)
	checkPage("&limit=2&offset=2", 1)
	checkPage("&offset=3", 0)
	w = request(t, h, "GET", "/projects", "", 200)
	var projects []projectResponse
	if err := json.Unmarshal(w.Body.Bytes(), &projects); err != nil || len(projects) != 2 {
		t.Fatalf("Project collection: %s", w.Body)
	}
	request(t, h, "GET", path+"?include=missing", "", 400)
	request(t, h, "GET", "/projects/"+uuid.NewString(), "", 404)
	request(t, h, "POST", "/projects/"+uuid.NewString()+"/tasks", `{"title":"Orphan"}`, 404)
}

func TestProjectRollback(t *testing.T) {
	calls := 0
	h := testApp(t, func() (uuid.UUID, error) {
		calls++
		if calls == 3 {
			return uuid.Nil, errors.New("Simulated ID failure")
		}
		return uuid.NewV7()
	}, func() int { return 20 })
	// The project and first task have been inserted when the second ID fails.
	w := request(t, h, "POST", "/projects", `{"name":"Release","tasks":[{"title":"First"},{"title":"Second"}]}`, 500)
	if calls != 3 || strings.Contains(w.Body.String(), "Simulated") {
		t.Fatalf("Unexpected failure response: %s, calls: %d", w.Body, calls)
	}
	w = request(t, h, "POST", "/projects", `{"name":"Release","tasks":[{"title":"First"},{"title":"  "}]}`, 400)
	if !strings.Contains(w.Body.String(), `"pointer":"/tasks/1/title"`) {
		t.Fatal(w.Body)
	}
	for _, path := range []string{"/projects", "/tasks"} {
		w = request(t, h, "GET", path, "", 200)
		if strings.TrimSpace(w.Body.String()) != "[]" {
			t.Fatalf("Partial writes at %s: %s", path, w.Body)
		}
	}
	request(t, h, "POST", "/projects", `{"name":"Next attempt"}`, 201)
}

func TestProjectValidation(t *testing.T) {
	h := app.New(app.Dependencies{DefaultLimit: func() int { return 20 }}).Handler()
	for body, pointer := range map[string]string{
		`{"name":"Launch","tasks":[{"title":123}]}`:                                         "/tasks/0/title",
		`{"name":"Launch","tasks":[{"title":"Review"},{"title":"Ship","completed":"yes"}]}`: "/tasks/1/completed",
		`{"name":"Launch","tasks":[{"title":"Review","unknown":1}]}`:                        "/tasks/0",
	} {
		w := request(t, h, "POST", "/projects", body, 400)
		if !strings.Contains(w.Body.String(), `"pointer":"`+pointer+`"`) {
			t.Fatalf("Expected %s, got %s", pointer, w.Body)
		}
	}
	for _, body := range []string{`{}`, `{"name":"  "}`, `{"name":"bad\u0000"}`, `{"name":"ok","tasks":[` + strings.Repeat(`{},`, 100) + `{}]}`} {
		request(t, h, "POST", "/projects", body, 400)
	}
	for _, path := range []string{"/projects/bad-id", "/projects?limit=0", "/projects?sort=name", "/projects?offset=-1", "/projects/" + uuid.NewString() + "?limit=1"} {
		request(t, h, "GET", path, "", 400)
	}
}
