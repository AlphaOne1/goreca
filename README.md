<!-- SPDX-FileCopyrightText: 2027 The goreca contributors.
     SPDX-License-Identifier: MPL-2.0
-->

<!-- markdownlint-disable MD013 MD033 MD041 -->
<p align="center">
    <img src="goreca_logo.svg" width="25%" alt="Logo"><br>
    <a href="https://github.com/AlphaOne1/goreca/blob/HEAD/go.mod"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://img.shields.io/github/go-mod/go-version/AlphaOne1/goreca"
             alt="Go Version">
    </a>
    <a href="https://github.com/AlphaOne1/goreca/releases"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://img.shields.io/github/v/release/AlphaOne1/goreca"
             alt="Latest Release">
    </a>
    <a href="https://github.com/AlphaOne1/goreca/actions/workflows/test.yml"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://github.com/AlphaOne1/goreca/actions/workflows/test.yml/badge.svg"
             alt="Test Pipeline Result">
    </a>
    <a href="https://github.com/AlphaOne1/goreca/actions/workflows/github-code-scanning/codeql"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://github.com/AlphaOne1/goreca/actions/workflows/github-code-scanning/codeql/badge.svg"
             alt="CodeQL Pipeline Result">
    </a>
    <a href="https://github.com/AlphaOne1/goreca/actions/workflows/security.yml"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://github.com/AlphaOne1/goreca/actions/workflows/security.yml/badge.svg"
             alt="Security Pipeline Result">
    </a>
    <a href="https://github.com/AlphaOne1/goreca/actions/workflows/scorecard.yml"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/AlphaOne1/0f47fabbef81ed7bcc00e34da9d5d78a/raw/goreca-1519184834-classic-badge.json"
             alt="Go Report (goreca, level classic)">
    </a>
    <a href="https://github.com/AlphaOne1/goreca/actions/workflows/scorecard.yml"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/AlphaOne1/0f47fabbef81ed7bcc00e34da9d5d78a/raw/goreca-1519184834-high-badge.json"
             alt="Go Report (goreca, level high)">
    </a>
    <a href="https://app.codecov.io/gh/AlphaOne1/goreca"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://codecov.io/gh/AlphaOne1/goreca/graph/badge.svg"
             alt="Code Coverage">
    </a>
    <!-- TODO: register at https://www.bestpractices.dev and replace <PROJECT_ID>
    <a href="https://www.bestpractices.dev/projects/<PROJECT_ID>"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://www.bestpractices.dev/projects/<PROJECT_ID>/badge"
             alt="OpenSSF Best Practices">
    </a>
    <a href="https://www.bestpractices.dev/projects/<PROJECT_ID>"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://www.bestpractices.dev/projects/<PROJECT_ID>/baseline"
             alt="OpenSSF Baseline">
    </a>
    -->
    <a href="https://scorecard.dev/viewer/?uri=github.com/AlphaOne1/goreca"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://api.scorecard.dev/projects/github.com/AlphaOne1/goreca/badge"
             alt="OpenSSF Scorecard">
    </a>
    <a href="https://api.reuse.software/info/github.com/AlphaOne1/goreca"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://api.reuse.software/badge/github.com/AlphaOne1/goreca"
             alt="REUSE compliance">
    </a>
    <a href="https://slsa.dev"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://slsa.dev/images/gh-badge-level3.svg"
             alt="SLSA Level 3">
    </a>
    <a href="https://pkg.go.dev/github.com/AlphaOne1/goreca/grade"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://pkg.go.dev/badge/github.com/AlphaOne1/goreca/grade.svg"
             alt="Go Reference">
    </a>
</p>
<!-- markdownlint-enable MD013 MD033 MD041 -->

# goreca

**goreca** /ɡoʊˈriːkə/ (*go-REE-ka*), from **Go re**port **ca**rd.

*Eureka for your Go code.* [Go Report Card](https://github.com/gojp/goreportcard)
shut down its service on July 1st, 2026. `goreca` brings back the grade and
the badge, without a central service: an action grades your project in your
own workflow and publishes the badge to a branch of your repository (or a
GitHub gist). It runs on GitHub and on [Forgejo](https://forgejo.org/)
(and Gitea).

* **Same grade:** the default level `classic` uses the checks, weights and
  grade thresholds of Go Report Card (gofmt -s, go vet, gocyclo, ineffassign,
  misspell, license). Current tool versions may find a little more than the
  old service did, see [differences](#differences-to-goreportcard).
* **Same badge:** label `go report`, grade and colors as before.
* **Full report:** as Markdown in the job summary of every run (on Forgejo
  next to the badge), with links to the affected lines.
* **More than before, if you want:** pull request checks with a minimum
  score, and stricter [levels](#levels) based on
  [golangci-lint](https://golangci-lint.run/).
* **Everything stays with you:** no service, no account, no token to
  create, no upload of your code. The command line tool runs locally just as well.

## Quick start

### 1. Add the workflow

Create `.github/workflows/goreca.yml`:

```yaml
name: Go Report

on:
  push:
    branches: [master]   # your default branch
  pull_request:

permissions:
  contents: read

jobs:
  goreca:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7

      - uses: AlphaOne1/goreca@v0.1.0   # or pin the commit SHA of the release
```

That is all it takes for a graded report: every run shows grade and findings
in its job summary. Pull requests are graded the same way; add
`threshold: 80` to let them fail below 80 %.

### 2. Publish the badge

The action writes the badge to a branch of your repository, e.g.
`goreca-badges`. The automatic token of the workflow run suffices, there is
no secret to set up. Let the job write to the repository and name the branch:

```yaml
jobs:
  goreca:
    runs-on: ubuntu-latest
    permissions:
      contents: write   # push to the badge branch
    steps:
      - uses: actions/checkout@v7

      - uses: AlphaOne1/goreca@v0.1.0
        with:
          badge-branch: goreca-badges
```

Only runs on the default branch publish; pull requests and other branches
are graded, but never touch the badge. The branch is created on the first
run and always consists of a single commit. Input `reports` selects its
files (`<prefix>` is the repository name, see `file-prefix`; several modules
can share one branch with different prefixes):

* `shields`: `<prefix>-badge.json`, shields.io endpoint for the badge
* `svg`: `<prefix>.svg`, a ready-made SVG badge
* `markdown`: `<prefix>.md`, the Markdown report
* `json`: `<prefix>.json`, the full JSON report

By default, GitHub gets only `shields`: the full report is in the job
summary of each run. Forgejo has no job summary and gets `svg` and
`markdown`, see [Forgejo and Gitea](#forgejo-and-gitea). To choose yourself,
pass a list (inputs are strings, so a JSON array needs quotes):

```yaml
        with:
          badge-branch: goreca-badges
          reports: shields, markdown   # or '["shields", "markdown"]', or one per line
```

Nothing is published if the grading itself fails, and the threshold is only
enforced after publishing, so the badge also shows a bad grade.

> [!WARNING]
> Trigger the workflow with `pull_request`, never with `pull_request_target`.
> goreca analyzes the checked-out code with the Go toolchain and golangci-lint;
> with `pull_request_target` that would be the code of a foreign pull request,
> running with a token that may write to your repository. With
> `pull_request`, GitHub gives pull requests from forks a read-only token.

### 3. Replace the badge in your README

Replace the old Go Report Card badge

```markdown
[![Go Report Card](https://goreportcard.com/badge/github.com/<owner>/<repo>)](https://goreportcard.com/report/github.com/<owner>/<repo>)
```

with the new one, linking to the runs of the workflow (`goreca.yml` from
step 1), whose job summary shows the full report (the action prints the badge URL as output
`badge-url`):

```markdown
[![Go Report](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/<owner>/<repo>/goreca-badges/<repo>-badge.json)](https://github.com/<owner>/<repo>/actions/workflows/goreca.yml)
```

For a private repository, shields.io can not read the badge file; pass
`reports: svg` and use the SVG with a relative path instead:
`[![Go Report](../goreca-badges/<repo>.svg)](https://github.com/<owner>/<repo>/actions/workflows/goreca.yml)`.

### Forgejo and Gitea

The same action works in Forgejo Actions. Reference it with its full URL:

```yaml
      - uses: https://github.com/AlphaOne1/goreca@v0.1.0
        with:
          badge-branch: goreca-badges
```

The platform is detected automatically (input `forge`), so links point to
Forgejo's URLs. As Forgejo has no job summary, the action publishes the SVG
badge and the Markdown report by default (`reports: svg, markdown`); the
badge links to the report. The files are served from
`https://<host>/<owner>/<repo>/raw/branch/goreca-badges/`:

```markdown
[![Go Report](https://<host>/<owner>/<repo>/raw/branch/goreca-badges/<repo>.svg)](https://<host>/<owner>/<repo>/src/branch/goreca-badges/<repo>.md)
```

For instances reachable from the internet, the shields.io endpoint works as
well: pass `reports: shields, markdown` and use the badge URL of output
`badge-url`.

The action sets up Go with `actions/setup-go`, which Forgejo resolves via
the default actions URL of the instance. If that is not available, set up Go
yourself and pass `setup-go: false`. golangci-lint is downloaded from its
GitHub releases; on runners without access to GitHub, install it yourself and
pass `golangci-lint-version: ''`. Forgejo has no job summary, the report
is in the log and in the badge branch. If the automatic token of your
instance may not push, pass a token with write access as `badge-token`.

### Alternative: GitHub gist

Instead of (or in addition to) the branch, the action can update a gist.
This needs a personal token, but keeps the repository free of the extra
branch:

1. Create a gist at <https://gist.github.com/> (any file, e.g. `goreca.md`;
   secret gists work, too). The gist ID is the last part of its URL.
2. Create a token that may write gists: a fine-grained personal access token
   with only the account permission *Gists: write*, or a classic token with
   the `gist` scope. The workflow's `GITHUB_TOKEN` can not write gists.
3. Store the token as repository secret `GIST_TOKEN` and pass both:

   ```yaml
         - uses: AlphaOne1/goreca@v0.1.0
           with:
             gist-id: 0123456789abcdef0123456789abcdef
             gist-token: ${{ secrets.GIST_TOKEN }}
   ```

Without the secret (pull requests from forks, Dependabot) the upload is
skipped with a warning. Gists always belong to a user; for organization
repositories set `gist-owner` to that user's name. The badge:

```markdown
[![Go Report](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/<user>/<gist-id>/raw/<repo>-badge.json)](https://github.com/<owner>/<repo>/actions/workflows/goreca.yml)
```

One gist can serve several projects: give each its own `file-prefix`, e.g.
`goreca-${{ github.repository_id }}`, which stays the same when the
repository is renamed. Files of other prefixes are never touched, and files
of the own prefix that `reports` no longer selects are removed.

## GitHub Action

The action sets up Go and golangci-lint, builds goreca, grades the project,
adds the Markdown report to the job summary and publishes badge and reports
to the badge branch and/or the gist.

### Inputs

| Input | Default | Description |
|---|---|---|
| `working-directory` | `.` | directory of the Go module |
| `level` | `classic` | grading level |
| `threshold` | `0` | fail below this score (percent) |
| `setup-go` | `true` | install Go with actions/setup-go |
| `go-version` | `stable` | Go version to set up |
| `go-version-file` | | file with the Go version (e.g. `go.mod`), overrides `go-version` |
| `golangci-lint-version` | `v2.16.0` | golangci-lint to install as checksum-verified release binary (`latest` possible, empty: use the one on the `PATH`) |
| `badge-branch` | | branch to publish badge and reports to, empty disables it |
| `badge-token` | automatic token | token to push to `badge-branch` |
| `gist-id` | | gist to update, empty disables the upload |
| `gist-token` | | token allowed to write the gist |
| `gist-owner` | repository owner | gist owner for the badge URL |
| `file-prefix` | repository name | prefix of the published files |
| `reports` | GitHub: `shields`, Forgejo: `svg, markdown` | files to publish: `shields`, `svg`, `markdown`, `json` (JSON array or list) |
| `badge-label` | `go report` (+ level) | badge label |
| `forge` | `auto` | `github` or `forgejo` (also Gitea), for the links |
| `step-summary` | `true` | add the report to the job summary |

### Outputs

| Output | Description |
|---|---|
| `grade` | the grade (`A+` … `F`) |
| `score` | the score in percent |
| `report-dir` | directory with the report files selected by `reports` |
| `badge-url` | URL of the published badge: shields.io with `shields`, else the SVG with `svg` (empty if no badge is published) |
| `report-url` | URL of the published Markdown report (empty without `markdown` or if nothing is published) |

```yaml
      - uses: AlphaOne1/goreca@v0.1.0
        id: goreca
        with:
          level: high

      - run: echo "Grade ${{ steps.goreca.outputs.grade }} (${{ steps.goreca.outputs.score }} %)"
```

Until version 1.0, reference a release exactly (`@v0.1.0`), as minor
releases may still change inputs or scoring. From 1.0 on, a major version
tag (`@v1`) will follow the latest release of that major version.

All inputs and outputs are described in [action.yml](action.yml); editors
with GitHub Actions support (e.g. the GitHub Actions extension of VS Code)
read it and offer completion and validation for `with:`.

### Go version

The action sets up the latest stable Go release, independent of the Go
version of the graded project. Go is backwards compatible: the language
version of the project is still taken from its `go.mod`, and golangci-lint
built with the latest Go can analyze projects of any older version (it
refuses projects newer than its own Go). goreca itself always requires the
latest Go release. If an older Go is set up (inputs `go-version`,
`go-version-file`, or `setup-go: false`), the action lets the go command
download the required toolchain (`GOTOOLCHAIN=auto`).

As a consequence, a new Go release may bring new `go vet` checks, so an
unchanged project can get new findings. goreportcard behaved the same, it
graded with its own Go version as well.

The `high` level enables linters by name; it was tested with golangci-lint
v2.16.0. Older versions may not know all linters named in its configuration.

## Levels

| Level | Linters | Scoring |
|---|---|---|
| `classic` (default) | goreportcard's checks: gofmt -s, go vet, gocyclo (> 15), ineffassign, misspell, license | goreportcard weights (see below) |
| `normal` | golangci-lint with its built-in defaults (`--no-config`) | gofmt 30 %, golangci-lint 65 %, license 5 % |
| `high` | golangci-lint with all linters except a few, strict settings; import allow/block lists (depguard, gomodguard) are disabled, as they are project specific | as `normal` |
| `extreme` | golangci-lint with **all** linters, default settings; only deprecated linters superseded by a successor (exhaustruct, gomodguard, wsl) are left out | as `normal` |

A configuration file in the graded project (`.golangci.yml` etc.) is always
ignored, so the grade only depends on the level.

### Scoring

The scoring follows goreportcard:

* The percentage of a check is the share of graded files without findings
  (for a project consisting of a single file: the share of lines without
  findings).
* The score is the weighted average of all checks.
* Grades: A+ > 90 %, A > 80 %, B > 70 %, C > 60 %, D > 50 %, E > 40 %, F otherwise.

`classic` weights: gofmt 30 %, go vet 30 %, gocyclo 10 %, ineffassign 10 %,
license 5 %, misspell 0 % (informational). golint, staticcheck and errcheck
are disabled in goreportcard as well. Type check errors count as go vet
findings.

In the golangci-lint based levels, a file counts as failed for the
`golangci-lint` check if *any* linter reports a finding in it. The individual
linters are listed as informational entries (weight 0). This makes `high`
and `extreme` really demanding.

Graded are all `.go` files, except those in `vendor`, `testdata`,
`third_party`, `Godeps` and in directories starting with `.` or `_`, and
except generated files (`*.pb.go`, `*_string.go`, …, files with a
"generated" marker in their first line or the standard
`// Code generated … DO NOT EDIT.` comment).

### Format check

golangci-lint reports formatting only through its separate `fmt` command,
so goreca checks formatting itself: every file is parsed, imports are
sorted, the `gofmt -s` simplifications are applied and the result is printed
with gofmt's printer settings. A file that changes is not formatted. This
works without a `gofmt` binary; CRLF line endings are ignored.

## Command line

### Installation

Install the latest release with the Go toolchain:

```sh
go install github.com/AlphaOne1/goreca@latest
```

or clone the repository and run `go build`. goreca follows the latest Go
release; with an older Go, the go command downloads the required toolchain
automatically (unless `GOTOOLCHAIN=local` is set).

Every [release](https://github.com/AlphaOne1/goreca/releases) provides:

* deb and rpm packages for Linux (386, amd64, arm64), which install goreca
  with its manual pages (`man goreca`, in English, German and Spanish):

  ```sh
  sudo apt install ./goreca_v<VERSION>_linux_amd64.deb   # Debian, Ubuntu
  sudo dnf install ./goreca_v<VERSION>_linux_amd64.rpm   # Fedora, RHEL
  ```

* binary archives for Linux, macOS and Windows (the Linux and macOS ones
  contain the manual pages, too),
* the source archive, an SPDX SBOM per artifact and an OpenVEX document of
  the known vulnerabilities (generated by govulncheck).

The packages and manual pages are built with the [Makefile](Makefile)
(`make package`, `make man`; requires `envsubst` from GNU gettext). It is
only release tooling: building goreca itself needs nothing but the Go
toolchain.

goreca needs golangci-lint v2 on the `PATH` (or pass its location with
`-golangci-lint`).

#### Verifying a release

Releases are secured with SLSA Level 3 provenance via
[slsa-framework/slsa-github-generator](https://github.com/slsa-framework/slsa-github-generator).
The provenance file `multiple.intoto.jsonl` of a release covers all its
assets: the binary archives, the deb and rpm packages, the source archive,
the SBOMs and the VEX document. A downloaded file can be verified using the
[slsa-verifier](https://github.com/slsa-framework/slsa-verifier/) (replace
`<VERSION>` with the one you actually downloaded), e.g. the source archive:

```bash
$ slsa-verifier verify-artifact goreca-src-v<VERSION>.tar.gz \
    --provenance-path multiple.intoto.jsonl                  \
    --source-uri github.com/AlphaOne1/goreca                 \
    --source-tag v<VERSION>
```

or a binary archive (`goreca-<os>-<arch>.tar.xz`, `.zip` for Windows):

```bash
$ slsa-verifier verify-artifact goreca-linux-amd64.tar.xz \
    --provenance-path multiple.intoto.jsonl               \
    --source-uri github.com/AlphaOne1/goreca              \
    --source-tag v<VERSION>
```

Several files can be passed at once. `goreca version` of a verified binary
prints the release tag.

### Usage

```text
$ goreca
Grade .................. A+ 100.0%
Level .................... classic
Files ......................... 17
Issues ......................... 0
go_vet ...................... 100%
gofmt ....................... 100%
gocyclo ..................... 100%
ineffassign ................. 100%
license ..................... 100%
misspell ............. 100% (info)
```

```text
goreca [run] [flags] [directory]
goreca version [-short]
goreca help
```

| Flag | Description |
|---|---|
| `-d dir` | project directory (default `.`, may also be given as argument) |
| `-level`, `-l` | `classic`, `normal`, `high` or `extreme` |
| `-t percent` | exit with code 1 if the score is below this threshold |
| `-v` | list all findings |
| `-j` | JSON report on stdout instead of the text report |
| `-o file` | write the JSON report to a file |
| `-md file` | write a Markdown report |
| `-svg file` | write an SVG badge |
| `-shields file` | write a [shields.io endpoint](https://shields.io/badges/endpoint-badge) JSON |
| `-label text` | badge label |
| `-badge-url url` | badge image to embed in the Markdown report |
| `-url-base url` | prefix for links to files, e.g. `https://github.com/o/r/blob/<sha>/` |
| `-outputs file` | append `grade=…`, `score=…`, … lines (e.g. `$GITHUB_OUTPUT`) |
| `-golangci-lint path` | golangci-lint executable (env `GORECA_GOLANGCI_LINT`) |
| `-timeout d` | timeout for golangci-lint (default 30m) |

Exit codes: `0` success, `1` score below threshold, `2` error (including a
check that failed to run).

The JSON report is compatible with goreportcard-cli's (`checks`, `average`,
`GradeFromPercentage`, `files`, `issues`, `did_error`) and adds `level`,
versions and the enabled linters.

#### Version

`goreca version` prints the version derived from the git tag. A plain
`go build` in a git checkout is sufficient (Go stamps the module
version from the tag; untagged or modified builds get a pseudo version or a
`+dirty` suffix). Override it with
`-ldflags "-X github.com/AlphaOne1/goreca/internal/version.Override=v1.2.3"`.

## Library

The grading is available as a Go package, without any output of its own:

```go
import "github.com/AlphaOne1/goreca/grade"

res, err := grade.Run(ctx, grade.Options{Dir: ".", Level: grade.LevelHigh})
if err != nil {
	return err
}

fmt.Printf("%s (%.1f%%)\n", res.Grade, res.Percent()) // e.g. "A+ (97.9%)"
```

The result contains the grade (`grade.MarkAPlus` … `grade.MarkF`), the
score, the number of graded files and of files with findings, and per check
its percentage, weight and findings (file, line, linter, message). Reports
and badges are left to the caller; the goreca command is built this way. Like
the command, the library needs golangci-lint v2 (`Options.GolangciLint`
names the executable). `grade.Run` checks options and prerequisites first
and returns errors such as `grade.ErrGolangciLintMissing` or
`grade.ErrUnknownLevel` before any work is done. See the
[package documentation](https://pkg.go.dev/github.com/AlphaOne1/goreca/grade).
The library depends on nothing but the Go standard library: goreca's
`go.mod` requires no module at all.

goreca follows [Semantic Versioning](https://semver.org/). Until version 1.0,
a minor release (0.x.0) may change the API of `grade` incompatibly; such
changes are listed in the [CHANGELOG](CHANGELOG.md). From 1.0 on, the API
only changes compatibly within a major version.

## Differences to goreportcard

* No web service, no database, no repository download: goreca grades the
  checkout it runs in.
* One golangci-lint run per Go module instead of one gometalinter run per
  check. Repositories with several modules are graded completely, each
  module is analyzed in its own run.
* Current versions of Go and the linters: they may report findings the old
  service did not, so a grade can be slightly lower than the last one shown
  by goreportcard.
* goreportcard skipped misspell and ineffassign on large repositories to
  protect its servers; goreca always runs them.
* goreportcard renamed generated files in the checkout; goreca leaves the
  files untouched.

A few details of goreportcard distorted the grade; goreca corrects them:

* Directories starting with `.` or `_` are not graded. goreportcard counted
  their files, but the Go tools do not analyze such directories, so these
  files always passed and improved the grade.
* Generated files are also recognized by the Go convention
  `// Code generated … DO NOT EDIT.` before the `package` clause, not only by
  a marker in the first line. Generated files starting with a license header
  are no longer graded.
* The number of files with issues only counts real files. goreportcard
  counted a missing license as an additional file; the grade itself is not
  affected.

## Contributing

Contributions are welcome, see [CONTRIBUTING.md](CONTRIBUTING.md); all
commits need a [DCO](DCO.txt) sign-off. Please follow the
[Code of Conduct](CODE_OF_CONDUCT.md). Vulnerabilities are reported
privately as described in [SECURITY.md](SECURITY.md).

Further documents: [ARCHITECTURE.md](ARCHITECTURE.md),
[GOVERNANCE.md](GOVERNANCE.md), [ROADMAP.md](ROADMAP.md),
[SECURITY_ASSURANCE.md](SECURITY_ASSURANCE.md) and the
[CHANGELOG](CHANGELOG.md).

## License

goreca is licensed under the [Mozilla Public License 2.0](LICENSE). It
reproduces the grading of Go Report Card; the descriptions of the classic
checks are taken from Go Report Card and remain under the Apache License 2.0.
The `gofmt -s` simplification code is ported from the Go distribution and
licensed under the BSD-3-Clause license of the Go Authors. The project
follows the [REUSE specification](https://reuse.software/): every file states its
license, the license texts are in [LICENSES](LICENSES).
