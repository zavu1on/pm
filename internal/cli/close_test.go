package cli

import (
	"strings"
	"testing"
)

func TestCloseNotFound(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run([]string{"close", "ghost"})
	if code != ExitError {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stderr.String(), `"ghost" not found`) {
		t.Errorf("wrong message: %s", env.stderr.String())
	}
}

func TestCloseNotRunning(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")

	code := env.app.Run([]string{"close", "api"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stdout.String(), "is not running") {
		t.Errorf("wrong message: %s", env.stdout.String())
	}
}

func TestCloseSuccess(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.tmux.sessions["api"] = true

	code := env.app.Run([]string{"close", "api"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stdout.String(), "closed") {
		t.Errorf("wrong message: %s", env.stdout.String())
	}
	if len(env.tmux.killCalls) != 1 {
		t.Errorf("KillSession should have been called")
	}
}

func TestCloseNoneRunningWithoutName(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")

	code := env.app.Run([]string{"close"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stdout.String(), "No running sessions") {
		t.Errorf("wrong message: %s", env.stdout.String())
	}
}

func TestCloseViaSelect(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.tmux.sessions["api"] = true
	env.prompt.selectValue = "api"

	code := env.app.Run([]string{"close"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if len(env.prompt.selectCalls) != 1 {
		t.Errorf("expected a Select call")
	}
	if len(env.tmux.killCalls) != 1 {
		t.Errorf("KillSession should have been called")
	}
}
