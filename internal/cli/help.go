package cli

import (
	"flag"
	"fmt"
)

func (a *App) printGeneralHelp() {
	out := a.deps.Stdout
	fmt.Fprintln(out, "pm — project profile manager with tmux environments")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out, "  pm <command> [arguments]")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Commands:")
	for _, c := range a.commands() {
		if c.hidden {
			continue
		}
		name := c.name
		if len(c.aliases) > 0 {
			name = fmt.Sprintf("%s (%s)", c.name, c.aliases[0])
		}
		fmt.Fprintf(out, "  %-18s %s\n", name, c.summary)
	}
	fmt.Fprintln(out)
	path, err := profileConfigPath(a)
	if err == nil {
		fmt.Fprintf(out, "Profiles file: %s\n", path)
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Shell completion (zsh), after compinit:")
	fmt.Fprintln(out, `  eval "$(pm completion zsh)"`)
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Note: if a profile is changed after its session already exists,")
	fmt.Fprintln(out, "the existing session's windows are not synced automatically.")
}

func profileConfigPath(a *App) (string, error) {
	if a.deps.Store == nil {
		return "", fmt.Errorf("no store")
	}
	return a.deps.Store.Path(), nil
}

func (a *App) printCommandHelp(cmd *command) {
	out := a.deps.Stdout
	fmt.Fprintf(out, "pm %s — %s\n", cmd.name, cmd.summary)
	if len(cmd.aliases) > 0 {
		fmt.Fprintf(out, "Alias: %s\n", cmd.aliases[0])
	}
	fmt.Fprintln(out)

	switch cmd.name {
	case "list":
		fmt.Fprintln(out, "Usage: pm list")
	case "add":
		fmt.Fprintln(out, "Usage: pm add")
		fmt.Fprintln(out, "Requires an interactive terminal.")
	case "remove":
		fmt.Fprintln(out, "Usage: pm remove [-y] [<name>]")
		fs, _ := a.removeFlagSet()
		fs.SetOutput(out)
		fs.PrintDefaults()
	case "start":
		fmt.Fprintln(out, "Usage: pm start [<name>]")
		fmt.Fprintln(out, "If a session for the profile already exists, it attaches to it;")
		fmt.Fprintln(out, "profile changes made after the session was created do not apply to its windows.")
	case "stop":
		fmt.Fprintln(out, "Usage: pm stop [<name>]")
	case "completion":
		fmt.Fprintln(out, "Usage: pm completion zsh")
	case "help":
		fmt.Fprintln(out, "Usage: pm help [<command>]")
	}
}

func (a *App) runHelp(args []string) int {
	fs := flag.NewFlagSet("help", flag.ContinueOnError)
	fs.SetOutput(a.deps.Stderr)
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return ExitUsage
	}
	if len(positional) == 0 {
		a.printGeneralHelp()
		return ExitOK
	}
	if len(positional) > 1 {
		fmt.Fprintln(a.deps.Stderr, "pm: help accepts at most one argument")
		return ExitUsage
	}
	cmd := a.findCommand(positional[0])
	if cmd == nil || cmd.hidden {
		fmt.Fprintf(a.deps.Stderr, "pm: unknown command %q. See pm help\n", positional[0])
		return ExitUsage
	}
	a.printCommandHelp(cmd)
	return ExitOK
}
