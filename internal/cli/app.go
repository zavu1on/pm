// Package cli implements the command dispatcher for the pm utility.
package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/zavu1on/pm/internal/profile"
	"github.com/zavu1on/pm/internal/prompt"
)

// Exit codes for the utility.
const (
	ExitOK        = 0
	ExitError     = 1
	ExitUsage     = 2
	ExitCancelled = 130
)

// SessionManager abstracts tmux interaction so cli is testable.
type SessionManager interface {
	Available() bool
	ListSessions() (map[string]bool, error)
	HasSession(name string) (bool, error)
	CreateSession(p profile.Profile) error
	Attach(name string) error
	KillSession(name string) error
}

// Prompter abstracts interactive input.
type Prompter interface {
	ProfileWizard(defaults profile.Profile, existingNames []string) (profile.Profile, error)
	Confirm(title string) (bool, error)
	Select(title string, options []prompt.Option) (string, error)
}

// Deps are the app's external dependencies, injected for testability.
type Deps struct {
	Store  *profile.Store
	Tmux   SessionManager
	Prompt Prompter
	Stdout io.Writer
	Stderr io.Writer
	Getwd  func() (string, error)
	IsTTY  func() bool
}

// App is the pm application.
type App struct {
	deps Deps
}

// New creates an App with the given dependencies.
func New(deps Deps) *App {
	return &App{deps: deps}
}

type command struct {
	name    string
	aliases []string
	summary string
	run     func(a *App, args []string) int
	hidden  bool
}

func (a *App) commands() []command {
	return []command{
		{name: "list", aliases: []string{"ls"}, summary: "show the profile table", run: (*App).runList},
		{name: "add", summary: "interactively create a profile", run: (*App).runAdd},
		{name: "remove", aliases: []string{"rm"}, summary: "remove a profile", run: (*App).runRemove},
		{name: "start", summary: "start a profile (create a session or attach)", run: (*App).runStart},
		{name: "stop", summary: "stop a profile's session", run: (*App).runStop},
		{name: "help", summary: "show help", run: (*App).runHelp},
		{name: "completion", summary: "shell completion script", run: (*App).runCompletion},
		{name: "__complete", run: (*App).runCompleteHidden, hidden: true},
	}
}

func (a *App) findCommand(name string) *command {
	cmds := a.commands()
	for i := range cmds {
		if cmds[i].name == name {
			return &cmds[i]
		}
		for _, alias := range cmds[i].aliases {
			if alias == name {
				return &cmds[i]
			}
		}
	}
	return nil
}

// Run parses the command-line arguments and executes the matching command.
func (a *App) Run(args []string) int {
	if len(args) == 0 {
		a.printGeneralHelp()
		return ExitOK
	}

	first := args[0]
	if first == "-h" || first == "--help" {
		a.printGeneralHelp()
		return ExitOK
	}

	cmd := a.findCommand(first)
	if cmd == nil {
		fmt.Fprintf(a.deps.Stderr, "pm: unknown command %q. See pm help\n", first)
		return ExitUsage
	}

	rest := args[1:]
	if !cmd.hidden {
		for _, arg := range rest {
			if arg == "-h" || arg == "--help" {
				a.printCommandHelp(cmd)
				return ExitOK
			}
		}
	}

	return cmd.run(a, rest)
}

// parseInterspersed parses flags anywhere in args and returns the positional arguments.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return positional, nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}

func (a *App) errorf(format string, args ...interface{}) int {
	fmt.Fprintf(a.deps.Stderr, "pm: "+format+"\n", args...)
	return ExitError
}
