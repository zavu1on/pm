package profile

import "testing"

func TestValidateName(t *testing.T) {
	cases := []struct {
		name  string
		input string
		ok    bool
	}{
		{"plain name", "api", true},
		{"digits and underscore", "api_v2-2", true},
		{"empty name", "", false},
		{"length 33", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", false},
		{"length 32 ok", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", true},
		{"dot", "api.v2", false},
		{"colon", "api:v2", false},
		{"space", "api v2", false},
		{"cyrillic", "апи", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateName(c.input)
			if c.ok && err != nil {
				t.Errorf("expected %q to be valid, got error: %v", c.input, err)
			}
			if !c.ok && err == nil {
				t.Errorf("expected an error for %q", c.input)
			}
		})
	}
}

func TestSanitizeName(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"My Project.v2", "My-Project-v2"},
		{"...", "project"},
		{"", "project"},
		{"api", "api"},
		{"апи", "project"},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			got := SanitizeName(c.input)
			if got != c.want {
				t.Errorf("SanitizeName(%q) = %q, want %q", c.input, got, c.want)
			}
		})
	}
}

func TestProfileValidate(t *testing.T) {
	base := Profile{
		Name: "api",
		Path: "/home/user/api",
		Windows: []Window{
			{Name: "claude", Command: "claude"},
			{Name: "shell"},
		},
	}

	if err := base.Validate(); err != nil {
		t.Fatalf("a valid profile should not error: %v", err)
	}

	t.Run("no windows", func(t *testing.T) {
		p := base
		p.Windows = nil
		if err := p.Validate(); err == nil {
			t.Error("expected an error when there are no windows")
		}
	})

	t.Run("duplicate windows", func(t *testing.T) {
		p := base
		p.Windows = []Window{{Name: "a"}, {Name: "a"}}
		if err := p.Validate(); err == nil {
			t.Error("expected an error for duplicate window names")
		}
	})

	t.Run("relative path", func(t *testing.T) {
		p := base
		p.Path = "relative/path"
		if err := p.Validate(); err == nil {
			t.Error("expected an error for a relative path")
		}
	})

	t.Run("invalid profile name", func(t *testing.T) {
		p := base
		p.Name = "api v2"
		if err := p.Validate(); err == nil {
			t.Error("expected an error for an invalid profile name")
		}
	})
}
