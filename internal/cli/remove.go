package cli

import (
	"flag"
	"fmt"

	"github.com/zavu1on/pm/internal/prompt"
)

func (a *App) removeFlagSet() (*flag.FlagSet, *bool) {
	fs := flag.NewFlagSet("remove", flag.ContinueOnError)
	fs.SetOutput(a.deps.Stderr)
	autoYes := fs.Bool("y", false, "do not ask for confirmation")
	return fs, autoYes
}

func (a *App) runRemove(args []string) int {
	fs, autoYesPtr := a.removeFlagSet()
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return ExitUsage
	}
	if len(positional) > 1 {
		fmt.Fprintln(a.deps.Stderr, "pm: remove accepts at most one profile name")
		return ExitUsage
	}
	autoYes := *autoYesPtr

	name := ""
	if len(positional) == 1 {
		name = positional[0]
	}

	profiles, err := a.deps.Store.Load()
	if err != nil {
		return a.errorf("%v", err)
	}

	if name == "" {
		if len(profiles) == 0 {
			fmt.Fprintln(a.deps.Stdout, "No profiles yet. Create the first one: pm add")
			return ExitOK
		}
		options := make([]prompt.Option, len(profiles))
		for i, p := range profiles {
			options[i] = prompt.Option{Value: p.Name, Label: p.Name}
		}
		selected, err := a.deps.Prompt.Select("Select a profile to remove", options)
		if err != nil {
			return a.handlePromptErr(err)
		}
		name = selected
	}

	var found bool
	for _, p := range profiles {
		if p.Name == name {
			found = true
			break
		}
	}
	if !found {
		return a.errorf("profile %q not found", name)
	}

	running := false
	if a.deps.Tmux.Available() {
		running, err = a.deps.Tmux.HasSession(name)
		if err != nil {
			return a.errorf("%v", err)
		}
	}

	if !autoYes {
		var question string
		if running {
			question = fmt.Sprintf("Session %q is running. Close it and remove the profile?", name)
		} else {
			question = fmt.Sprintf("Remove profile %q?", name)
		}
		if !a.deps.IsTTY() {
			return a.errorf("confirmation required: use -y")
		}
		ok, err := a.deps.Prompt.Confirm(question)
		if err != nil {
			return a.handlePromptErr(err)
		}
		if !ok {
			fmt.Fprintln(a.deps.Stdout, "Cancelled")
			return ExitCancelled
		}
	}

	if running {
		if err := a.deps.Tmux.KillSession(name); err != nil {
			return a.errorf("%v", err)
		}
	}

	if err := a.deps.Store.Remove(name); err != nil {
		return a.errorf("%v", err)
	}

	fmt.Fprintf(a.deps.Stdout, "Profile %q removed\n", name)
	return ExitOK
}

func (a *App) handlePromptErr(err error) int {
	if err == prompt.ErrCancelled {
		fmt.Fprintln(a.deps.Stdout, "Cancelled")
		return ExitCancelled
	}
	return a.errorf("%v", err)
}
