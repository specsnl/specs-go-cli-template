# [[ .ProjectName ]]

- **Binary:** `[[ .ProjectName ]]`
- **Module:** `[[ .GoModule ]]`

[[ .ProjectDescription ]] Scaffolded from
[`specsnl/specs-go-cli-template`](https://github.com/specsnl/specs-go-cli-template); structure and conventions
mirror [`specsnl/gh-labelsync`](https://github.com/specsnl/gh-labelsync) and
[`specsnl/tofu-age`](https://github.com/specsnl/tofu-age).

## Commands

**Every command runs through [Task](https://taskfile.dev).** Never invoke `docker compose`, `go`, or `npx`
directly — the Taskfile wraps Docker Compose services that pin the Go, golangci-lint, goreleaser and Node
versions, and set the shared build caches. Running the underlying tool directly uses whatever happens to be
installed locally, which is not what CI runs.

The `volume-init` service creates the cache directories in the shared volume and hands them to the host user.
Task runs it before any other service, with `docker compose run --rm` and at most once per invocation, so a run
leaves no stopped containers behind.

Run `task --list` for the full set. The ones used most:

| Command | What it does |
|---|---|
| `task checkall` | The checks of CI[[ if .WithDarwin ]] on Linux[[ end ]]: `tidy:check`, `lint`,[[ if .UseDockerfile ]] `lint:docker`,[[ end ]] `test`, `release:check`, `md:check` |
| `task tidy:check` | `go mod tidy -diff` — fails if `go.mod`/`go.sum` are untidy |
| `task tidy` | `go mod tidy` |
| `task lint` | `golangci-lint run` — the linters, and gofmt for unformatted files |
| `task lint:fix` | `golangci-lint run --fix` — also rewrites unformatted files |
| `task fmt` | `golangci-lint fmt` — format the Go code with gofmt |
[[- if .UseDockerfile ]]
| `task lint:docker` | `hadolint Dockerfile` |
[[- end ]]
| `task test` | `go test -race ./...` |
| `task test:update` | Rewrite the `testdata/*.golden` files from what the tests produce now; read the diff |
| `task md:check` | markdownlint over every Markdown file |
| `task md:fix` | Align Markdown tables, then apply autofixable rules |
| `task build` | Build `./[[ .ProjectName ]]` for this machine |
| `task actions:lock` | Write `.github/workflows/actions.lock`; runs on the host, with your `gh` login |
| `task release:check` | Validate `.goreleaser.yml` |
| `task release:dry-run` | Build a snapshot release — the archives and `checksums.txt` — into `dist/` |
[[- if .WithImage ]]
| `task image:build` | Build the `binary` and `debian` runtime images for this machine |
| `task image:smoke` | Build both images and run `test/image.bats` against them, as CI does |
[[- end ]]
[[- if .AddDocsSite ]]
| `task docs:serve` | Hugo dev server with live reload at <http://localhost:1313> |
| `task docs:preview` | Build the static site and serve it over nginx at <http://localhost:8080> |
| `task docs:build` | Build the static site into `docs/public/` |
| `task docs:mod:tidy` | Tidy the Hextra Hugo module in `docs/go.mod` |
[[- end ]]
| `task dc:shell` | Shell into the `go-builder` service |

[[ if .WithDarwin -]]
Run `task checkall` before pushing; it mirrors CI, apart from the Go tests on macOS[[ if .AddAction ]], the action[[ end ]] and the checks of `actions.lock`
and the Go version, which only CI runs. Every step reports; none of them writes. `task build` runs `task lint` first,
but not the tests or the Markdown checks.
[[- else -]]
Run `task checkall` before pushing; it mirrors CI, apart from [[ if .AddAction ]]the action and [[ end ]]the checks of `actions.lock` and the Go version, which
only CI runs. Every step reports; none of them writes. `task build` runs `task lint` first, but not the tests or the
Markdown checks.
[[- end ]]

A new project ships without `go.sum`. The first task that needs it — `build`, `test`, `lint`, `checkall` and the
like — runs `go mod tidy` to create it. Commit that `go.sum`: CI runs `go mod tidy -diff` and fails without it.

## Workflow

- **Always work on a branch off `main`.** Implementing an issue starts with
  `git checkout -b <type>/<short-slug> main` — never commit to `main` directly. Changes reach `main` through a
  pull request, merged with a merge commit.
- **One issue, one branch, one pull request.** Reference the issue in the PR description so it closes on merge.
- **Run `task checkall` before pushing.**
- **Close the loop against the issue.** Before opening the PR, re-read the issue, tick the checkboxes the change
  satisfies, and say plainly in the PR what is left unticked and why.

## Releasing

Push a `v`-prefixed tag (`v1.2.0`, or `v1.2.0-rc.1` for a release candidate). The `Release` workflow then:

- runs goreleaser, which [[ if .WithSigning ]]signs the darwin binaries with the organisation's Developer ID, has Apple
  notarize them, and [[ end ]]publishes the archives and `checksums.txt` to a GitHub release;
[[- if .AddHomebrewCask ]]
- updates the `[[ .ProjectName ]]@rc` cask in `specsnl/homebrew-tap` on every tag, and the `[[ .ProjectName ]]` cask on
  finals only;
[[- end ]]
[[- if .WithImage ]]
- publishes `[[ .Image ]]:<version>` (scratch) and `[[ .Image ]]:<version>-debian` for linux/amd64 and
  linux/arm64.
[[- end ]]
[[- if .AddAction ]]

The tag also releases the action in `action.yml`. Until the workflow is done, `uses: [[ .RepoName ]]@<tag>` fails on that
tag, because its archives aren't there yet. The `Action (...)` jobs in CI install the latest stable release. They are
skipped as long as the repository is private, and fail in a public one until there is a stable release, so release right
after making it public. The ruleset doesn't require them.
[[- end ]]
[[- if .WithSigning ]]

Signing needs five organisation secrets, the files in base64:

- `MACOS_SIGN_P12` and `MACOS_SIGN_PASSWORD`: the Developer ID Application certificate and its password;
- `MACOS_NOTARY_KEY`, `MACOS_NOTARY_KEY_ID` and `MACOS_NOTARY_ISSUER_ID`: the App Store Connect API key.

A release fails without them, so an unsigned binary never ships; `task release:dry-run` builds unsigned.
[[- end ]]

The rulesets for `main` and for tags are in `.github/rulesets/`; import them under the repository's Settings → Rules →
Rulesets.

## Conventions

- **The product goes to stdout; diagnostics and errors go to stderr.**
- **`main` is the only place that calls `os.Exit`, and the only place that prints an error.** Commands return
  errors. The root sets `SilenceUsage` and `SilenceErrors`, so Cobra prints neither a usage block nor its own
  copy of the error.
- **Exit codes come from `internal/util/exit`.** Any error exits 1. A command that has to exit with another code
  returns an `*exit.Err`; one with a nil `Err` reports an outcome the command already wrote, and `main` prints
  nothing for it. Add new codes to `exit.go`, and never renumber one: scripts branch on them.
- **Ctrl-C cancels `cmd.Context()`.** `main` runs the tree with a context that SIGINT and SIGTERM cancel, tells the
  user it is stopping, and exits 130 (SIGINT) or 143 (SIGTERM) without printing the command's error. Pass
  `cmd.Context()` to everything that can block, so a command stops cleanly; a second Ctrl-C kills the process.
  `context.Cause(cmd.Context())` has a `Signal()` method that says which signal it was.
- **Diagnostics for whoever debugs [[ .ProjectName ]] go through `log/slog`**, which writes to stderr with `--debug`
  and nothing without. What a user should read goes to the command's own streams.
- **Sentinel errors are always wrapped with `%w`**, so `errors.Is` keeps matching through every layer that adds
  context.
- **Code changes require tests and docs, in the same change.** Add or update `*_test.go` files covering the changed
  behaviour, and update the architecture pages in `docs/[[ .ArchitectureDir ]]/`: `overview.md` for commands, flags,
  packages and how a command runs, `decisions.md` for design choices and dependencies. Update the README only when
  what [[ .ProjectName ]] *is*, or how it is installed, changes.
- **`internal/cmd/docs_test.go` keeps the architecture pages in step with the code.** It fails when a command, flag,
  package or direct dependency is missing from them, or is listed but gone. It can't check the prose: reread that
  yourself.
- **Tests default to stdlib `testing`.** No test framework dependency. Prefer table-driven tests, and drive
  commands through `cmd.NewRootCmd()` with `SetOut`/`SetErr` pointed at buffers, so a test asserts on exactly
  what reaches each stream.
- **Output longer than a line is compared with a golden file** in the package's `testdata/`, through
  `assertGolden` (`internal/cmd/golden_test.go`; copy it to another package that needs it). `task test:update`
  rewrites the files; the root's help is one, so a new command or flag shows up there.
[[- if .RunsCommands ]]
- **Run programs through the `infra.Runner`, never `os/exec` directly.** A command gets its runner from
  `d.runnerFor(cmd)`; the tests in `internal/cmd` build the tree with `newRootCmd(deps{...})` through the harness
  in `harness_test.go`, whose `infratest.Runner` records every call and answers it through `Handle`, so no test
  runs a real program. depguard fails `task lint` on an `os/exec` import outside `internal/infra`.
- **A cancelled program gets `Grace` (10s) to exit before it is killed.** After Ctrl-C the `ExecRunner` sends it
  nothing, since the terminal already sent it SIGINT; after anything else it sends SIGTERM.
- **Anything else a test has to replace goes into `deps`** in `root.go`: the environment, a clock, an HTTP
  client. `NewRootCmd` passes the real ones.
[[- end ]]
[[- if .UsesConfigFile ]]
- **The config file is `[[ .ProjectName ]].yml` (or `.yaml`)**, read by `internal/config` from the working directory,
  else from `$XDG_CONFIG_HOME/[[ .ProjectName ]]`. A new setting is a field on `config.Config` with a `yaml` tag, its
  default in `Default()` and its checks in `Validate()`. Unknown keys are an error, so a typo never passes as a
  setting that does nothing. Tests call `config.LoadFrom` or `config.Parse`, never `Load`, which reads the real
  directories.
[[- end ]]
- **`Version` stays at `internal/cmd.Version`.** [[ if .UseDockerfile ]]The Dockerfile[[ else ]]`task build`[[ end ]] and `.goreleaser.yml` inject it by that path with
  `-ldflags -X`, and a test asserts that they still do.
[[- if .AddAction ]]
- **`action.yml` downloads the archives by name.** Change the names in `.goreleaser.yml` and `action.yml` together; a
  test asserts that they match.
[[- end ]]
- **Raise the version of a tool in one place.** golangci-lint[[ if .AddDocsSite ]], goreleaser and Hugo[[ else ]] and goreleaser[[ end ]] only in `compose.yml`: the
  workflows read their versions from the image tags.[[ if .WithImage ]] bats, bats-support and bats-assert only in the
  Dockerfile, where `ci.yml` reads them.[[ end ]]
- **Raise Go in two places at once:** the `go` directive in `go.mod` and the `golang` image in [[ if .UseDockerfile ]]the Dockerfile[[ else ]]`compose.yml`[[ end ]].
  CI fails when they differ, also on a Dependabot pull request that raises only the image.
- **The workflows name full versions of actions, and `.github/workflows/actions.lock` holds their commits**, which are
  what GitHub runs. After changing a `uses:`, run `task actions:lock` and commit the lockfile with it: a workflow that
  doesn't match the lockfile doesn't start, and the `Actions lockfile` job fails. Dependabot updates both, in one pull
  request for all actions.
[[- if .WithImage ]]
  A lockfile doesn't cover reusable workflows: those of `specsnl/github-actions` stay pinned by tag.
[[- end ]]

## Package layout

The annotated tree is in [overview.md](./docs/[[ .ArchitectureDir ]]/overview.md#package-structure).

## Documentation

| File | Description |
|---|---|
| [overview.md](./docs/[[ .ArchitectureDir ]]/overview.md) | Goals, commands and flags, package structure, how a command runs |
| [decisions.md](./docs/[[ .ArchitectureDir ]]/decisions.md) | The design choices and the dependencies, with their reasons |
[[- if .AddDocsSite ]]
| `docs/content/` | The Hugo site on the Hextra theme, published at <https://[[ .DocsDomain ]]/> by the `Deploy Documentation` workflow on pushes to `main` that touch `docs/` or `compose.yml` |
[[- end ]]
