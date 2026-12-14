package task

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

type SortField struct {
	Name string
	Desc bool
}

func sortable(name string) bool {
	switch name {
	case "title", "completed", "created_at", "updated_at":
		return true
	default:
		return false
	}
}

var errSort = errors.New("sort must contain distinct task fields, optionally prefixed with -")

func parseList(raw string, defaultLimit int) (ListOptions, error) {
	opts := ListOptions{Limit: defaultLimit}
	query, err := url.ParseQuery(raw)
	if err != nil {
		return opts, errors.New("invalid query string")
	}
	for key, values := range query {
		if len(values) != 1 {
			return opts, errors.New("query parameters must not repeat")
		}
		switch key {
		case "limit":
			opts.Limit, err = strconv.Atoi(values[0])
			if err != nil || opts.Limit < 1 || opts.Limit > 100 {
				return opts, errors.New("limit must be between 1 and 100")
			}
		case "offset":
			opts.Offset, err = strconv.Atoi(values[0])
			if err != nil || opts.Offset < 0 {
				return opts, errors.New("offset must be nonnegative")
			}
		case "sort":
			seen := map[string]bool{}
			for token := range strings.SplitSeq(values[0], ",") {
				name, desc := strings.CutPrefix(token, "-")
				if !sortable(name) || seen[name] {
					return opts, errSort
				}
				seen[name] = true
				opts.Sort = append(opts.Sort, SortField{Name: name, Desc: desc})
			}
		default:
			return opts, errors.New("unknown query parameter")
		}
	}
	if len(opts.Sort) == 0 {
		opts.Sort = []SortField{{Name: "created_at", Desc: true}}
	}
	return opts, nil
}
