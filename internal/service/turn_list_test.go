package service

import (
	"encoding/json/v2"
	"path/filepath"
	"testing"

	"github.com/frostyard/porter/api"
	"github.com/frostyard/porter/internal/thread"
)

func TestEmptyTurnLists(t *testing.T) {
	ctx := t.Context()
	store, err := thread.Open(ctx, filepath.Join(t.TempDir(), "thread.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	service := &Thread{store: store}
	for name, query := range map[string]func() (*api.TurnList, error){
		"list": func() (*api.TurnList, error) {
			return service.List(ctx, &api.ThreadListParams{})
		},
		"search": func() (*api.TurnList, error) {
			return service.Search(ctx, &api.ThreadSearchParams{Query: "missing"})
		},
		"pending": func() (*api.TurnList, error) {
			return service.Pending(ctx, &api.ThreadPendingParams{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			result, err := query()
			if err != nil {
				t.Fatal(err)
			}
			if result.Turns == nil {
				t.Fatal("Turns is nil, want an empty slice")
			}
			payload, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := string(payload), `{"turns":[],"more":false}`; got != want {
				t.Errorf("JSON = %s, want %s", got, want)
			}
		})
	}
}
