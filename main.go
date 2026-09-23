package main

import (
	"os"

	"github.com/zavu1on/pm/internal/cli"
	"github.com/zavu1on/pm/internal/profile"
	"github.com/zavu1on/pm/internal/prompt"
	"github.com/zavu1on/pm/internal/tmux"
	"golang.org/x/term"
)

func defaultDeps() cli.Deps {
	configPath, err := profile.ConfigPath(os.Getenv)
	if err != nil {
		configPath = ""
	}
	return cli.Deps{
		Store:  profile.NewStore(configPath),
		Tmux:   tmux.NewClient(os.Getenv),
		Prompt: prompt.New(),
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Getwd:  os.Getwd,
		IsTTY:  func() bool { return term.IsTerminal(int(os.Stdin.Fd())) },
	}
}

func main() {
	os.Exit(cli.New(defaultDeps()).Run(os.Args[1:]))
}
