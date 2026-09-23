// Package prompt contains interactive user input built on huh.
package prompt

import (
	"errors"
	"fmt"
	"io"
	"regexp"

	"github.com/charmbracelet/huh"
	"github.com/zavu1on/pm/internal/profile"
)

// ErrCancelled is returned when the user aborted input (Ctrl+C).
var ErrCancelled = errors.New("cancelled by user")

// Option is a choice for Select.
type Option struct {
	Value string
	Label string
}

// Prompt is interactive input built on huh.
type Prompt struct {
	input  io.Reader
	output io.Writer
}

// New creates a Prompt that uses the real terminal.
func New() *Prompt {
	return &Prompt{}
}

// NewWithIO creates a Prompt with the given input/output streams (for accessible mode in tests).
func NewWithIO(input io.Reader, output io.Writer) *Prompt {
	return &Prompt{input: input, output: output}
}

func wrapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, huh.ErrUserAborted) {
		return ErrCancelled
	}
	return err
}

// runField runs a form with a single field. Each form field gets its own
// call to Form.Run, so we never create several huh groups with multiple
// fields sharing one io.Reader: in accessible mode huh sets up its own
// bufio.Scanner per field on top of the shared Reader, so the second and
// later fields in the same group would lose part of the buffered input.
func (p *Prompt) runField(field huh.Field) error {
	form := huh.NewForm(huh.NewGroup(field))
	form = p.applyIO(form)
	return wrapErr(form.Run())
}

func (p *Prompt) applyIO(form *huh.Form) *huh.Form {
	if p.input != nil {
		form = form.WithInput(p.input)
	}
	if p.output != nil {
		form = form.WithOutput(p.output)
	}
	if p.input != nil || p.output != nil {
		form = form.WithAccessible(true)
	}
	return form
}

var namePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// validateName builds a validator for a name field. An empty string is
// allowed only when allowEmpty=true (used for the default value passed in
// by the caller) — this is needed because in accessible mode huh's
// validator receives the raw empty input before the default value is
// substituted (see internal/accessibility.PromptString).
func validateName(existing map[string]bool, allowEmpty bool) func(string) error {
	return func(s string) error {
		if s == "" && allowEmpty {
			return nil
		}
		if err := ValidateNameFormat(s); err != nil {
			return err
		}
		if existing[s] {
			return fmt.Errorf("name %q is already used", s)
		}
		return nil
	}
}

// ValidateNameFormat checks the format of a profile/window name (duplicates
// profile.ValidateName with a message suitable for display right under the
// input field).
func ValidateNameFormat(s string) error {
	if !namePattern.MatchString(s) {
		return fmt.Errorf("only letters, digits, \"_\" and \"-\" are allowed, length 1-32")
	}
	return nil
}

// ProfileWizard walks the user through creating a profile (§2.2).
func (p *Prompt) ProfileWizard(defaults profile.Profile, existingNames []string) (profile.Profile, error) {
	existing := make(map[string]bool, len(existingNames))
	for _, n := range existingNames {
		existing[n] = true
	}

	name := defaults.Name
	path := defaults.Path
	if path == "" {
		path = "."
	}

	nameField := huh.NewInput().
		Title("Profile name").
		Value(&name).
		Placeholder(defaults.Name).
		Validate(validateName(existing, true))
	if err := p.runField(nameField); err != nil {
		return profile.Profile{}, err
	}

	pathField := huh.NewInput().
		Title("Project path").
		Value(&path).
		Placeholder(defaults.Path).
		Validate(func(s string) error {
			if s == "" {
				return nil
			}
			return ValidatePath(s)
		})
	if err := p.runField(pathField); err != nil {
		return profile.Profile{}, err
	}
	if name == "" {
		name = defaults.Name
	}
	if path == "" {
		path = defaults.Path
	}

	resolvedPath, err := ResolvePath(path)
	if err != nil {
		return profile.Profile{}, err
	}

	var windows []profile.Window
	for {
		wName := ""
		wCommand := ""
		windowNames := map[string]bool{}
		for _, w := range windows {
			windowNames[w.Name] = true
		}

		wNameField := huh.NewInput().
			Title("Window name").
			Value(&wName).
			Validate(validateName(windowNames, false))
		if err := p.runField(wNameField); err != nil {
			return profile.Profile{}, err
		}

		wCmdField := huh.NewInput().
			Title("Startup command (optional)").
			Placeholder("e.g.: claude").
			Value(&wCommand)
		if err := p.runField(wCmdField); err != nil {
			return profile.Profile{}, err
		}

		windows = append(windows, profile.Window{Name: wName, Command: wCommand})

		addMore := false
		confirmField := huh.NewConfirm().
			Title("Add another window?").
			Value(&addMore)
		if err := p.runField(confirmField); err != nil {
			return profile.Profile{}, err
		}
		if !addMore {
			break
		}
	}

	result := profile.Profile{Name: name, Path: resolvedPath, Windows: windows}

	save := false
	summary := fmt.Sprintf("Name: %s\nPath: %s\nWindows: %s", result.Name, result.Path, formatWindows(result.Windows))
	confirmField := huh.NewConfirm().
		Title("Save profile?\n\n" + summary).
		Value(&save)
	if err := p.runField(confirmField); err != nil {
		return profile.Profile{}, err
	}
	if !save {
		return profile.Profile{}, ErrCancelled
	}

	return result, nil
}

func formatWindows(windows []profile.Window) string {
	s := ""
	for i, w := range windows {
		if i > 0 {
			s += ", "
		}
		if w.Command != "" {
			s += fmt.Sprintf("%s(%s)", w.Name, w.Command)
		} else {
			s += w.Name
		}
	}
	return s
}

// Confirm asks a yes/no confirmation question.
func (p *Prompt) Confirm(title string) (bool, error) {
	value := false
	field := huh.NewConfirm().Title(title).Value(&value)
	form := huh.NewForm(huh.NewGroup(field))
	form = p.applyIO(form)
	if err := form.Run(); err != nil {
		return false, wrapErr(err)
	}
	return value, nil
}

// Select offers a choice among options and returns the selected Value.
func (p *Prompt) Select(title string, options []Option) (string, error) {
	value := ""
	huhOptions := make([]huh.Option[string], len(options))
	for i, o := range options {
		huhOptions[i] = huh.NewOption(o.Label, o.Value)
	}
	field := huh.NewSelect[string]().Title(title).Options(huhOptions...).Value(&value)
	form := huh.NewForm(huh.NewGroup(field))
	form = p.applyIO(form)
	if err := form.Run(); err != nil {
		return "", wrapErr(err)
	}
	return value, nil
}
