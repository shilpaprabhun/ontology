package graph

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

const DefaultPageSize = 20
const MaxPageSize = 100

type cursorKey struct {
	Field  string    `json:"f"`
	Parent string    `json:"p,omitempty"`
	ID     string    `json:"i"`
	Time   time.Time `json:"t,omitzero"`
}

func pageInput(field, parent string, limit *int, cursor *string) (int, cursorKey, error) {
	size := DefaultPageSize
	if limit != nil {
		size = *limit
	}
	if size < 1 || size > MaxPageSize {
		return 0, cursorKey{}, graphqlError("limit must be between 1 and 100.", "BAD_USER_INPUT")
	}
	key := cursorKey{Field: field, Parent: parent}
	if cursor == nil {
		return size, key, nil
	}
	if len(*cursor) > 2048 {
		return 0, cursorKey{}, graphqlError("Invalid pagination cursor.", "BAD_USER_INPUT")
	}
	key = cursorKey{}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(*cursor)
	if err != nil || json.Unmarshal(raw, &key) != nil || key.Field != field || key.Parent != parent ||
		key.ID == "" || (field == "customerOrders" && key.Time.IsZero()) ||
		(field != "customerOrders" && !key.Time.IsZero()) {
		return 0, cursorKey{}, graphqlError("Invalid pagination cursor.", "BAD_USER_INPUT")
	}
	return size, key, nil
}

func trimPage[T any](rows []T, size int, key func(T) cursorKey) ([]T, *string) {
	if len(rows) <= size {
		return rows, nil
	}
	data, err := json.Marshal(key(rows[size-1]))
	if err != nil {
		panic(err)
	}
	next := base64.RawURLEncoding.EncodeToString(data)
	return rows[:size], &next
}
