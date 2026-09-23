package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func testProfile(name string) Profile {
	return Profile{
		Name: name,
		Path: "/tmp/" + name,
		Windows: []Window{
			{Name: "claude", Command: "claude"},
			{Name: "shell"},
		},
	}
}

func TestStoreLoadMissingFile(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles.json"))
	profiles, err := s.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(profiles) != 0 {
		t.Fatalf("expected an empty list, got %v", profiles)
	}
}

func TestStoreSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles.json"))

	p1 := testProfile("api")
	p2 := testProfile("web")

	if err := s.Save([]Profile{p1, p2}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(loaded))
	}
	if loaded[0].Name != "api" || loaded[1].Name != "web" {
		t.Fatalf("wrong order/content: %+v", loaded)
	}
}

func TestStoreLoadBrokenJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profiles.json")
	broken := []byte(`{"version": 1, "profiles": [`)
	if err := os.WriteFile(path, broken, 0o644); err != nil {
		t.Fatal(err)
	}

	s := NewStore(path)
	_, err := s.Load()
	if err == nil {
		t.Fatal("expected an error for broken JSON")
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(broken) {
		t.Fatal("the file should not change on a load error")
	}
}

func TestStoreLoadUnknownVersion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profiles.json")
	content := []byte(`{"version": 99, "profiles": []}`)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}

	s := NewStore(path)
	if _, err := s.Load(); err == nil {
		t.Fatal("expected an error for an unknown version")
	}
}

func TestStoreLoadInvalidProfile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profiles.json")
	content := []byte(`{"version": 1, "profiles": [{"name": "bad name", "path": "/tmp/x", "windows": [{"name":"a"}]}]}`)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}

	s := NewStore(path)
	_, err := s.Load()
	if err == nil {
		t.Fatal("expected an error for an invalid profile in the file")
	}
}

func TestStoreAddDuplicate(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles.json"))

	if err := s.Add(testProfile("api")); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := s.Add(testProfile("api")); err == nil {
		t.Fatal("expected an error when adding a duplicate")
	}
}

func TestStoreRemoveNotFound(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles.json"))

	if err := s.Remove("ghost"); err == nil {
		t.Fatal("expected an error when removing a nonexistent profile")
	}
}

func TestStoreRemove(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles.json"))

	if err := s.Add(testProfile("api")); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove("api"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	profiles, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Fatalf("expected an empty list after removal, got %v", profiles)
	}
}

func TestStoreSaveLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles.json"))

	if err := s.Save([]Profile{testProfile("api")}); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "profiles.json" {
		t.Fatalf("the directory should contain no stray files: %v", entries)
	}
}

func TestStorePathAndGet(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profiles.json")
	s := NewStore(path)

	if s.Path() != path {
		t.Fatalf("Path() = %q, want %q", s.Path(), path)
	}

	if err := s.Add(testProfile("api")); err != nil {
		t.Fatal(err)
	}

	p, ok, err := s.Get("api")
	if err != nil {
		t.Fatal(err)
	}
	if !ok || p.Name != "api" {
		t.Fatalf("expected to find profile api, got %+v, ok=%v", p, ok)
	}

	_, ok, err = s.Get("ghost")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("a nonexistent profile should not be found")
	}
}

func TestConfigPathPriority(t *testing.T) {
	env := map[string]string{}
	getenv := func(k string) string { return env[k] }

	env["HOME"] = "/home/user"
	path, err := ConfigPath(getenv)
	if err != nil {
		t.Fatal(err)
	}
	if path != "/home/user/.config/pm/profiles.json" {
		t.Fatalf("wrong default path: %s", path)
	}

	env["XDG_CONFIG_HOME"] = "/xdg/config"
	path, err = ConfigPath(getenv)
	if err != nil {
		t.Fatal(err)
	}
	if path != "/xdg/config/pm/profiles.json" {
		t.Fatalf("wrong path for XDG_CONFIG_HOME: %s", path)
	}

	env["PM_CONFIG"] = "/custom/profiles.json"
	path, err = ConfigPath(getenv)
	if err != nil {
		t.Fatal(err)
	}
	if path != "/custom/profiles.json" {
		t.Fatalf("wrong path for PM_CONFIG: %s", path)
	}
}
