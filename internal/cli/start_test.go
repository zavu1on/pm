package cli

import (
	"strings"
	"testing"
)

func TestStartNotFound(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run([]string{"start", "ghost"})
	if code != ExitError {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stderr.String(), `"ghost" not found`) {
		t.Errorf("wrong message: %s", env.stderr.String())
	}
}

func TestStartTmuxUnavailable(t *testing.T) {
	env := newTestEnv(t)
	env.tmux.available = false
	code := env.app.Run([]string{"start", "api"})
	if code != ExitError {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stderr.String(), "tmux not found") {
		t.Errorf("wrong message: %s", env.stderr.String())
	}
}

func TestStartMissingDir(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "/nonexistent/path/for/pm/test")

	code := env.app.Run([]string{"start", "api"})
	if code != ExitError {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stderr.String(), "does not exist") {
		t.Errorf("wrong message: %s", env.stderr.String())
	}
}

func TestStartNewSession(t *testing.T) {
	env := newTestEnv(t)
	p := addProfile(t, env.store, "api", "")

	code := env.app.Run([]string{"start", "api"})
	if code != ExitOK {
		t.Fatalf("code = %d, stderr=%s", code, env.stderr.String())
	}
	if len(env.tmux.createCalls) != 1 || env.tmux.createCalls[0].Name != p.Name {
		t.Errorf("CreateSession not called correctly: %+v", env.tmux.createCalls)
	}
	if len(env.tmux.attachCalls) != 1 || env.tmux.attachCalls[0] != "api" {
		t.Errorf("Attach not called: %v", env.tmux.attachCalls)
	}
}

func TestStartExistingSession(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.tmux.sessions["api"] = true

	code := env.app.Run([]string{"start", "api"})
	if code != ExitOK {
		t.Fatalf("code = %d, stderr=%s", code, env.stderr.String())
	}
	if len(env.tmux.createCalls) != 0 {
		t.Errorf("CreateSession should not be called for an existing session")
	}
	if len(env.tmux.attachCalls) != 1 {
		t.Errorf("Attach should have been called")
	}
}

func TestStartViaSelect(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.prompt.selectValue = "api"

	code := env.app.Run([]string{"start"})
	if code != ExitOK {
		t.Fatalf("code = %d, stderr=%s", code, env.stderr.String())
	}
	if len(env.prompt.selectCalls) != 1 {
		t.Errorf("expected a Select call")
	}
	if len(env.tmux.attachCalls) != 1 {
		t.Errorf("Attach should have been called")
	}
}
