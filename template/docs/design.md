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

## Package structure

```text
[[ .ProjectName ]]/
├── main.go          # cmd.Execute(), the single error print, os.Exit
└── internal/
[[- if .RunsCommands ]]
    ├── cmd/         # one file per Cobra command
    └── infra/       # the Runner every program runs through
        └── infratest/   # the fake Runner for the tests
[[- else ]]
    └── cmd/         # one file per Cobra command
[[- end ]]
```
