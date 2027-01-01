<!-- SPDX-FileCopyrightText: 2027 The goreca contributors.
     SPDX-License-Identifier: MPL-2.0
-->

Release 0.1.4
=============

- level `high`: varnamelen accepts the idiomatic short names `db *sql.DB` and
  `tx *sql.Tx`, like `w http.ResponseWriter` and `r *http.Request` before.

Release 0.1.3
=============

- level `high`: nolintlint allows unused `//nolint` directives. The
  configuration of the graded project is ignored, so directives needed for its
  own, stricter settings no longer lower the grade.
- level `high`: paralleltest reports test functions and subtests missing
  `t.Parallel()`; tests that must not run in parallel need a
  `//nolint:paralleltest // reason` directive. This may lower the grade at
  level `high`.

Release 0.1.2
=============

- level `high`: removed exclusions that were specific to single files (gosec in
  `main_test.go`, gochecknoglobals in `main.go`/`server.go`, funlen in
  `main.go`); they exempted any graded project with files of these names.
  Projects relying on them may get a lower grade at level `high`.

Release 0.1.1
=============

- fix release workflow

Release 0.1.0
=============

First release of *goreca*, grading Go projects like Go Report Card without a
central service.

- grading levels `classic` (linters and weights of Go Report Card), `normal`
  (golangci-lint defaults), `high` (strict configuration)
  and `extreme` (all linters, superseded ones excluded)
- built-in `gofmt -s` check, no gofmt binary required
- details of goreportcard that distorted the grade are corrected: files in
  directories starting with `.` or `_` are not graded, generated files are
  also recognized by the `Code generated … DO NOT EDIT.` convention, a missing
  license no longer counts as a file with issues
- reports as text, JSON (compatible with goreportcard-cli), Markdown, SVG badge
  and shields.io endpoint; results for `$GITHUB_OUTPUT`
- threshold with dedicated exit codes
- fail fast: inputs and prerequisites (e.g. golangci-lint v2) are checked
  before the grading starts, the action checks its inputs before setting
  up Go
- `goreca version` derived from the git tag
- the grading is usable as library, package `grade`, without any module
  dependency; the command renders its result
- repositories with several Go modules are graded completely; modules
  without Go files of their own (e.g. pinning tools) are skipped
- action for GitHub and Forgejo, showing the full report in the job summary
  and publishing badge and reports to a branch of the repository (no extra
  token needed) or a GitHub gist, from the default branch only; it grades
  with the latest stable Go, independent of the Go version of the project;
  golangci-lint is installed as checksum-verified release binary
- the action publishes the files selected by input `reports` (shields.io
  endpoint, SVG badge, Markdown and JSON report); by default only the
  shields.io endpoint on GitHub, SVG badge and Markdown report on Forgejo
- goreca follows the latest Go release (currently Go 1.27)
- manual pages (English, German, Spanish) and deb/rpm packages for Linux, built
  with the Makefile (release tooling only, `go install` needs nothing else)
- releases contain binaries for Linux, macOS and Windows, a source archive,
  SBOMs, an OpenVEX document and SLSA Level 3 provenance
