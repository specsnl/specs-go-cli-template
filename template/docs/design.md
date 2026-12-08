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
    [[ if or .UsesConfigFile .RunsCommands ]]├[[ else ]]└[[ end ]]── cmd/         # one file per Cobra command
[[- if .UsesConfigFile ]]
    [[ if .RunsCommands ]]├[[ else ]]└[[ end ]]── config/      # finds and decodes [[ .ProjectName ]].yml
[[- end ]]
[[- if .RunsCommands ]]
    └── infra/       # the Runner every program runs through
        └── infratest/   # the fake Runner for the tests
[[- end ]]
```
