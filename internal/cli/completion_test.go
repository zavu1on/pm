package cli

import (
	"os"
	"strings"
	"testing"
)

func TestCompletionZsh(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run([]string{"completion", "zsh"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stdout.String(), "compdef _pm pm") {
		t.Errorf("wrong script: %s", env.stdout.String())
	}
}

func TestCompletionBashUnsupported(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run([]string{"completion", "bash"})
	if code != ExitUsage {
		t.Fatalf("code = %d, want %d", code, ExitUsage)
	}
}

func TestCompleteProfilesFormat(t *testing.T) {
	env := newTestEnv(t)
	addProfile(t, env.store, "api", "/home/user/api:v2")

	code := env.app.Run([]string{"__complete", "profiles"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	out := env.stdout.String()
	if !strings.Contains(out, `api:/home/user/api\:v2`) {
		t.Errorf("wrong format/escaping: %q", out)
	}
	if env.stderr.Len() != 0 {
		t.Errorf("stderr should be empty: %s", env.stderr.String())
	}
}

func TestCompleteProfilesBrokenConfig(t *testing.T) {
	env := newTestEnv(t)
	if err := os.WriteFile(env.store.Path(), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}

	code := env.app.Run([]string{"__complete", "profiles"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if env.stdout.Len() != 0 {
		t.Errorf("expected empty output with a broken config: %s", env.stdout.String())
	}
	if env.stderr.Len() != 0 {
		t.Errorf("stderr should be empty: %s", env.stderr.String())
	}
}

func TestCompleteHiddenNotInHelp(t *testing.T) {
	env := newTestEnv(t)
	env.app.Run([]string{"help"})
	if strings.Contains(env.stdout.String(), "__complete") {
		t.Errorf("__complete should not appear in help: %s", env.stdout.String())
	}
}
