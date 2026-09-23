package prompt

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/charmbracelet/huh"
	"github.com/zavu1on/pm/internal/profile"
)

// byteAtATimeReader delivers the input one byte per Read call.
//
// This matters for the smoke test below: in accessible mode, huh sets up its
// own bufio.Scanner per field on top of the given io.Reader. If the Reader
// hands back all the data in one Read (like strings.Reader on small input),
// the first Scanner reads ahead into the bytes of the next fields into its
// internal buffer and loses them once it's discarded. A real terminal or
// pipe doesn't do this — bytes arrive as they're typed — so
// byteAtATimeReader is closer to the real scenario than strings.Reader and
// doesn't suffer from this artifact.
type byteAtATimeReader struct {
	data []byte
}

func (r *byteAtATimeReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	p[0] = r.data[0]
	r.data = r.data[1:]
	return 1, nil
}

// TestProfileWizardSmoke is a smoke test of the wizard in huh's accessible
// mode with scripted input.
func TestProfileWizardSmoke(t *testing.T) {
	dir := t.TempDir()

	// Scenario: profile name (Enter -> default), path (Enter -> default),
	// window name "claude", command "claude", "add another?" -> N,
	// "save?" -> Y.
	input := &byteAtATimeReader{data: []byte("\n\nclaude\nclaude\nN\nY\n")}
	var output bytes.Buffer

	p := NewWithIO(input, &output)
	defaults := profile.Profile{Name: "myproj", Path: dir}

	result, err := p.ProfileWizard(defaults, nil)
	if err != nil {
		t.Fatalf("ProfileWizard: %v\nform output:\n%s", err, output.String())
	}

	if result.Name != "myproj" {
		t.Errorf("Name = %q, want %q", result.Name, "myproj")
	}
	if result.Path != dir {
		t.Errorf("Path = %q, want %q", result.Path, dir)
	}
	if len(result.Windows) != 1 || result.Windows[0].Name != "claude" || result.Windows[0].Command != "claude" {
		t.Errorf("wrong windows: %+v", result.Windows)
	}
}

func TestNewConstructor(t *testing.T) {
	if p := New(); p == nil {
		t.Fatal("New() returned nil")
	}
}

func TestWrapErr(t *testing.T) {
	if err := wrapErr(nil); err != nil {
		t.Errorf("wrapErr(nil) = %v", err)
	}
	if err := wrapErr(huh.ErrUserAborted); err != ErrCancelled {
		t.Errorf("wrapErr(ErrUserAborted) = %v, want ErrCancelled", err)
	}
	other := errors.New("boom")
	if err := wrapErr(other); err != other {
		t.Errorf("wrapErr(other) = %v, want %v", err, other)
	}
}

func TestConfirmAndSelect(t *testing.T) {
	input := &byteAtATimeReader{data: []byte("Y\n")}
	var output bytes.Buffer
	p := NewWithIO(input, &output)

	ok, err := p.Confirm("Are you sure?")
	if err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	if !ok {
		t.Error("expected true")
	}

	input2 := &byteAtATimeReader{data: []byte("1\n")}
	var output2 bytes.Buffer
	p2 := NewWithIO(input2, &output2)
	selected, err := p2.Select("Choose", []Option{
		{Value: "api", Label: "api"},
		{Value: "web", Label: "web"},
	})
	if err != nil {
		t.Fatalf("Select: %v", err)
	}
	if selected != "api" {
		t.Errorf("Select returned %q, want %q", selected, "api")
	}
}

// TestProfileWizardSmokeCancelOnSave checks cancellation at the "Save?" step.
func TestProfileWizardSmokeCancelOnSave(t *testing.T) {
	dir := t.TempDir()
	input := &byteAtATimeReader{data: []byte("\n\nclaude\n\nN\nN\n")}
	var output bytes.Buffer

	p := NewWithIO(input, &output)
	defaults := profile.Profile{Name: "myproj", Path: dir}

	_, err := p.ProfileWizard(defaults, nil)
	if err != ErrCancelled {
		t.Fatalf("expected ErrCancelled, got: %v\noutput:\n%s", err, output.String())
	}
}
