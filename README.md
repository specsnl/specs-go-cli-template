# specs-go-cli-template

A [Specs](https://github.com/specsnl/specs-cli) template for Go CLI projects.

It holds what the specsnl Go CLIs ([specs-cli](https://github.com/specsnl/specs-cli),
[labelsync](https://github.com/specsnl/gh-labelsync), [gh-release-changes](https://github.com/specsnl/gh-release-changes)
and [tofu-age](https://github.com/specsnl/tofu-age)) have in common:

- a Cobra command tree with `version` and `--version`, the version injected at build time, and tests;
- Ctrl-C cancelling the running command, exit codes other than 1 through `internal/util/exit`, `--debug` for slog on
  stderr, and golden-file tests with `task test:update`;
- every command run through [Task](https://taskfile.dev) in Docker Compose services, with `task checkall` mirroring CI;
- golangci-lint, with gofmt checked in `task lint` and CI and applied by `task fmt`; goreleaser, markdownlint,
  `.editorconfig`, `AGENTS.md` and `CLAUDE.md`;
- the `CI`, `Markdown` and `Release` workflows with a lockfile for their actions, Dependabot, and rulesets for `main` and `v*` tags. With darwin in
  `Platforms`, CI also runs the Go tests on macOS, and the ruleset for `main` requires them.

## Install/Usage instructions

**Requirements:**

- [Specs CLI](https://github.com/specsnl/specs-cli)
- [Task](https://taskfile.dev) and Docker, for the post-use hook that aligns the Markdown tables
- [gh](https://cli.github.com), logged in, with the [actions-lock](https://github.com/github/gh-actions-lock) extension
  (`gh extension install github/gh-actions-lock`), for the post-use hook that writes `.github/workflows/actions.lock`.
  Without them the hook only warns; run `task actions:lock` in the project later, because its CI fails without the
  lockfile

Download the template and store it locally:

```bash
specs template download specsnl/specs-go-cli-template go-cli
specs template use go-cli <dir-name>
```

Or use it directly without downloading:

```bash
specs use specsnl/specs-go-cli-template <dir-name>
```

Then create the GitHub repository, push, and import the rulesets in `.github/rulesets/` under the repository's
Settings → Rules → Rulesets.

## Variables

| Variable             | Default                      | What it does                                                                                                                                                                                        |
|----------------------|------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `ProjectName`        | `acme`                       | The binary, and the name of the images and casks                                                                                                                                                    |
| `ProjectDescription` | `An Acme command-line tool.` | One sentence, used in the README, the command's help and the cask                                                                                                                                   |
| `RepoName`           | `specsnl/acme`               | The GitHub repository; the Go module is `github.com/<RepoName>`                                                                                                                                     |
| `Platforms`          | `linux and darwin`           | Or `linux` only, for a tool that only runs on servers, or `darwin` only, for one that only runs on a Mac. Always amd64 and arm64                                                                    |
| `UseDockerfile`      | `true`                       | A `Dockerfile` for the builds, with hadolint and the `Dockerfile lint` job. Without it, Task builds in the `golang` image                                                                           |
| `PublishImage`       | `false`                      | Needs the Dockerfile and linux. Publishes `ghcr.io/<RepoName>` (scratch) and `-debian` on every release, with smoke tests                                                                           |
| `AddDocsSite`        | `false`                      | A Hugo site on the Hextra theme in `docs/`, published with GitHub Pages                                                                                                                             |
| `DocsDomain`         | `<ProjectName>.specs.dev`    | Only with the docs site: its base URL. Set the same custom domain in the repository's Pages settings                                                                                                |
| `AddHomebrewCask`    | `false`                      | The `<name>` and `<name>@rc` casks in `specsnl/homebrew-tap`, which install the shell completions; needs the `HOMEBREW_TAP_GITHUB_TOKEN` org secret                                                 |
| `SignMacBinaries`    | `false`                      | Needs darwin. Signs the darwin binaries with the org's Developer ID and has Apple notarize them, so Gatekeeper runs them; needs the five `MACOS_*` org secrets                                      |
| `AddAction`          | `false`                      | Needs a public repository. An `action.yml`, so other repositories install a release with `uses: <RepoName>@<tag>`; once public, CI tests the latest stable release on every platform                |
| `RunsCommands`       | `false`                      | `internal/infra`: a `Runner` for the programs the CLI runs, a recording fake in `infratest`, and the `deps` seam in `root.go` with a test harness. depguard keeps `os/exec` inside `internal/infra` |
| `UsesConfigFile`     | `false`                      | `internal/config`: a `<ProjectName>.yml` found in the working directory, then in `$XDG_CONFIG_HOME/<ProjectName>`, decoded with `yaml.v3` over the defaults; unknown keys are an error              |

Pass them with `--arg`, e.g. `--arg ProjectName=herdr-autostop --arg Platforms=linux`, or answer the prompts.

Left out on purpose, because only one or two of the CLIs have them: vhs demo recordings, gh extension assets and
an integration-test job. Also left out: the `App` struct, the output writer with `--output json` and TTY detection,
and one package for every sentinel error. They pay off once a CLI has several persistent flags and JSON output, and
they bring lipgloss with them; until then `NewRootCmd()` with `SetOut`/`SetErr` (and the `deps` seam of
`RunsCommands`) does the same for the tests.

## Developing the template

The template uses `[[ ]]` delimiters, so the `{{ }}` of the workflows, Taskfiles and Hugo pass through untouched.
``template/[[`.gitignore`]]`` renders to `.gitignore`; under its plain name it would apply to this repository.

Put the files of an option under one conditional directory, so the condition is written once: a directory whose name
renders empty is skipped with everything under it. Two source directories may render to the same path, so the docs
site lives in `template/[[ if .AddDocsSite ]]docs[[ end ]]/` and merges into the `docs/` that always holds the
architecture pages.

Those pages are in `template/docs/[[ .ArchitectureDir ]]/`, which renders to `docs/content/docs/architecture/` with the
docs site and to `docs/architecture/` without. `internal/cmd/docs_test.go` in the project fails when their commands,
flags, package structure or dependencies differ from the code, so change them together with the template's Go code.

```bash
task check                # validate, check:files and check:case for every case
task validate             # validate the template
task check:own            # check the workflow and the README of the template itself
task check:files          # render every case without hooks, and check its files (see below)
task check:case:default   # render one case with its hooks and run the project's own checks
task check:macos          # render the full case and run its Go tests on this Mac, without Docker
task test                 # render into ../specs-go-cli-template-test to push to the test repository
task actions:lock         # write .github/workflows/actions.lock again
task update               # save this checkout as the local specs-go-cli-template template
```

A case is a values file in `cases/`; what it leaves out gets its default. CI runs every file in that directory, on
each pull request and every week, so a new case only needs a new file: `default`, `full` (every option), `minimal` (no
Dockerfile, linux only), `darwin` (darwin only, with the cask; `PublishImage` is set and must drop out),
`commands-only` and `config-only` (`RunsCommands` and `UsesConfigFile` each without the other) and `special-characters`.

In each, `task check:case:<case>` runs `task checkall`, `task build` and `task release:dry-run`, and verifies the
lockfile of the actions, which needs `gh` and its extension; when the project has them it also runs `task image:smoke`
and `task docs:build`.

`task check:files` checks the JSON, YAML, TOML and GitHub workflows, and the links between the Markdown files.

The images of the tools for `task check:own` and `task check:files` are in `compose.yml`, where Dependabot keeps them up
to date.

The ruleset for `main` requires the `CI gate` check: it fails when any other job does, and its name doesn't change with
the cases. The ruleset is in `.github/rulesets/`, but GitHub does not read it from there: import it under the
repository's Settings → Rules → Rulesets after changing it.

The workflow of this repository has a lockfile of its own, `.github/workflows/actions.lock`, apart from the one the
post-use hook writes in a new project. After changing a `uses:` in `.github/workflows/`, run `task actions:lock` and
commit the lockfile with it: the `Actions lockfile` job fails when they don't match. Dependabot updates both.

[specs-go-cli-template-test](https://github.com/specsnl/specs-go-cli-template-test) is where a render runs on
GitHub: `task test -- --arg PublishImage=true`, then `git push --force origin main` in the render.

Run `task --list` for every task.

## License

The MIT License (MIT). Please see [License File](LICENSE) for more information.
