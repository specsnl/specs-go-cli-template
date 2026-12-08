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

`specsnl/tap/[[ .ProjectName ]]@rc` tracks the newest tag, release candidates included.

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
task checkall   # every check CI runs
task build      # ./[[ .ProjectName ]] for this machine
```

The first of these creates `go.sum` with `go mod tidy`; commit it.

## License

The MIT License (MIT). Please see [License File](LICENSE) for more information.
