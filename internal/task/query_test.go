package task

import (
	"slices"
	"strings"
	"testing"
)

func TestListOptions(t *testing.T) {
	defaults, err := parseList("", 17)
	if err != nil || defaults.Limit != 17 || defaults.Offset != 0 || !slices.Equal(defaults.Sort, []SortField{{Name: "created_at", Desc: true}}) {
		t.Fatalf("%+v, %v", defaults, err)
	}
	actual, err := parseList("sort=completed,-title&offset=3&limit=2", 17)
	if err != nil || actual.Limit != 2 || actual.Offset != 3 || !slices.Equal(actual.Sort, []SortField{{Name: "completed"}, {Name: "title", Desc: true}}) {
		t.Fatalf("%+v, %v", actual, err)
	}
	for _, raw := range []string{"limit=-1", "limit=101", "limit=", "limit=0", "offset=-1", "offset=text", "limit=1&limit=2", "sort=title,-title", "sort=title,", "sort=missing", "sort=title%20DESC", "sort=%ZZ", "filter=x"} {
		if _, err := parseList(raw, 20); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}

func TestTitle(t *testing.T) {
	for _, title := range []string{"", " \t", "bad\x00title", strings.Repeat("t", 201)} {
		in := Input{Title: title}
		if in.normalize() != ErrTitle {
			t.Errorf("accepted %q", title)
		}
	}
	in := Input{Title: "  " + strings.Repeat("é", 200) + "  "}
	if in.normalize() != nil || in.Title != strings.Repeat("é", 200) {
		t.Fatal("unexpected normalization")
	}
}
