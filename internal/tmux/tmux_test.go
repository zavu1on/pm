package tmux

import (
	"errors"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/zavu1on/pm/internal/profile"
)

type call struct {
	args []string
}

type fakeRunner struct {
	calls      []call
	runOutputs map[string]string // key: joined args -> output
	runErrors  map[string]error  // key: joined args prefix -> error
	execCalls  [][]string
	execErr    error
}

func key(args []string) string {
	return strings.Join(args, " ")
}

func (f *fakeRunner) Run(args ...string) (string, error) {
	f.calls = append(f.calls, call{args: args})
	k := key(args)
	if f.runErrors != nil {
		for prefix, err := range f.runErrors {
			if strings.HasPrefix(k, prefix) {
				return "", err
			}
		}
	}
	if f.runOutputs != nil {
		if out, ok := f.runOutputs[k]; ok {
			return out, nil
		}
		for prefix, out := range f.runOutputs {
			if strings.HasPrefix(k, prefix) {
				return out, nil
			}
		}
	}
	return "", nil
}

func (f *fakeRunner) Exec(args ...string) error {
	f.execCalls = append(f.execCalls, args)
	return f.execErr
}

func testProfileWith(windows ...profile.Window) profile.Profile {
	return profile.Profile{Name: "api", Path: "/home/user/api", Windows: windows}
}

func TestCreateSessionSingleWindow(t *testing.T) {
	f := &fakeRunner{
		runOutputs: map[string]string{
			"new-session": "@1\n",
		},
	}
	c := NewClientWithRunner(f, "", func(string) string { return "" })

	p := testProfileWith(profile.Window{Name: "claude", Command: "claude"})
	if err := c.CreateSession(p); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	want := [][]string{
		{"new-session", "-d", "-s", "api", "-n", "claude", "-c", "/home/user/api", "-P", "-F", "#{window_id}"},
		{"send-keys", "-t", "@1", "claude", "Enter"},
		{"select-window", "-t", "@1"},
	}
	if len(f.calls) != len(want) {
		t.Fatalf("expected %d calls, got %d: %+v", len(want), len(f.calls), f.calls)
	}
	for i, c := range want {
		if !reflect.DeepEqual(f.calls[i].args, c) {
			t.Errorf("call %d: got %v, want %v", i, f.calls[i].args, c)
		}
	}
}

func TestCreateSessionThreeWindows(t *testing.T) {
	f := &fakeRunner{
		runOutputs: map[string]string{
			"new-session": "@1\n",
			"new-window":  "@2\n", // simplification: both new-window calls return @2, exact sequence checked via the dedicated fake below
		},
	}
	// To verify distinct IDs precisely we override Run manually.
	seq := []string{"@1\n", "@2\n", "@3\n"}
	idx := 0
	fr := &sequencedRunner{
		onNewID: func() string {
			v := seq[idx]
			idx++
			return v
		},
	}
	c := NewClientWithRunner(fr, "", func(string) string { return "" })

	p := testProfileWith(
		profile.Window{Name: "w0", Command: "cmd0"},
		profile.Window{Name: "w1"},
		profile.Window{Name: "w2", Command: "cmd2"},
	)
	if err := c.CreateSession(p); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	want := [][]string{
		{"new-session", "-d", "-s", "api", "-n", "w0", "-c", "/home/user/api", "-P", "-F", "#{window_id}"},
		{"new-window", "-t", "=api:", "-n", "w1", "-c", "/home/user/api", "-P", "-F", "#{window_id}"},
		{"new-window", "-t", "=api:", "-n", "w2", "-c", "/home/user/api", "-P", "-F", "#{window_id}"},
		{"send-keys", "-t", "@1", "cmd0", "Enter"},
		{"send-keys", "-t", "@3", "cmd2", "Enter"},
		{"select-window", "-t", "@1"},
	}
	if len(fr.calls) != len(want) {
		t.Fatalf("expected %d calls, got %d: %+v", len(want), len(fr.calls), fr.calls)
	}
	for i, c := range want {
		if !reflect.DeepEqual(fr.calls[i].args, c) {
			t.Errorf("call %d: got %v, want %v", i, fr.calls[i].args, c)
		}
	}
	_ = f
}

// sequencedRunner returns a new ID for each new-session/new-window call in order.
type sequencedRunner struct {
	calls   []call
	onNewID func() string
}

func (s *sequencedRunner) Run(args ...string) (string, error) {
	s.calls = append(s.calls, call{args: args})
	if len(args) > 0 && (args[0] == "new-session" || args[0] == "new-window") {
		return s.onNewID(), nil
	}
	return "", nil
}

func (s *sequencedRunner) Exec(args ...string) error { return nil }

func TestCreateSessionErrorRollback(t *testing.T) {
	fr := &fakeRunner{
		runOutputs: map[string]string{
			"new-session": "@1\n",
		},
		runErrors: map[string]error{
			"new-window": errors.New("boom"),
		},
	}
	c := NewClientWithRunner(fr, "", func(string) string { return "" })

	p := testProfileWith(
		profile.Window{Name: "w0"},
		profile.Window{Name: "w1"},
	)
	err := c.CreateSession(p)
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("the error should contain the original cause: %v", err)
	}

	// The last call should be kill-session.
	last := fr.calls[len(fr.calls)-1]
	want := []string{"kill-session", "-t", "=api"}
	if !reflect.DeepEqual(last.args, want) {
		t.Errorf("expected a kill-session rollback, got %v", last.args)
	}
}

func TestListSessions(t *testing.T) {
	t.Run("normal output", func(t *testing.T) {
		f := &fakeRunner{runOutputs: map[string]string{"list-sessions": "api\nweb\n"}}
		c := NewClientWithRunner(f, "", func(string) string { return "" })
		sessions, err := c.ListSessions()
		if err != nil {
			t.Fatal(err)
		}
		if !sessions["api"] || !sessions["web"] || len(sessions) != 2 {
			t.Errorf("wrong result: %v", sessions)
		}
	})

	t.Run("server not running", func(t *testing.T) {
		f := &fakeRunner{runErrors: map[string]error{"list-sessions": errors.New("no server running on socket")}}
		c := NewClientWithRunner(f, "", func(string) string { return "" })
		sessions, err := c.ListSessions()
		if err != nil {
			t.Fatalf("should not error: %v", err)
		}
		if len(sessions) != 0 {
			t.Errorf("expected an empty set, got %v", sessions)
		}
	})

	t.Run("other errors are propagated", func(t *testing.T) {
		f := &fakeRunner{runErrors: map[string]error{"list-sessions": errors.New("some other error")}}
		c := NewClientWithRunner(f, "", func(string) string { return "" })
		_, err := c.ListSessions()
		if err == nil {
			t.Fatal("expected an error")
		}
	})
}

func TestAttach(t *testing.T) {
	t.Run("inside tmux", func(t *testing.T) {
		f := &fakeRunner{}
		c := NewClientWithRunner(f, "", func(k string) string {
			if k == "TMUX" {
				return "/tmp/tmux-1000/default,123,0"
			}
			return ""
		})
		if err := c.Attach("api"); err != nil {
			t.Fatal(err)
		}
		if len(f.calls) != 1 || key(f.calls[0].args) != "switch-client -t =api" {
			t.Errorf("expected switch-client, got %+v", f.calls)
		}
	})

	t.Run("outside tmux", func(t *testing.T) {
		f := &fakeRunner{}
		c := NewClientWithRunner(f, "", func(string) string { return "" })
		if err := c.Attach("api"); err != nil {
			t.Fatal(err)
		}
		if len(f.execCalls) != 1 || key(f.execCalls[0]) != "attach-session -t =api" {
			t.Errorf("expected Exec attach-session, got %+v", f.execCalls)
		}
	})
}

func TestSocketPrefix(t *testing.T) {
	f := &fakeRunner{}
	c := NewClientWithRunner(f, "pm-test-123", func(string) string { return "" })
	_, _ = c.ListSessions()
	if len(f.calls) != 1 || f.calls[0].args[0] != "-L" || f.calls[0].args[1] != "pm-test-123" {
		t.Errorf("expected the -L pm-test-123 prefix, got %v", f.calls[0].args)
	}
}

func TestKillSession(t *testing.T) {
	f := &fakeRunner{}
	c := NewClientWithRunner(f, "", func(string) string { return "" })
	if err := c.KillSession("api"); err != nil {
		t.Fatal(err)
	}
	if key(f.calls[0].args) != "kill-session -t =api" {
		t.Errorf("wrong arguments: %v", f.calls[0].args)
	}
}

func TestNewClientAndAvailable(t *testing.T) {
	c := NewClient(func(string) string { return "" })
	// Available just checks for tmux in PATH: it should not panic
	// and should be deterministic relative to the test environment.
	_ = c.Available()
}

func TestExecRunnerRun(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not found in PATH")
	}
	out, err := (execRunner{}).Run("-V")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out, "tmux") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestExecRunnerRunError(t *testing.T) {
	_, err := (execRunner{}).Run("this-is-not-a-real-tmux-subcommand")
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestHasSession(t *testing.T) {
	f := &fakeRunner{runOutputs: map[string]string{"list-sessions": "api-v2\n"}}
	c := NewClientWithRunner(f, "", func(string) string { return "" })
	has, err := c.HasSession("api")
	if err != nil {
		t.Fatal(err)
	}
	if has {
		t.Error("HasSession should not match by prefix")
	}
}
