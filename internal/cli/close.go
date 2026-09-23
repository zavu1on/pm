package cli

import (
	"flag"
	"fmt"

	"github.com/zavu1on/pm/internal/prompt"
)

func (a *App) runClose(args []string) int {
	fs := flag.NewFlagSet("close", flag.ContinueOnError)
	fs.SetOutput(a.deps.Stderr)
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return ExitUsage
	}
	if len(positional) > 1 {
		fmt.Fprintln(a.deps.Stderr, "pm: close accepts at most one profile name")
		return ExitUsage
	}

	if !a.deps.Tmux.Available() {
		return a.errorf("tmux not found in PATH")
	}

	name := ""
	if len(positional) == 1 {
		name = positional[0]

		_, found, err := a.deps.Store.Get(name)
		if err != nil {
			return a.errorf("%v", err)
		}
		if !found {
			return a.errorf("profile %q not found", name)
		}
	} else {
		profiles, err := a.deps.Store.Load()
		if err != nil {
			return a.errorf("%v", err)
		}
		sessions, err := a.deps.Tmux.ListSessions()
		if err != nil {
			return a.errorf("%v", err)
		}
		var options []prompt.Option
		for _, p := range profiles {
			if sessions[p.Name] {
				options = append(options, prompt.Option{Value: p.Name, Label: p.Name})
			}
		}
		if len(options) == 0 {
			fmt.Fprintln(a.deps.Stdout, "No running sessions")
			return ExitOK
		}
		selected, err := a.deps.Prompt.Select("Select a session to close", options)
		if err != nil {
			return a.handlePromptErr(err)
		}
		name = selected
	}

	running, err := a.deps.Tmux.HasSession(name)
	if err != nil {
		return a.errorf("%v", err)
	}
	if !running {
		fmt.Fprintf(a.deps.Stdout, "Session %s is not running\n", name)
		return ExitOK
	}

	if err := a.deps.Tmux.KillSession(name); err != nil {
		return a.errorf("%v", err)
	}
	fmt.Fprintf(a.deps.Stdout, "Session %s closed\n", name)
	return ExitOK
}
