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

## Check

```sh
[[ .ProjectName ]] version
```
