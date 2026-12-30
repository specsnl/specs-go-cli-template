---
title: Getting started
weight: 1
---

## Install

Download the archive for your platform from the
[latest release](https://github.com/[[ .RepoName ]]/releases/latest) and put `[[ .ProjectName ]]` on your `PATH`.
[[- if .AddHomebrewCask ]]

Or with Homebrew:

```sh
brew install specsnl/tap/[[ .ProjectName ]]
```

`specsnl/tap/[[ .ProjectName ]]@rc` tracks the newest tag, release candidates included.

The cask installs the bash, zsh and fish completions; see
[Homebrew's shell completion guide](https://docs.brew.sh/Shell-Completion) if your shell doesn't pick them up.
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

## Check

```sh
[[ .ProjectName ]] version
```
