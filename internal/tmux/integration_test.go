//go:build integration

package tmux

import (
	"fmt"
	"math/rand"
	"os/exec"
	"strings"
	"testing"

	"github.com/zavu1on/pm/internal/profile"
)

func requireTmux(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not found in PATH, skipping integration test")
	}
}

func newTestClient(t *testing.T) *Client {
	t.Helper()
	requireTmux(t)
	socket := fmt.Sprintf("pm-test-%d", rand.Int63())
	c := NewClientWithRunner(execRunner{}, socket, func(string) string { return "" })
	t.Cleanup(func() {
		_, _ = c.run("kill-server")
	})
	return c
}

func TestIntegrationCreateAndKillSession(t *testing.T) {
	c := newTestClient(t)

	p := profile.Profile{
		Name: "itest",
		Path: "/tmp",
		Windows: []profile.Window{
			{Name: "one", Command: ""},
			{Name: "two", Command: ""},
		},
	}

	if err := c.CreateSession(p); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	out, err := c.run("list-windows", "-t", "=itest", "-F", "#{window_name} #{pane_current_path}")
	if err != nil {
		t.Fatalf("list-windows: %v", err)
	}
	if !strings.Contains(out, "one /tmp") || !strings.Contains(out, "two /tmp") {
		t.Fatalf("wrong windows: %q", out)
	}

	has, err := c.HasSession("itest")
	if err != nil {
		t.Fatal(err)
	}
	if !has {
		t.Fatal("HasSession should return true")
	}

	if err := c.KillSession("itest"); err != nil {
		t.Fatalf("KillSession: %v", err)
	}

	has, err = c.HasSession("itest")
	if err != nil {
		t.Fatal(err)
	}
	if has {
		t.Fatal("HasSession should return false after KillSession")
	}
}

func TestIntegrationExactMatch(t *testing.T) {
	c := newTestClient(t)

	p := profile.Profile{
		Name:    "api-v2",
		Path:    "/tmp",
		Windows: []profile.Window{{Name: "w"}},
	}
	if err := c.CreateSession(p); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	has, err := c.HasSession("api")
	if err != nil {
		t.Fatal(err)
	}
	if has {
		t.Fatal("HasSession(\"api\") should not match session \"api-v2\"")
	}
}
