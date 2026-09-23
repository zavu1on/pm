package cli

import (
	"strings"
	"testing"

	"github.com/zavu1on/pm/internal/profile"
	"github.com/zavu1on/pm/internal/prompt"
)

func TestAddSuccess(t *testing.T) {
	env := newTestEnv(t)
	dir := t.TempDir()
	env.prompt.wizardResult = profile.Profile{
		Name: "api",
		Path: dir,
		Windows: []profile.Window{
			{Name: "claude", Command: "claude"},
			{Name: "shell"},
		},
	}

	code := env.app.Run([]string{"add"})
	if code != ExitOK {
		t.Fatalf("code = %d, stderr=%s", code, env.stderr.String())
	}

	profiles, err := env.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 1 || profiles[0].Name != "api" {
		t.Fatalf("profile was not saved: %+v", profiles)
	}
}

func TestAddCancelled(t *testing.T) {
	env := newTestEnv(t)
	env.prompt.wizardErr = prompt.ErrCancelled

	code := env.app.Run([]string{"add"})
	if code != ExitCancelled {
		t.Fatalf("code = %d, want %d", code, ExitCancelled)
	}
	profiles, err := env.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Fatalf("store should not have changed: %+v", profiles)
	}
}

func TestAddNoTTY(t *testing.T) {
	env := newTestEnv(t)
	env.isTTY = false

	code := env.app.Run([]string{"add"})
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	if !strings.Contains(env.stderr.String(), "interactive terminal") {
		t.Errorf("wrong message: %s", env.stderr.String())
	}
}
