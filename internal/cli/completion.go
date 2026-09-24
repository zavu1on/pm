package cli

import (
	"flag"
	"fmt"
	"strings"
)

const zshCompletionScript = `_pm() {
  local -a commands profiles
  commands=(
    'list:show profiles'
    'add:create a profile'
    'remove:remove a profile'
    'start:start a profile in tmux'
    'stop:stop a profile session'
    'help:show help'
    'completion:completion script'
  )
  if (( CURRENT == 2 )); then
    _describe 'command' commands
    return
  fi
  case $words[2] in
    start|stop|remove|rm)
      (( CURRENT == 3 )) || return
      profiles=(${(f)"$(pm __complete profiles 2>/dev/null)"})
      _describe 'profile' profiles
      ;;
    help)
      (( CURRENT == 3 )) && _describe 'command' commands
      ;;
    completion)
      (( CURRENT == 3 )) && compadd zsh
      ;;
  esac
}
compdef _pm pm
`

func (a *App) runCompletion(args []string) int {
	fs := flag.NewFlagSet("completion", flag.ContinueOnError)
	fs.SetOutput(a.deps.Stderr)
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return ExitUsage
	}
	if len(positional) != 1 {
		fmt.Fprintln(a.deps.Stderr, "pm: usage: pm completion zsh")
		return ExitUsage
	}
	if positional[0] != "zsh" {
		fmt.Fprintf(a.deps.Stderr, "pm: completion for %q is not supported (zsh only)\n", positional[0])
		return ExitUsage
	}
	fmt.Fprint(a.deps.Stdout, zshCompletionScript)
	return ExitOK
}

// runCompleteHidden is the internal `pm __complete profiles` command.
// It never writes to stderr or fails, so it never breaks shell completion.
func (a *App) runCompleteHidden(args []string) int {
	if len(args) != 1 || args[0] != "profiles" {
		return ExitOK
	}
	profiles, err := a.deps.Store.Load()
	if err != nil {
		return ExitOK
	}
	for _, p := range profiles {
		escaped := strings.ReplaceAll(p.Path, ":", `\:`)
		fmt.Fprintf(a.deps.Stdout, "%s:%s\n", p.Name, escaped)
	}
	return ExitOK
}
