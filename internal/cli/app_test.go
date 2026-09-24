package cli

import (
	"flag"
	"reflect"
	"strings"
	"testing"
)

func TestRunNoArgsPrintsHelp(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run(nil)
	if code != ExitOK {
		t.Fatalf("code = %d, want %d", code, ExitOK)
	}
	if !strings.Contains(env.stdout.String(), "pm — project profile manager") {
		t.Errorf("expected general help, got: %s", env.stdout.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run([]string{"foo"})
	if code != ExitUsage {
		t.Fatalf("code = %d, want %d", code, ExitUsage)
	}
	if !strings.Contains(env.stderr.String(), `unknown command "foo"`) {
		t.Errorf("wrong error message: %s", env.stderr.String())
	}
}

func TestRunTopLevelHelpFlags(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		env := newTestEnv(t)
		code := env.app.Run([]string{arg})
		if code != ExitOK {
			t.Fatalf("%s: code = %d", arg, code)
		}
		if env.stdout.Len() == 0 {
			t.Errorf("%s: empty output", arg)
		}
	}
}

func TestRunCommandHelpFlag(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run([]string{"list", "-h"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env.stdout.String(), "pm list") {
		t.Errorf("expected list help: %s", env.stdout.String())
	}
}

func TestParseInterspersed(t *testing.T) {
	newFS := func() (*flag.FlagSet, *bool) {
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		y := fs.Bool("y", false, "")
		return fs, y
	}

	cases := []struct {
		name    string
		args    []string
		wantPos []string
		wantY   bool
	}{
		{"rm -y api", []string{"-y", "api"}, []string{"api"}, true},
		{"rm api -y", []string{"api", "-y"}, []string{"api"}, true},
		{"rm api", []string{"api"}, []string{"api"}, false},
		{"rm -- -weird", []string{"--", "-weird"}, []string{"-weird"}, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fs, y := newFS()
			pos, err := parseInterspersed(fs, c.args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(pos, c.wantPos) {
				t.Errorf("positional = %v, want %v", pos, c.wantPos)
			}
			if *y != c.wantY {
				t.Errorf("-y = %v, want %v", *y, c.wantY)
			}
		})
	}
}

func TestHelpCommand(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run([]string{"help"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}

	env2 := newTestEnv(t)
	code = env2.app.Run([]string{"help", "start"})
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(env2.stdout.String(), "pm start") {
		t.Errorf("expected start help: %s", env2.stdout.String())
	}

	env3 := newTestEnv(t)
	code = env3.app.Run([]string{"help", "unknown"})
	if code != ExitUsage {
		t.Fatalf("code = %d, want %d", code, ExitUsage)
	}
}

func TestExtraArgumentsUsageError(t *testing.T) {
	env := newTestEnv(t)
	code := env.app.Run([]string{"list", "extra"})
	if code != ExitUsage {
		t.Fatalf("code = %d, want %d", code, ExitUsage)
	}
}
