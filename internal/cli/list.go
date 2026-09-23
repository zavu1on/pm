package cli

import (
	"flag"
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"
)

func (a *App) listFlagSet() *flag.FlagSet {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(a.deps.Stderr)
	return fs
}

func (a *App) runList(args []string) int {
	fs := a.listFlagSet()
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return ExitUsage
	}
	if len(positional) > 0 {
		fmt.Fprintf(a.deps.Stderr, "pm: the list command does not take arguments\n")
		return ExitUsage
	}

	profiles, err := a.deps.Store.Load()
	if err != nil {
		return a.errorf("%v", err)
	}

	if len(profiles) == 0 {
		fmt.Fprintln(a.deps.Stdout, "No profiles yet. Create the first one: pm add")
		return ExitOK
	}

	sort.Slice(profiles, func(i, j int) bool { return profiles[i].Name < profiles[j].Name })

	var sessions map[string]bool
	tmuxAvailable := a.deps.Tmux.Available()
	if tmuxAvailable {
		sessions, err = a.deps.Tmux.ListSessions()
		if err != nil {
			return a.errorf("%v", err)
		}
	} else {
		fmt.Fprintln(a.deps.Stderr, "pm: tmux not found in PATH, session status unavailable")
	}

	w := tabwriter.NewWriter(a.deps.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSTATUS\tPATH\tWINDOWS")
	for _, p := range profiles {
		status := "?"
		if tmuxAvailable {
			if sessions[p.Name] {
				status = "● running"
			} else {
				status = "○ stopped"
			}
		}
		names := make([]string, len(p.Windows))
		for i, win := range p.Windows {
			names[i] = win.Name
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", p.Name, status, p.Path, strings.Join(names, ", "))
	}
	_ = w.Flush()
	return ExitOK
}
