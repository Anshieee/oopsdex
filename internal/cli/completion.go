package cli

import (
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
)

// commands are all commands with their own options, for the Tab key.
var commands = map[string][]string{
	"explain": {"--json"}, "check": {"--json", "--since"}, "watch": {"--json"}, "dashboard": {"--app"},
	"packages": {"--json"}, "list": nil, "show": nil, "update": nil, "status": nil, "scan": nil, "serve": nil,
	"completion": nil, "help": nil, "version": nil,
}

// completionScripts connect the Tab key of a shell with "oopsdex __complete", which gets the
// words after "oopsdex" up to the cursor and prints what the last one can become. If it prints
// nothing, the shell completes file names. So the scripts contain no names that can get old.
var completionScripts = map[string]string{
	// macOS still has Bash 3.2, so this uses nothing newer. IFS stays as it is, because
	// with another one, that version joins the words.
	"bash": `_oopsdex() {
  COMPREPLY=($(oopsdex __complete "${COMP_WORDS[@]:1:COMP_CWORD}" 2>/dev/null))
}
complete -o default -F _oopsdex oopsdex
`,
	"zsh": `(( $+functions[compdef] )) || { autoload -Uz compinit && compinit }
_oopsdex() {
  local -a found
  found=(${(f)"$(oopsdex __complete "${(@)words[2,CURRENT]}" 2>/dev/null)"})
  if (( $#found )); then compadd -a found; else _files; fi
}
compdef _oopsdex oopsdex
`,
	"fish": `function __oopsdex_complete
  set -l words (commandline -opc)
  set -e words[1]
  set -l word (commandline -ct)
  set -l found (oopsdex __complete $words "$word" 2>/dev/null)
  if set -q found[1]
    printf '%s\n' $found
  else
    __fish_complete_path "$word"
  end
end
complete -c oopsdex -f -a '(__oopsdex_complete)'
`,
	// Windows PowerShell leaves out an empty argument, but turns '""' into one.
	"powershell": `Register-ArgumentCompleter -Native -CommandName oopsdex, oopsdex.exe -ScriptBlock {
  param($word, $line, $cursor)
  $words = @($line.CommandElements | Select-Object -Skip 1 |
    Where-Object { $_.Extent.EndOffset -le $cursor } | ForEach-Object { "$_" })
  if (-not $word) { $words += '""' }
  oopsdex __complete @words 2>$null | ForEach-Object {
    [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
  }
}
`,
}

func runCompletion(args []string, stdout io.Writer) (int, error) {
	if len(args) != 1 {
		return 0, errors.New("name your shell, like: oopsdex completion bash. It knows bash, zsh, fish and powershell")
	}
	script, ok := completionScripts[args[0]]
	if !ok {
		return 0, fmt.Errorf("there is no completion for %q. Oopsdex knows bash, zsh, fish and powershell", args[0])
	}
	fmt.Fprint(stdout, script)
	return exitOK, nil
}

// complete returns what the last word can become. ids are all entries of the handbook.
func complete(words, ids []string) []string {
	if len(words) == 0 {
		return nil
	}
	before, word := words[:len(words)-1], words[len(words)-1]
	if word == `""` { // from newer versions of PowerShell
		word = ""
	}
	var all []string
	switch {
	case slices.Contains(before, "--"): // the command after "watch --"
	case len(before) == 0 && strings.HasPrefix(word, "-"):
		all = []string{"--help", "--version"}
	case len(before) == 0:
		for name := range commands {
			all = append(all, name)
		}
	case strings.HasPrefix(word, "-"):
		all = append([]string{"--help"}, commands[before[0]]...)
	case len(before) > 1: // these commands take one name
	case before[0] == "show":
		all = append(all, ids...)
		if word != "" { // otherwise every entry would be there twice
			all = append(all, shortNames(ids)...)
		}
	case before[0] == "list":
		all = stacks(ids, strings.Contains(word, "/"))
	case before[0] == "completion":
		for shell := range completionScripts {
			all = append(all, shell)
		}
	}
	all = slices.DeleteFunc(all, func(s string) bool { return !strings.HasPrefix(s, word) })
	slices.Sort(all)
	return slices.Compact(all)
}

// shortNames returns the last part of each ID, if "oopsdex show" knows which entry it means.
func shortNames(ids []string) []string {
	count := map[string]int{}
	for _, id := range ids {
		count[path.Base(id)]++
	}
	var names []string
	for name, n := range count {
		if n == 1 {
			names = append(names, name)
		}
	}
	return names
}

// stacks returns the folders of the entries: "php" and "laravel", or as paths "php/laravel".
func stacks(ids []string, asPaths bool) []string {
	var out []string
	for _, id := range ids {
		for dir := path.Dir(id); dir != "."; dir = path.Dir(dir) {
			if asPaths {
				out = append(out, dir)
			} else {
				out = append(out, path.Base(dir))
			}
		}
	}
	return out
}
