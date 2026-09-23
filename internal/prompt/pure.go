package prompt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zavu1on/pm/internal/profile"
)

// DefaultName computes the default profile name from the working directory's name.
func DefaultName(cwd string) string {
	return profile.SanitizeName(filepath.Base(cwd))
}

// expandHome replaces a leading "~" with the user's home directory.
func expandHome(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("could not determine the home directory: %w", err)
		}
		if path == "~" {
			return home, nil
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

// ResolvePath expands "~", makes the path absolute and clean, and checks
// that it exists and is a directory.
func ResolvePath(path string) (string, error) {
	expanded, err := expandHome(path)
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(expanded)
	if err != nil {
		return "", fmt.Errorf("invalid path %q: %w", path, err)
	}
	abs = filepath.Clean(abs)

	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("path %q does not exist", abs)
		}
		return "", fmt.Errorf("checking path %q: %w", abs, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("path %q is not a directory", abs)
	}
	return abs, nil
}

// ValidatePath is a huh field validator: it returns only the error, not the resolved path.
func ValidatePath(path string) error {
	_, err := ResolvePath(path)
	return err
}
