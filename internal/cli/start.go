package cli

import (
	"flag"
	"fmt"
	"os"

	"github.com/zavu1on/pm/internal/prompt"
)

func (a *App) runStart(args []string) int {
	fs := flag.NewFlagSet("start", flag.ContinueOnError)
	fs.SetOutput(a.deps.Stderr)
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return ExitUsage
	}
	if len(positional) > 1 {
		fmt.Fprintln(a.deps.Stderr, "pm: start accepts at most one profile name")
		return ExitUsage
	}

	if !a.deps.Tmux.Available() {
		return a.errorf("tmux not found in PATH")
	}

	name := ""
	if len(positional) == 1 {
		name = positional[0]
	} else {
		profiles, err := a.deps.Store.Load()
		if err != nil {
			return a.errorf("%v", err)
		}
		if len(profiles) == 0 {
			fmt.Fprintln(a.deps.Stdout, "No profiles yet. Create the first one: pm add")
			return ExitOK
		}
		sessions, err := a.deps.Tmux.ListSessions()
		if err != nil {
			return a.errorf("%v", err)
		}
		options := make([]prompt.Option, len(profiles))
		for i, p := range profiles {
			status := "stopped"
			if sessions[p.Name] {
				status = "running"
			}
			options[i] = prompt.Option{Value: p.Name, Label: fmt.Sprintf("%s (%s)", p.Name, status)}
		}
		selected, err := a.deps.Prompt.Select("Select a profile to start", options)
		if err != nil {
			return a.handlePromptErr(err)
		}
		name = selected
	}

	p, found, err := a.deps.Store.Get(name)
	if err != nil {
		return a.errorf("%v", err)
	}
	if !found {
		return a.errorf("profile %q not found", name)
	}

	if _, err := os.Stat(p.Path); err != nil {
		return a.errorf("profile directory %q does not exist: %s\nHint: remove the profile (pm remove) and recreate it (pm add)", name, p.Path)
	}

	has, err := a.deps.Tmux.HasSession(name)
	if err != nil {
		return a.errorf("%v", err)
	}
	if !has {
		if err := a.deps.Tmux.CreateSession(p); err != nil {
			return a.errorf("%v", err)
		}
	}

	if err := a.deps.Tmux.Attach(name); err != nil {
		return a.errorf("%v", err)
	}
	return ExitOK
}
