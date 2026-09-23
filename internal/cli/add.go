package cli

import (
	"flag"
	"fmt"

	"github.com/zavu1on/pm/internal/profile"
	"github.com/zavu1on/pm/internal/prompt"
)

func (a *App) runAdd(args []string) int {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(a.deps.Stderr)
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return ExitUsage
	}
	if len(positional) > 0 {
		fmt.Fprintln(a.deps.Stderr, "pm: add does not take arguments")
		return ExitUsage
	}

	if !a.deps.IsTTY() {
		return a.errorf("pm add requires an interactive terminal")
	}

	cwd, err := a.deps.Getwd()
	if err != nil {
		return a.errorf("%v", err)
	}

	profiles, err := a.deps.Store.Load()
	if err != nil {
		return a.errorf("%v", err)
	}
	existingNames := make([]string, len(profiles))
	for i, p := range profiles {
		existingNames[i] = p.Name
	}

	defaults := profile.Profile{Name: prompt.DefaultName(cwd), Path: cwd}

	p, err := a.deps.Prompt.ProfileWizard(defaults, existingNames)
	if err != nil {
		return a.handlePromptErr(err)
	}

	if err := a.deps.Store.Add(p); err != nil {
		return a.errorf("%v", err)
	}

	fmt.Fprintf(a.deps.Stdout, "Profile %q saved\n", p.Name)
	return ExitOK
}
