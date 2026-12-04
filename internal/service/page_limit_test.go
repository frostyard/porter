package service

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/frostyard/porter/api"
	"github.com/frostyard/porter/internal/thread"
)

// listPage is one List entry point's answer, normalized so that both can
// be checked the same way: the ids in the order the service returns them,
// whether older items exist, and whether the list is a non-nil slice.
type listPage struct {
	ids   []int64
	more  bool
	empty bool
}

// entryPoint is one List handler over a store.
type entryPoint struct {
	name string
	// newestFirst says the handler answers newest first, so the oldest id
	// of a page is its last one; otherwise the oldest is the first.
	newestFirst bool
	list        func(ctx context.Context, store *thread.Store, before, limit int64) (listPage, error)
}

// listEntryPoints are the two List handlers that share the page limit.
var listEntryPoints = []entryPoint{
	{
		name: "thread.list",
		list: func(ctx context.Context, store *thread.Store, before, limit int64) (listPage, error) {
			s := &Thread{store: store}
			r, err := s.List(ctx, &api.ThreadListParams{Before: before, Limit: limit})
			if err != nil {
				return listPage{}, err
			}
			ids := make([]int64, len(r.Turns))
			for i, t := range r.Turns {
				ids[i] = t.ID
			}
			return listPage{ids: ids, more: r.More, empty: r.Turns != nil}, nil
		},
	},
	{
		name:        "activity.list",
		newestFirst: true,
		list: func(ctx context.Context, store *thread.Store, before, limit int64) (listPage, error) {
			s := &Activity{store: store}
			r, err := s.List(ctx, &api.ActivityListParams{Before: before, Limit: limit})
			if err != nil {
				return listPage{}, err
			}
			ids := make([]int64, len(r.Entries))
			for i, e := range r.Entries {
				ids[i] = e.ID
			}
			return listPage{ids: ids, more: r.More, empty: r.Entries != nil}, nil
		},
	},
}

// seedStore returns a store with n turns and n Activity entries, ids 1 to
// n in each, where 1 is the oldest.
func seedStore(t *testing.T, n int) *thread.Store {
	t.Helper()
	ctx := t.Context()
	store, err := thread.Open(ctx, filepath.Join(t.TempDir(), "thread.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	for i := 1; i <= n; i++ {
		if _, err := store.Add(ctx, api.Turn{Role: api.RoleOwner, Text: fmt.Sprintf("turn %d", i), Done: true}); err != nil {
			t.Fatalf("add turn %d: %v", i, err)
		}
		if _, err := store.AddEntry(ctx, api.Entry{Kind: api.EntryRun, Routine: "r", OK: true, Text: fmt.Sprintf("entry %d", i)}); err != nil {
			t.Fatalf("add entry %d: %v", i, err)
		}
	}
	return store
}

// apiErrOf returns err as an api error, failing when it is not one.
func apiErrOf(t *testing.T, err error) *api.Error {
	t.Helper()
	var e *api.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not an api error", err, err)
	}
	return e
}

// wantIDs is the ids a page holds for want items, in the handler's order,
// counting down from newest.
func wantIDs(newestFirst bool, newest, count int) []int64 {
	ids := make([]int64, count)
	for i := range ids {
		if newestFirst {
			ids[i] = int64(newest - i)
		} else {
			ids[i] = int64(newest - count + 1 + i)
		}
	}
	return ids
}

func equalIDs(got, want []int64) bool {
	return fmt.Sprint(got) == fmt.Sprint(want)
}

// Both List handlers answer 50 for no limit, accept 1 and 200, and reject
// -1 and 201 with the same code and message before touching the store.
func TestListPageLimit(t *testing.T) {
	ctx := t.Context()
	// 250 items tell 50 and 200 apart, and leave older items on every page.
	const seeded = 250
	cases := []struct {
		name      string
		limit     int64
		wantCount int
		wantErr   bool
		wantMore  bool
	}{
		{name: "zero is 50", limit: 0, wantCount: 50, wantMore: true},
		{name: "the minimum", limit: 1, wantCount: 1, wantMore: true},
		{name: "the maximum", limit: 200, wantCount: 200, wantMore: true},
		{name: "below the minimum", limit: -1, wantErr: true},
		{name: "above the maximum", limit: 201, wantErr: true},
	}
	for _, ep := range listEntryPoints {
		t.Run(ep.name, func(t *testing.T) {
			store := seedStore(t, seeded)
			for _, c := range cases {
				t.Run(c.name, func(t *testing.T) {
					page, err := ep.list(ctx, store, 0, c.limit)
					if c.wantErr {
						if err == nil {
							t.Fatalf("limit %d: no error, want %d items", c.limit, api.CodeInvalidParams)
						}
						e := apiErrOf(t, err)
						if e.Code != api.CodeInvalidParams {
							t.Errorf("limit %d: code %d, want %d", c.limit, e.Code, api.CodeInvalidParams)
						}
						if got, want := e.Message, "limit must be 1 to 200"; got != want {
							t.Errorf("limit %d: message %q, want %q", c.limit, got, want)
						}
						return
					}
					if err != nil {
						t.Fatalf("limit %d: %v", c.limit, err)
					}
					if got := len(page.ids); got != c.wantCount {
						t.Errorf("limit %d: %d items, want %d", c.limit, got, c.wantCount)
					}
					if !page.empty {
						t.Errorf("limit %d: list is a nil slice, want an empty one", c.limit)
					}
					if page.more != c.wantMore {
						t.Errorf("limit %d: more = %t, want %t", c.limit, page.more, c.wantMore)
					}
					if want := wantIDs(ep.newestFirst, seeded, c.wantCount); !equalIDs(page.ids, want) {
						t.Errorf("limit %d: ids %v, want %v", c.limit, page.ids, want)
					}
				})
			}
		})
	}
}

// Both handlers reject a bad limit before they reach the store: the store
// is closed, so a request that got past the check would answer its error.
func TestListPageLimitBeforeTheStore(t *testing.T) {
	ctx := t.Context()
	store := seedStore(t, 1)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	for _, ep := range listEntryPoints {
		for _, limit := range []int64{-1, 201} {
			page, err := ep.list(ctx, store, 0, limit)
			if err == nil {
				t.Fatalf("%s limit %d: no error over a closed store, want %d", ep.name, limit, api.CodeInvalidParams)
			}
			if got := apiErrOf(t, err).Code; got != api.CodeInvalidParams {
				t.Errorf("%s limit %d: code %d, want %d", ep.name, limit, got, api.CodeInvalidParams)
			}
			if page.ids != nil {
				t.Errorf("%s limit %d: a list with an error", ep.name, limit)
			}
		}
	}
}

// Both handlers page from an explicit before cursor: the page holds the
// next older items, none of the previous page, in the handler's order, and
// more says whether any older item is left.
func TestListBeforeCursorPagination(t *testing.T) {
	ctx := t.Context()
	const seeded = 120
	for _, ep := range listEntryPoints {
		t.Run(ep.name, func(t *testing.T) {
			store := seedStore(t, seeded)
			first, err := ep.list(ctx, store, 0, 50)
			if err != nil {
				t.Fatal(err)
			}
			if want := wantIDs(ep.newestFirst, seeded, 50); !equalIDs(first.ids, want) {
				t.Fatalf("first page ids %v, want %v", first.ids, want)
			}
			if !first.more {
				t.Error("first page: more = false, want true")
			}
			// The cursor is the oldest id of the page, in either order.
			before := first.ids[0]
			if ep.newestFirst {
				before = first.ids[len(first.ids)-1]
			}
			second, err := ep.list(ctx, store, before, 50)
			if err != nil {
				t.Fatal(err)
			}
			if want := wantIDs(ep.newestFirst, int(before-1), 50); !equalIDs(second.ids, want) {
				t.Errorf("second page ids %v, want %v", second.ids, want)
			}
			for _, id := range second.ids {
				if id >= before {
					t.Errorf("second page holds id %d, not below the cursor %d", id, before)
				}
			}
			if !second.more {
				t.Error("second page: more = false, want true")
			}
			last, err := ep.list(ctx, store, 1, 50)
			if err != nil {
				t.Fatal(err)
			}
			if len(last.ids) != 0 || last.more {
				t.Errorf("page before the oldest: %v more=%t, want no ids and more=false", last.ids, last.more)
			}
			if !last.empty {
				t.Error("page before the oldest: list is a nil slice, want an empty one")
			}
		})
	}
}

// An empty store answers an empty list, not null, with more false.
func TestListPageLimitEmptyStore(t *testing.T) {
	ctx := t.Context()
	store := seedStore(t, 0)
	for _, ep := range listEntryPoints {
		t.Run(ep.name, func(t *testing.T) {
			page, err := ep.list(ctx, store, 0, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.ids) != 0 || page.more {
				t.Errorf("%v more=%t, want no ids and more=false", page.ids, page.more)
			}
			if !page.empty {
				t.Error("list is a nil slice, want an empty one")
			}
		})
	}
	threads, err := (&Thread{store: store}).List(ctx, &api.ThreadListParams{})
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, threads, `{"turns":[],"more":false}`)
	activity, err := (&Activity{store: store}).List(ctx, &api.ActivityListParams{})
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, activity, `{"entries":[],"more":false}`)
}

// assertJSON checks v encodes to want.
func assertJSON(t *testing.T, v any, want string) {
	t.Helper()
	payload, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(payload); got != want {
		t.Errorf("JSON = %s, want %s", got, want)
	}
}

// A store failure reaches the caller unchanged, not as invalid params.
func TestListStoreError(t *testing.T) {
	ctx := t.Context()
	store := seedStore(t, 5)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	for _, ep := range listEntryPoints {
		page, err := ep.list(ctx, store, 0, 0)
		if err == nil {
			t.Fatalf("%s: no error over a closed store", ep.name)
		}
		var e *api.Error
		if errors.As(err, &e) && e.Code == api.CodeInvalidParams {
			t.Errorf("%s: a store error answered as invalid params: %v", ep.name, err)
		}
		if page.ids != nil {
			t.Errorf("%s: a list with an error", ep.name)
		}
	}
}
