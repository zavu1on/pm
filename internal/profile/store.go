package profile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

const currentVersion = 1

type fileFormat struct {
	Version  int       `json:"version"`
	Profiles []Profile `json:"profiles"`
}

// Store manages the profiles file on disk.
type Store struct {
	path string
}

// NewStore creates a Store for the file at the given path.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// ConfigPath resolves the profiles file path by priority:
// PM_CONFIG > XDG_CONFIG_HOME > ~/.config.
func ConfigPath(getenv func(string) string) (string, error) {
	if v := getenv("PM_CONFIG"); v != "" {
		return v, nil
	}
	if v := getenv("XDG_CONFIG_HOME"); v != "" {
		return filepath.Join(v, "pm", "profiles.json"), nil
	}
	home := getenv("HOME")
	if home == "" {
		return "", fmt.Errorf("could not determine the home directory: HOME is not set")
	}
	return filepath.Join(home, ".config", "pm", "profiles.json"), nil
}

// Path returns this Store's profiles file path.
func (s *Store) Path() string {
	return s.path
}

// Load reads profiles from the file. A missing file is an empty list, not an error.
func (s *Store) Load() ([]Profile, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading profiles file %s: %w", s.path, err)
	}

	var ff fileFormat
	if err := json.Unmarshal(data, &ff); err != nil {
		return nil, fmt.Errorf("profiles file %s is corrupted: %w", s.path, err)
	}
	if ff.Version != currentVersion {
		return nil, fmt.Errorf("profiles file %s: unknown version %d", s.path, ff.Version)
	}
	for _, p := range ff.Profiles {
		if err := p.Validate(); err != nil {
			return nil, fmt.Errorf("profiles file %s: invalid profile %q: %w", s.path, p.Name, err)
		}
	}
	return ff.Profiles, nil
}

// Save atomically writes the profile list to the file.
func (s *Store) Save(profiles []Profile) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating directory %s: %w", dir, err)
	}

	sorted := make([]Profile, len(profiles))
	copy(sorted, profiles)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })

	ff := fileFormat{Version: currentVersion, Profiles: sorted}
	data, err := json.MarshalIndent(ff, "", "  ")
	if err != nil {
		return fmt.Errorf("serializing profiles: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".profiles-*.json.tmp")
	if err != nil {
		return fmt.Errorf("creating temp file in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("writing temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing temp file: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o644); err != nil {
		return fmt.Errorf("setting permissions on temp file: %w", err)
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		return fmt.Errorf("renaming temp file to %s: %w", s.path, err)
	}
	return nil
}

// Get returns a profile by name.
func (s *Store) Get(name string) (Profile, bool, error) {
	profiles, err := s.Load()
	if err != nil {
		return Profile{}, false, err
	}
	for _, p := range profiles {
		if p.Name == name {
			return p, true, nil
		}
	}
	return Profile{}, false, nil
}

// Add adds a new profile. Returns an error if the name is already taken.
func (s *Store) Add(p Profile) error {
	if err := p.Validate(); err != nil {
		return err
	}
	profiles, err := s.Load()
	if err != nil {
		return err
	}
	for _, existing := range profiles {
		if existing.Name == p.Name {
			return fmt.Errorf("profile %q already exists", p.Name)
		}
	}
	profiles = append(profiles, p)
	return s.Save(profiles)
}

// Remove removes a profile by name. Returns an error if the profile is not found.
func (s *Store) Remove(name string) error {
	profiles, err := s.Load()
	if err != nil {
		return err
	}
	idx := -1
	for i, p := range profiles {
		if p.Name == name {
			idx = i
			break
		}
	}
	if idx == -1 {
		return fmt.Errorf("profile %q not found", name)
	}
	profiles = append(profiles[:idx], profiles[idx+1:]...)
	return s.Save(profiles)
}
