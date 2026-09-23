// Package tmux contains a client for managing tmux sessions.
package tmux

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/zavu1on/pm/internal/profile"
)

// Runner runs tmux with arguments; replaced with a fake in tests.
type Runner interface {
	Run(args ...string) (stdout string, err error)
	Exec(args ...string) error
}

// execRunner is the real Runner implementation via os/exec and syscall.Exec.
type execRunner struct{}

func (execRunner) Run(args ...string) (string, error) {
	cmd := exec.Command("tmux", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return stdout.String(), fmt.Errorf("%s", msg)
	}
	return stdout.String(), nil
}

func (execRunner) Exec(args ...string) error {
	path, err := exec.LookPath("tmux")
	if err != nil {
		return err
	}
	argv := append([]string{"tmux"}, args...)
	return syscall.Exec(path, argv, os.Environ())
}

// Client is a tmux client implementing cli.SessionManager.
type Client struct {
	runner Runner
	socket string
	getenv func(string) string
}

// NewClient creates a client backed by the real tmux runner.
func NewClient(getenv func(string) string) *Client {
	return &Client{runner: execRunner{}, getenv: getenv}
}

// NewClientWithRunner creates a client with a custom Runner (for tests).
func NewClientWithRunner(runner Runner, socket string, getenv func(string) string) *Client {
	return &Client{runner: runner, socket: socket, getenv: getenv}
}

func (c *Client) args(a ...string) []string {
	if c.socket == "" {
		return a
	}
	return append([]string{"-L", c.socket}, a...)
}

func (c *Client) run(a ...string) (string, error) {
	return c.runner.Run(c.args(a...)...)
}

// Available checks whether tmux is installed (present in PATH).
func (c *Client) Available() bool {
	_, err := exec.LookPath("tmux")
	return err == nil
}

// ListSessions returns the set of running session names.
func (c *Client) ListSessions() (map[string]bool, error) {
	out, err := c.run("list-sessions", "-F", "#{session_name}")
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "no server running") || strings.Contains(msg, "error connecting") {
			return map[string]bool{}, nil
		}
		return nil, err
	}
	result := map[string]bool{}
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if line != "" {
			result[line] = true
		}
	}
	return result, nil
}

// HasSession checks whether a session with the exact name exists.
func (c *Client) HasSession(name string) (bool, error) {
	sessions, err := c.ListSessions()
	if err != nil {
		return false, err
	}
	return sessions[name], nil
}

// CreateSession creates a tmux session from a profile per the algorithm in §5.2.
func (c *Client) CreateSession(p profile.Profile) error {
	first := p.Windows[0]
	id0, err := c.run("new-session", "-d", "-s", p.Name, "-n", first.Name, "-c", p.Path, "-P", "-F", "#{window_id}")
	if err != nil {
		return fmt.Errorf("creating session %q: %w", p.Name, err)
	}
	id0 = strings.TrimSpace(id0)

	ids := []string{id0}
	target := "=" + p.Name

	rollback := func(cause error) error {
		_, _ = c.run("kill-session", "-t", target)
		return cause
	}

	for _, w := range p.Windows[1:] {
		id, err := c.run("new-window", "-t", target+":", "-n", w.Name, "-c", p.Path, "-P", "-F", "#{window_id}")
		if err != nil {
			return rollback(fmt.Errorf("creating window %q of profile %q: %w", w.Name, p.Name, err))
		}
		ids = append(ids, strings.TrimSpace(id))
	}

	for i, w := range p.Windows {
		if w.Command == "" {
			continue
		}
		if _, err := c.run("send-keys", "-t", ids[i], w.Command, "Enter"); err != nil {
			return rollback(fmt.Errorf("running command in window %q of profile %q: %w", w.Name, p.Name, err))
		}
	}

	if _, err := c.run("select-window", "-t", id0); err != nil {
		return rollback(fmt.Errorf("selecting window in profile %q: %w", p.Name, err))
	}

	return nil
}

// Attach attaches to a session: switch-client when already inside tmux, otherwise exec attach-session.
func (c *Client) Attach(name string) error {
	target := "=" + name
	if c.getenv("TMUX") != "" {
		_, err := c.run("switch-client", "-t", target)
		return err
	}
	return c.runner.Exec(c.args("attach-session", "-t", target)...)
}

// KillSession terminates the session with the exact name.
func (c *Client) KillSession(name string) error {
	_, err := c.run("kill-session", "-t", "="+name)
	return err
}
