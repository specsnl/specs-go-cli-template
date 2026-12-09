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

## Development

Every command runs through [Task](https://taskfile.dev) and Docker; see [AGENTS.md](AGENTS.md).

```bash
task checkall   # every check CI runs
task build      # ./[[ .ProjectName ]] for this machine
```

The first of these creates `go.sum` with `go mod tidy`; commit it.

## License

The MIT License (MIT). Please see [License File](LICENSE) for more information.
