# [[ .ProjectName ]] design

The plan: goals, decisions, the CLI, and the package structure. Keep it in step as decisions change.

## Goals

[[ .ProjectDescription ]]

## Decisions

| Decision | Why |
|----------|-----|
|          |     |

## CLI

| Command                                | What it does                    |
|----------------------------------------|---------------------------------|
| `[[ .ProjectName ]] version`           | Print the version               |
| `[[ .ProjectName ]] --version`         | Same as `version --dont-prettify` |
| `[[ .ProjectName ]] --debug <command>` | Write debug diagnostics to stderr |

## Package structure

```text
[[ .ProjectName ]]/
├── main.go          # cmd.ExecuteContext() with Ctrl-C, the single error print, os.Exit
└── internal/
    ├── cmd/         # one file per Cobra command
[[- if .UsesConfigFile ]]
    ├── config/      # finds and decodes [[ .ProjectName ]].yml
[[- end ]]
[[- if .RunsCommands ]]
    ├── infra/       # the Runner every program runs through
    │   └── infratest/   # the fake Runner for the tests
[[- end ]]
    └── util/
        └── exit/    # the exit codes, and the error that carries one out of a command
```
