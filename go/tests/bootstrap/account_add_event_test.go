package tests

import (
	"encoding/json"
	"path/filepath"
	"sync"
	"testing"
	. "uniclient/bootstrap"
)

type accountEventRecorder struct {
	mu   sync.Mutex
	seen [][]byte
}

func (r *accountEventRecorder) record(b []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seen = append(r.seen, b)
}

func (r *accountEventRecorder) hasAccountID(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, raw := range r.seen {
		var env struct {
			Type string `json:"type"`
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if json.Unmarshal(raw, &env) != nil || env.Type != "account_list" {
			continue
		}
		for _, a := range env.Data {
			if a.ID == id {
				return true
			}
		}
	}
	return false
}

func TestAddAccountPublishesAccountListEvent(t *testing.T) {
	dir := t.TempDir()
	rec := &accountEventRecorder{}
	eng, err := Init(dir, filepath.Join(dir, "cache"), filepath.Join(dir, "downloads"), "testpw", rec.record)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer eng.Shutdown()

	id, err := eng.AddAccount("telegram", false)
	if err != nil {
		t.Fatalf("AddAccount: %v", err)
	}
	if id == "" {
		t.Fatal("AddAccount returned empty id")
	}
	if !rec.hasAccountID(id) {
		t.Fatalf("no account_list event carried the new account %q through the subscriber callback (events: %d)", id, len(rec.seen))
	}
}
