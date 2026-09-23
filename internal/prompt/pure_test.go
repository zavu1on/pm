package prompt

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultName(t *testing.T) {
	cases := []struct {
		cwd  string
		want string
	}{
		{"/home/user/some-proj", "some-proj"},
		{"/home/user/My Project.v2", "My-Project-v2"},
		{"/", "project"},
	}
	for _, c := range cases {
		got := DefaultName(c.cwd)
		if got != c.want {
			t.Errorf("DefaultName(%q) = %q, want %q", c.cwd, got, c.want)
		}
	}
}

func TestResolvePath(t *testing.T) {
	dir := t.TempDir()

	t.Run("existing directory", func(t *testing.T) {
		got, err := ResolvePath(dir)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := filepath.Abs(dir)
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("tilde", func(t *testing.T) {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Skip("no home directory")
		}
		got, err := ResolvePath("~")
		if err != nil {
			t.Fatal(err)
		}
		if got != home {
			t.Errorf("got %q, want %q", got, home)
		}
	})

	t.Run("nonexistent path", func(t *testing.T) {
		_, err := ResolvePath(filepath.Join(dir, "ghost"))
		if err == nil {
			t.Error("expected an error")
		}
	})

	t.Run("path is not a directory", func(t *testing.T) {
		f := filepath.Join(dir, "file.txt")
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := ResolvePath(f)
		if err == nil {
			t.Error("expected an error for a file instead of a directory")
		}
	})
}

func TestValidateNameFormat(t *testing.T) {
	if err := ValidateNameFormat("api"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := ValidateNameFormat(""); err == nil {
		t.Error("expected an error for an empty name")
	}
	if err := ValidateNameFormat("api v2"); err == nil {
		t.Error("expected an error for a name with a space")
	}
}

func TestValidatePath(t *testing.T) {
	dir := t.TempDir()
	if err := ValidatePath(dir); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := ValidatePath(filepath.Join(dir, "ghost")); err == nil {
		t.Error("expected an error")
	}
}
