package task

import (
	"errors"
	"strings"

	"github.com/jasonsites/go-starter-kit/internal/httpapi"
)

type listOptions struct {
	Limit, Offset int
	Sort          []sortField
}

type sortField struct {
	Name string
	Desc bool
}

func defaultSort() []sortField {
	return []sortField{{Name: "created_at", Desc: true}}
}

func sortable(name string) bool {
	switch name {
	case "title", "completed", "created_at", "updated_at":
		return true
	default:
		return false
	}
}

var errSort = errors.New("Sort must contain distinct task fields, optionally prefixed with -")

func parseList(raw string, defaultLimit int) (listOptions, error) {
	q, limit, offset, err := httpapi.Query(raw, defaultLimit, "sort")
	opts := listOptions{Limit: limit, Offset: offset}
	if err != nil {
		return opts, err
	}
	if !q.Has("sort") {
		opts.Sort = defaultSort()
		return opts, nil
	}
	seen := map[string]bool{}
	for token := range strings.SplitSeq(q.Get("sort"), ",") {
		name, desc := strings.CutPrefix(token, "-")
		if !sortable(name) || seen[name] {
			return opts, errSort
		}
		seen[name] = true
		opts.Sort = append(opts.Sort, sortField{Name: name, Desc: desc})
	}
	return opts, nil
}
