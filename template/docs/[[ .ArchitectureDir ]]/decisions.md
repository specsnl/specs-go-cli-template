[[ if .AddDocsSite -]]
---
title: Decisions
weight: 2
---
[[- else -]]
# [[ .ProjectName ]] decisions
[[- end ]]

The choices that shape the code, and why. Add a row when you make one, and change the row when you change your mind.

## Design

| Decision | Why |
|----------|-----|
| Only `main` calls `os.Exit` and prints errors | `os.Exit` skips deferred cleanup, and one place to print means no error shows up twice |
| Results go to stdout; diagnostics and errors go to stderr | A script can capture or pipe the output without filtering it |
| Exit codes live in `internal/util/exit` and are never renumbered | Scripts branch on them |
| The first Ctrl-C cancels the context, the second kills the process | A command can stop cleanly, and one that hangs can still be stopped |
| `--version` is a flag of our own, not Cobra's | It shares its output with `version --dont-prettify`, so the two can't differ |
| `Version` is injected at build time, and is `dev` without that | The git tag is the only place that holds the version |
| The help is compared with a golden file | A command or flag that appears or disappears shows up in the diff |
[[- if .AddAction ]]
| The action installs the version of the tag it is called with | One version to pin, and Dependabot raises it |
| The action downloads from the release URLs, not through the API | It needs no token and has no rate limit |
[[- end ]]
[[- if .RunsCommands ]]
| Programs run through `infra.Runner`, never `os/exec` directly | The tests replace every program with a fake; depguard fails the lint on a direct import |
| A cancelled program gets 10 seconds to exit before it is killed | It can clean up, and one that hangs doesn't block the CLI |
[[- end ]]
[[- if .UsesConfigFile ]]
| An unknown key in the config file is an error | A typo never passes as a setting that does nothing |
| Two config files in one directory are an error | Picking one silently would leave the other looking active |
[[- end ]]

## Dependencies

Every direct dependency in `go.mod`; `internal/cmd/docs_test.go` fails when one is missing here.

| Module | Why |
|--------|-----|
| `github.com/spf13/cobra` | The command tree, flag parsing, help and shell completions |
[[- if .UsesConfigFile ]]
| `github.com/adrg/xdg` | Finds the config directory through `$XDG_CONFIG_HOME` |
| `gopkg.in/yaml.v3` | Decodes the config file, and can reject unknown keys |
[[- end ]]
