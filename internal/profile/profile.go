// Package profile contains the project profile model and its validation.
package profile

import (
	"fmt"
	"path/filepath"
	"regexp"
)

var nameRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// Window describes a single tmux window of a profile.
type Window struct {
	Name    string `json:"name"`
	Command string `json:"command"`
}

// Profile describes a saved project profile.
type Profile struct {
	Name    string   `json:"name"`
	Path    string   `json:"path"`
	Windows []Window `json:"windows"`
}

// ValidateName checks that a profile or window name matches the required format.
func ValidateName(name string) error {
	if !nameRe.MatchString(name) {
		return fmt.Errorf("invalid name %q: only letters, digits, \"_\" and \"-\" are allowed, length 1-32", name)
	}
	return nil
}

// SanitizeName turns an arbitrary string into a valid profile name.
func SanitizeName(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '_', c == '-':
			b = append(b, c)
		case c == ' ' || c == '.':
			b = append(b, '-')
		}
	}
	if len(b) > 32 {
		b = b[:32]
	}
	// trim trailing hyphens that may appear after truncation/replacement
	for len(b) > 0 && b[len(b)-1] == '-' {
		b = b[:len(b)-1]
	}
	if len(b) == 0 {
		return "project"
	}
	return string(b)
}

// Validate checks the whole profile for correctness.
func (p Profile) Validate() error {
	if err := ValidateName(p.Name); err != nil {
		return fmt.Errorf("profile: %w", err)
	}
	if p.Path == "" {
		return fmt.Errorf("profile %q: path is not set", p.Name)
	}
	if !filepath.IsAbs(p.Path) {
		return fmt.Errorf("profile %q: path must be absolute: %q", p.Name, p.Path)
	}
	if len(p.Windows) == 0 {
		return fmt.Errorf("profile %q: must have at least one window", p.Name)
	}
	seen := make(map[string]bool, len(p.Windows))
	for _, w := range p.Windows {
		if err := ValidateName(w.Name); err != nil {
			return fmt.Errorf("profile %q, window: %w", p.Name, err)
		}
		if seen[w.Name] {
			return fmt.Errorf("profile %q: duplicate window name %q", p.Name, w.Name)
		}
		seen[w.Name] = true
	}
	return nil
}
