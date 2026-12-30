# [[ .ProjectName ]]

[[ .ProjectDescription ]]
[[- if .AddDocsSite ]]

Documentation: <https://[[ .DocsDomain ]]/>
[[- end ]]

## Install

Download the archive for your platform from the [latest release](https://github.com/[[ .RepoName ]]/releases/latest).
Each release has `[[ .ProjectName ]]_<os>_<arch>.tar.gz` for [[ .Platforms ]] on amd64
and arm64, and a `checksums.txt`.
[[- if .AddHomebrewCask ]]

Or with Homebrew:

```bash
brew install specsnl/tap/[[ .ProjectName ]]
```

The cask installs the bash, zsh and fish completions. If your shell doesn't pick them up, see
[Homebrew's shell completion guide](https://docs.brew.sh/Shell-Completion). Without Homebrew, see
`[[ .ProjectName ]] completion --help`.
[[- end ]]
[[- if .WithImage ]]

Or as a container image, `[[ .Image ]]:<version>` (scratch) or `[[ .Image ]]:<version>-debian`:

```bash
docker run --rm [[ .Image ]] version
```
[[- end ]]
[[- if .AddAction ]]

In a GitHub Actions workflow, this repository is the action that installs it. The tag is also the version, so Dependabot
raises both at once; replace `v1.2.3` with a [release](https://github.com/[[ .RepoName ]]/releases):

```yaml
- uses: [[ .RepoName ]]@v1.2.3
- run: [[ .ProjectName ]] version
```

Called with a commit SHA or a branch, the action installs the latest stable release; set its `version` input to pin one.
[[- end ]]
[[- if .AddHomebrewCask ]]

### Release candidates

The `@rc` cask follows every tag, release candidates (`v1.2.0-rc.1`) included:

```bash
brew install specsnl/tap/[[ .ProjectName ]]@rc
```

`brew upgrade specsnl/tap/[[ .ProjectName ]]@rc` moves to the newest tag. Both casks install `[[ .ProjectName ]]`, so
install one at a time: to switch, `brew uninstall` the one you have first.
[[- end ]]

## Usage

```bash
[[ .ProjectName ]] version
```

[[- if .UsesConfigFile ]]

## Configuration

`[[ .ProjectName ]]` reads `[[ .ProjectName ]].yml` (or `[[ .ProjectName ]].yaml`) from the working directory, else from
`$XDG_CONFIG_HOME/[[ .ProjectName ]]/` (`~/.config/[[ .ProjectName ]]/`). Every key is optional; an unknown key is an error.

```yaml
greeting: Hello
```
[[- end ]]

## Development

Every command runs through [Task](https://taskfile.dev) and Docker; see [AGENTS.md](AGENTS.md).

```bash
task checkall   # every check CI runs[[ if .WithDarwin ]] on Linux[[ end ]]
task build      # ./[[ .ProjectName ]] for this machine
```

The first of these creates `go.sum` with `go mod tidy`; commit it.

## License

The MIT License (MIT). Please see [License File](LICENSE) for more information.
