package tests

import (
	"path/filepath"
	"reflect"
	"testing"

	. "uniclient/bootstrap"
)

func TestSupportedPlatformsDefaultMatchesRegistry(t *testing.T) {
	dir := t.TempDir()
	eng, err := Init(dir, filepath.Join(dir, "cache"), filepath.Join(dir, "downloads"), "testpw", nil)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer eng.Shutdown()
	got := SupportedPlatforms()
	if len(got) == 0 {
		t.Fatal("default config must offer all registered platforms")
	}
	seen := map[string]bool{}
	for _, p := range got {
		if seen[p] {
			t.Fatalf("duplicated platform %q in default set", p)
		}
		seen[p] = true
	}
	want := []string{"telegram", "matrix", "irc", "xmpp", "github", "bale", "deltachat", "teamspeak", "mumble"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("default supported platforms = %v, want %v (registry order preserved)", got, want)
	}
}

func TestSupportedPlatformsFilteredByConfig(t *testing.T) {
	dir := t.TempDir()
	eng, err := Init(dir, filepath.Join(dir, "cache"), filepath.Join(dir, "downloads"), "testpw", nil)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer eng.Shutdown()

	cfg := eng.Vault().Config()
	cfg.EnabledPlatforms = []string{"github", "matrix"}
	if err := eng.Vault().SetConfig(cfg); err != nil {
		t.Fatalf("SetConfig: %v", err)
	}
	got := SupportedPlatforms()
	want := []string{"matrix", "github"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("filtered supported platforms = %v, want %v (registration order preserved)", got, want)
	}
}

func TestSupportedPlatformsSkipsUnknownEntries(t *testing.T) {
	dir := t.TempDir()
	eng, err := Init(dir, filepath.Join(dir, "cache"), filepath.Join(dir, "downloads"), "testpw", nil)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer eng.Shutdown()

	cfg := eng.Vault().Config()
	cfg.EnabledPlatforms = []string{"matrix", "nope-not-registered"}
	if err := eng.Vault().SetConfig(cfg); err != nil {
		t.Fatalf("SetConfig: %v", err)
	}
	got := SupportedPlatforms()
	if !reflect.DeepEqual(got, []string{"matrix"}) {
		t.Fatalf("unknown entries must be dropped, got %v", got)
	}
}

func TestAddAccountRejectsDisabledPlatform(t *testing.T) {
	dir := t.TempDir()
	eng, err := Init(dir, filepath.Join(dir, "cache"), filepath.Join(dir, "downloads"), "testpw", nil)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer eng.Shutdown()

	cfg := eng.Vault().Config()
	cfg.EnabledPlatforms = []string{"matrix"}
	if err := eng.Vault().SetConfig(cfg); err != nil {
		t.Fatalf("SetConfig: %v", err)
	}
	id, err := eng.AddAccount("github", false)
	if err == nil {
		t.Fatalf("AddAccount for disabled platform must fail (got id %q)", id)
	}
}
