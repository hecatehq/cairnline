package app

import (
	"encoding/json"
	"strconv"

	"github.com/hecatehq/cairnline/internal/core"
)

// Offset cursors are local to the same filtered list. A changing queue can
// shift between pages. Workers use claim_next for an atomic reservation.
func pagedSchema(schema json.RawMessage) json.RawMessage {
	var s map[string]any
	if err := json.Unmarshal(schema, &s); err != nil {
		panic(err)
	}
	props := s["properties"].(map[string]any)
	props["limit"] = map[string]any{"type": "integer", "minimum": 1, "maximum": 200, "default": 100}
	props["cursor"] = map[string]any{"type": "string", "pattern": "^[0-9]+$"}
	out, _ := json.Marshal(s)
	return out
}

func paginate[T any](raw json.RawMessage, items []T) ([]T, map[string]any, error) {
	input := struct {
		Limit  int     `json:"limit"`
		Cursor *string `json:"cursor"`
	}{Limit: 100}
	if len(raw) > 0 && json.Unmarshal(raw, &input) != nil || input.Limit < 1 || input.Limit > 200 {
		return nil, nil, core.ErrInvalid
	}
	start := 0
	if input.Cursor != nil {
		offset, err := strconv.ParseUint(*input.Cursor, 10, 31)
		if err != nil {
			return nil, nil, core.ErrInvalid
		}
		start = min(len(items), int(offset))
	}
	end := min(len(items), start+input.Limit)
	if items == nil {
		items = []T{}
	}
	page := map[string]any{"items": items[start:end]}
	if end < len(items) {
		page["next_cursor"] = strconv.Itoa(end)
	}
	return items[start:end], page, nil
}
