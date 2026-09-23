package cli

import (
	"strings"
	"testing"
)

func TestListEmpty(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run([]string{"list"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stdout.String(), "No profiles yet") {
		t.Errorf("wrong output: %s", env.stdout.String())
	}
}

func TestListWithProfiles(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "web", "")
	addProfile(t, env.store, "api", "")
	env.tmux.sessions["api"] = true

	code := env.app.Run([]string{"list"})
	if code != ExitOK {
		t.Fatalf("code = %d, stderr=%s", code, env.stderr.String())
	}
	out := env.stdout.String()
	if !strings.Contains(out, "api") || !strings.Contains(out, "web") {
		t.Errorf("output does not contain all profiles: %s", out)
	}
	if !strings.Contains(out, "running") || !strings.Contains(out, "stopped") {
		t.Errorf("output does not contain statuses: %s", out)
	}
	apiIdx := strings.Index(out, "api")
	webIdx := strings.Index(out, "web")
	if apiIdx > webIdx {
		t.Errorf("profiles should be sorted by name: %s", out)
	}
}

func TestListTmuxUnavailable(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.tmux.available = false

	code := env.app.Run([]string{"list"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stdout.String(), "?") {
		t.Errorf("expected status ?: %s", env.stdout.String())
	}
	if !strings.Contains(env.stderr.String(), "tmux not found") {
		t.Errorf("expected a warning in stderr: %s", env.stderr.String())
	}
}
