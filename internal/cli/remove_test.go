package cli

import (
	"strings"
	"testing"
)

func TestRemoveNotFound(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run([]string{"remove", "-y", "ghost"})
	if code != ExitError {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stderr.String(), `"ghost" not found`) {
		t.Errorf("wrong message: %s", env.stderr.String())
	}
}

func TestRemoveNotRunningConfirm(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.prompt.confirmValue = true

	code := env.app.Run([]string{"remove", "api"})
	if code != ExitOK {
		t.Fatalf("code = %d, stderr=%s", code, env.stderr.String())
	}
	if len(env.prompt.confirmCalls) != 1 || !strings.Contains(env.prompt.confirmCalls[0], `Remove profile "api"`) {
		t.Errorf("wrong question: %v", env.prompt.confirmCalls)
	}
	profiles, _ := env.store.Load()
	if len(profiles) != 0 {
		t.Errorf("profile should have been removed")
	}
}

func TestRemoveNotRunningDecline(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.prompt.confirmValue = false

	code := env.app.Run([]string{"remove", "api"})
	if code != ExitCancelled {
		t.Fatalf("code = %d, want %d", code, ExitCancelled)
	}
	profiles, _ := env.store.Load()
	if len(profiles) != 1 {
		t.Errorf("profile should not have been removed")
	}
}

func TestRemoveRunningConfirm(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.tmux.sessions["api"] = true
	env.prompt.confirmValue = true

	code := env.app.Run([]string{"remove", "api"})
	if code != ExitOK {
		t.Fatalf("code = %d, stderr=%s", code, env.stderr.String())
	}
	if len(env.tmux.killCalls) != 1 || env.tmux.killCalls[0] != "api" {
		t.Errorf("KillSession was not called: %v", env.tmux.killCalls)
	}
	if !strings.Contains(env.prompt.confirmCalls[0], "is running") {
		t.Errorf("wrong question: %v", env.prompt.confirmCalls)
	}
	profiles, _ := env.store.Load()
	if len(profiles) != 0 {
		t.Errorf("profile should have been removed")
	}
}

func TestRemoveYesFlag(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.tmux.sessions["api"] = true

	code := env.app.Run([]string{"remove", "-y", "api"})
	if code != ExitOK {
		t.Fatalf("code = %d, stderr=%s", code, env.stderr.String())
	}
	if len(env.prompt.confirmCalls) != 0 {
		t.Errorf("there should be no confirmation prompt with -y")
	}
	if len(env.tmux.killCalls) != 1 {
		t.Errorf("session should have been closed")
	}
	profiles, _ := env.store.Load()
	if len(profiles) != 0 {
		t.Errorf("profile should have been removed")
	}
}

func TestRemoveNoTTYNoYes(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.isTTY = false

	code := env.app.Run([]string{"remove", "api"})
	if code != ExitError {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stderr.String(), "use -y") {
		t.Errorf("wrong message: %s", env.stderr.String())
	}
}

func TestRemoveViaSelect(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")
	env.prompt.selectValue = "api"
	env.prompt.confirmValue = true

	code := env.app.Run([]string{"remove"})
	if code != ExitOK {
		t.Fatalf("code = %d, stderr=%s", code, env.stderr.String())
	}
	if len(env.prompt.selectCalls) != 1 {
		t.Errorf("expected a Select call")
	}
	profiles, _ := env.store.Load()
	if len(profiles) != 0 {
		t.Errorf("profile should have been removed")
	}
}

func TestParseInterspersedRmVariants(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "")

	code := env.app.Run([]string{"rm", "api", "-y"})
	if code != ExitOK {
		t.Fatalf("rm api -y: code = %d, stderr=%s", code, env.stderr.String())
	}
}
