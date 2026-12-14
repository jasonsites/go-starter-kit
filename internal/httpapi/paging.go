package httpapi

import (
	"errors"
	"net/url"
	"strconv"
)

// Query rejects repeated and unknown parameters before interpreting pagination.
func Query(raw string, defaultLimit int, extra string) (url.Values, int, int, error) {
	q, err := url.ParseQuery(raw)
	if err != nil {
		return nil, 0, 0, errors.New("Invalid query string")
	}
	limit, offset := defaultLimit, 0
	for key, values := range q {
		if len(values) != 1 {
			return nil, 0, 0, errors.New("Query parameters must not repeat")
		}
		switch key {
		case "limit":
			limit, err = strconv.Atoi(values[0])
			if err != nil || limit < 1 || limit > 100 {
				return nil, 0, 0, errors.New("Limit must be between 1 and 100")
			}
		case "offset":
			offset, err = strconv.Atoi(values[0])
			if err != nil || offset < 0 {
				return nil, 0, 0, errors.New("Offset must be nonnegative")
			}
		default:
			if extra == "" || key != extra {
				return nil, 0, 0, errors.New("Unknown query parameter")
			}
		}
	}
	return q, limit, offset, nil
}
