package cli

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/zavu1on/pm/internal/profile"
	"github.com/zavu1on/pm/internal/prompt"
)

type fakeTmux struct {
	available   bool
	sessions    map[string]bool
	listErr     error
	createErr   error
	attachErr   error
	killErr     error
	createCalls []profile.Profile
	attachCalls []string
	killCalls   []string
	hasSessErr  error
}

func newFakeTmux() *fakeTmux {
	return &fakeTmux{available: true, sessions: map[string]bool{}}
}

func (f *fakeTmux) Available() bool { return f.available }

func (f *fakeTmux) ListSessions() (map[string]bool, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.sessions, nil
}

func (f *fakeTmux) HasSession(name string) (bool, error) {
	if f.hasSessErr != nil {
		return false, f.hasSessErr
	}
	return f.sessions[name], nil
}

func (f *fakeTmux) CreateSession(p profile.Profile) error {
	f.createCalls = append(f.createCalls, p)
	if f.createErr != nil {
		return f.createErr
	}
	if f.sessions == nil {
		f.sessions = map[string]bool{}
	}
	f.sessions[p.Name] = true
	return nil
}

func (f *fakeTmux) Attach(name string) error {
	f.attachCalls = append(f.attachCalls, name)
	return f.attachErr
}

func (f *fakeTmux) KillSession(name string) error {
	f.killCalls = append(f.killCalls, name)
	if f.killErr != nil {
		return f.killErr
	}
	delete(f.sessions, name)
	return nil
}

type fakePrompt struct {
	wizardResult profile.Profile
	wizardErr    error
	confirmValue bool
	confirmErr   error
	selectValue  string
	selectErr    error

	confirmCalls []string
	selectCalls  []string
}

func (f *fakePrompt) ProfileWizard(defaults profile.Profile, existingNames []string) (profile.Profile, error) {
	return f.wizardResult, f.wizardErr
}

func (f *fakePrompt) Confirm(title string) (bool, error) {
	f.confirmCalls = append(f.confirmCalls, title)
	return f.confirmValue, f.confirmErr
}

func (f *fakePrompt) Select(title string, options []prompt.Option) (string, error) {
	f.selectCalls = append(f.selectCalls, title)
	return f.selectValue, f.selectErr
}

type testEnv struct {
	app    *App
	store  *profile.Store
	tmux   *fakeTmux
	prompt *fakePrompt
	stdout *bytes.Buffer
	stderr *bytes.Buffer
	isTTY  bool
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	dir := t.TempDir()
	store := profile.NewStore(filepath.Join(dir, "profiles.json"))
	tmux := newFakeTmux()
	prompt := &fakePrompt{}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	env := &testEnv{store: store, tmux: tmux, prompt: prompt, stdout: stdout, stderr: stderr, isTTY: true}

	deps := Deps{
		Store:  store,
		Tmux:   tmux,
		Prompt: prompt,
		Stdout: stdout,
		Stderr: stderr,
		Getwd:  func() (string, error) { return dir, nil },
		IsTTY:  func() bool { return env.isTTY },
	}
	env.app = New(deps)
	return env
}

func addProfile(t *testing.T, s *profile.Store, name, path string, windows ...profile.Window) profile.Profile {
	t.Helper()
	if path == "" {
		path = t.TempDir()
	}
	if len(windows) == 0 {
		windows = []profile.Window{{Name: "shell"}}
	}
	p := profile.Profile{Name: name, Path: path, Windows: windows}
	if err := s.Add(p); err != nil {
		t.Fatalf("addProfile: %v", err)
	}
	return p
}
