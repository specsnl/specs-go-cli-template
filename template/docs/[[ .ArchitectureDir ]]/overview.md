[[ if .AddDocsSite -]]
---
title: Overview
weight: 1
---
[[- else -]]
# [[ .ProjectName ]] architecture
[[- end ]]

What `[[ .ProjectName ]]` is for, the commands it has, and how the code is laid out. The reasons behind it are in
[Decisions]([[ if .AddDocsSite ]]{{< ref "./decisions.md" >}}[[ else ]]./decisions.md[[ end ]]).

`internal/cmd/docs_test.go` compares the commands, the flags and the package structure on this page with the code.

## Goals

[[ .ProjectDescription ]]

## Commands

| Command                      | What it does      |
|------------------------------|-------------------|
| `[[ .ProjectName ]]`         | Print the help    |
| `[[ .ProjectName ]] version` | Print the version |

Cobra adds `help`, `completion` and a `--help` flag on every command.

## Flags

A flag is listed with the command that defines it.

| Flag                                         | What it does                                                     |
|----------------------------------------------|------------------------------------------------------------------|
| `[[ .ProjectName ]] --debug`                 | Write debug diagnostics to stderr; works on every command        |
| `[[ .ProjectName ]] --version`               | Print the bare version, the same as `version --dont-prettify`    |
| `[[ .ProjectName ]] version --dont-prettify` | Print the bare version string, with nothing around it            |

## Package structure

```text
[[ .ProjectName ]]/
[[- if .AddAction ]]
├── action.yml       # the GitHub Action that installs a released [[ .ProjectName ]]
[[- end ]]
├── main.go          # cmd.ExecuteContext() with Ctrl-C, the single error print, os.Exit
└── internal/
    ├── cmd/         # one file per Cobra command: root, version[[ if .RunsCommands ]]; deps, the test seam, in root.go[[ end ]]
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

## How a command runs

1. `main` calls `cmd.ExecuteContext` with a context that the first Ctrl-C or SIGTERM cancels.
2. `NewRootCmd` builds the command tree, and Cobra parses the arguments.
3. The root's `PersistentPreRunE` sets up `log/slog`: on stderr with `--debug`, silent without.
4. The command writes its result to stdout and returns an error, or nil.
5. `main` prints the error once, on stderr, and exits with the code `exit.Of` gives for it. After a signal it exits
   with the signal's code instead, and the error only goes to the debug log.
