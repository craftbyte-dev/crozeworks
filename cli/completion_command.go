package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/climate"
	"github.com/craftbyte-dev/crozeworks/explain"
	"github.com/craftbyte-dev/crozeworks/wood"
)

func init() {
	register("completion", command{
		summary: "a shell completion script for bash, zsh or fish",
		usage:   "crozeworks completion bash|zsh|fish",
		run:     runCompletion,
	})
	examples["completion"] = "crozeworks completion bash"
}

// optionValues are the words an option's value can complete to.
func optionValues() map[string][]string {
	var casks, stores, oaks []string
	for _, c := range cask.Catalogue() {
		casks = append(casks, c.Name)
	}
	for _, s := range climate.Stores() {
		stores = append(stores, s.Name)
	}
	for _, s := range wood.List() {
		oaks = append(oaks, strings.ReplaceAll(s.Name, " ", "\\ "))
	}
	return map[string][]string{
		"--cask": casks, "--type": casks, "--climate": climateNames(), "--store": stores, "--oak": oaks,
		"--units": {"si", "us", "imperial"}, "--position": {"side", "head"}, "--colour": {"age", "fill", "leak"},
		"--sort": {"id", "age", "strength", "place"}, "--per": {"lpa", "pg"},
		"--scheme": {"us-federal", "us-federal-flat"},
	}
}

func optionWords(cmd string) string {
	var words []string
	for _, f := range optionsOf(cmd) {
		words = append(words, "--"+f.Name)
	}
	return strings.Join(words, " ")
}

func runCompletion(e env, args []string) error {
	fs := flags("completion")
	shells, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(shells) != 1 {
		return usagef("name one shell: bash, zsh or fish")
	}
	all := strings.Join(append(names(), "help", "version"), " ")
	values := optionValues()
	var b strings.Builder
	switch shells[0] {
	case "bash":
		b.WriteString("# crozeworks completion for bash: source this file, or put it in bash_completion.d\n")
		b.WriteString("_crozeworks() {\n  local cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD-1]}\n")
		fmt.Fprintf(&b, "  if [ \"$COMP_CWORD\" -eq 1 ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n", all)
		fmt.Fprintf(&b, "  if [ \"${COMP_WORDS[1]}\" = help ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n",
			strings.Join(names(), " "))
		fmt.Fprintf(&b, "  if [ \"${COMP_WORDS[1]}\" = explain ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n",
			strings.Join(explain.Topics(), " "))
		b.WriteString("  case $prev in\n")
		for _, opt := range []string{"--cask", "--type", "--climate", "--store", "--units", "--position", "--colour", "--sort", "--per", "--scheme"} {
			fmt.Fprintf(&b, "    %s) COMPREPLY=($(compgen -W %q -- \"$cur\")); return ;;\n", opt, strings.Join(values[opt], " "))
		}
		b.WriteString("  esac\n  case ${COMP_WORDS[1]} in\n")
		for _, n := range names() {
			fmt.Fprintf(&b, "    %s) opts=%q ;;\n", n, optionWords(n))
		}
		b.WriteString("    *) opts=\"\" ;;\n  esac\n")
		b.WriteString("  if [[ $cur == -* ]]; then\n    COMPREPLY=($(compgen -W \"$opts\" -- \"$cur\"))\n  else\n    COMPREPLY=($(compgen -f -- \"$cur\"))\n  fi\n}\n")
		b.WriteString("complete -o filenames -F _crozeworks crozeworks\n")
	case "zsh":
		b.WriteString("#compdef crozeworks\n# crozeworks completion for zsh: put this file on your fpath as _crozeworks\n")
		b.WriteString("_crozeworks() {\n  local -a cmds\n  cmds=(\n")
		for _, n := range names() {
			fmt.Fprintf(&b, "    %q\n", n+":"+strings.ReplaceAll(commands[n].summary, ":", ""))
		}
		b.WriteString("  )\n  if (( CURRENT == 2 )); then\n    _describe command cmds\n    return\n  fi\n  case $words[2] in\n")
		for _, n := range names() {
			if n == "explain" {
				fmt.Fprintf(&b, "    explain) _values topic %s ;;\n", strings.Join(explain.Topics(), " "))
				continue
			}
			fmt.Fprintf(&b, "    %s) _arguments %s '*:file:_files' ;;\n", n, zshOptions(n, values))
		}
		b.WriteString("  esac\n}\n_crozeworks \"$@\"\n")
	case "fish":
		b.WriteString("# crozeworks completion for fish: put this file in ~/.config/fish/completions\n")
		b.WriteString("complete -c crozeworks -f\n")
		for _, n := range names() {
			fmt.Fprintf(&b, "complete -c crozeworks -n __fish_use_subcommand -a %s -d %q\n", n, commands[n].summary)
		}
		for _, n := range names() {
			for _, f := range optionsOf(n) {
				line := fmt.Sprintf("complete -c crozeworks -n '__fish_seen_subcommand_from %s' -l %s -d %q", n, f.Name, f.Usage)
				if v, ok := values["--"+f.Name]; ok {
					line += fmt.Sprintf(" -xa %q", strings.ReplaceAll(strings.Join(v, " "), "\\ ", "_"))
				}
				b.WriteString(line + "\n")
			}
		}
		fmt.Fprintf(&b, "complete -c crozeworks -n '__fish_seen_subcommand_from explain' -a %q\n", strings.Join(explain.Topics(), " "))
	default:
		return usagef("no completion for %q: bash, zsh or fish", shells[0])
	}
	_, err = fmt.Fprint(e.stdout, b.String())
	return err
}

func zshOptions(cmd string, values map[string][]string) string {
	var parts []string
	for _, f := range optionsOf(cmd) {
		u := strings.NewReplacer("'", "", "[", "(", "]", ")", ":", " ").Replace(f.Usage)
		spec := fmt.Sprintf("'--%s[%s]", f.Name, u)
		if v, ok := values["--"+f.Name]; ok {
			spec += fmt.Sprintf(":%s:(%s)", f.Name, strings.Join(v, " "))
		}
		parts = append(parts, spec+"'")
	}
	return strings.Join(parts, " ")
}
