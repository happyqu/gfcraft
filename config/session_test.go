package config

import (
	"context"
	"errors"
	"maps"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gsession"
)

type testSessionStore struct {
	gsession.StorageBase
	data   map[string]any
	writes int
	err    error
}

func (s *testSessionStore) GetSession(context.Context, string, time.Duration) (*gmap.StrAnyMap, error) {
	return gmap.NewStrAnyMapFrom(maps.Clone(s.data)), nil
}

func (s *testSessionStore) SetSession(_ context.Context, _ string, data *gmap.StrAnyMap, _ time.Duration) error {
	s.writes++
	if s.err != nil {
		return s.err
	}
	s.data = data.Map()
	return nil
}

func TestPersistSessionCommitsBeforeReturning(t *testing.T) {
	store := &testSessionStore{data: map[string]any{"custom": "value"}}
	manager := gsession.New(time.Minute, store)
	ctx := context.WithValue(t.Context(), sessionBindingKey{}, sessionBinding{manager: manager})
	r := &ghttp.Request{Request: httptest.NewRequestWithContext(ctx, "POST", "/", nil), Session: manager.New(ctx, "fixture")}
	values := map[string]any{"authenticated": true}
	unavailable := errors.New("session store unavailable")
	store.err = unavailable
	if err := PersistSession(r, values); !errors.Is(err, unavailable) {
		t.Fatalf("persist error = %v, want %v", err, unavailable)
	}
	if value, err := r.Session.Get("authenticated"); err != nil || !value.IsNil() {
		t.Fatalf("failed write changed the request session: %v, %v", value, err)
	}
	store.err = nil
	if err := PersistSession(r, values); err != nil {
		t.Fatal(err)
	}
	if store.data["authenticated"] != true || store.data["custom"] != "value" {
		t.Fatalf("persisted session = %v", store.data)
	}
	if err := r.Session.Close(); err != nil {
		t.Fatal(err)
	}
	if store.writes != 2 {
		t.Fatalf("writes = %d, want one attempt per persist", store.writes)
	}
}
