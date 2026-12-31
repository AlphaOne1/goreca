<!-- SPDX-FileCopyrightText: 2027 The goreca contributors.
     SPDX-License-Identifier: MPL-2.0
-->

Security Assurance Case
=======================

Threat Model & Trust Boundaries
-------------------------------

*goreca* grades the Go project it is pointed at. It reads the project's files,
runs golangci-lint on them and writes reports. It is used locally and, via its
GitHub Action, in CI workflows.

* __Trust Boundaries__:

  * The project to grade (source files, directory structure) enters *goreca*
    as data.
  * golangci-lint is an external program; its JSON output enters *goreca* as
    data.
  * Command line arguments and Action inputs are given by the person running
    *goreca* or by the workflow author.
  * The tokens of the Action (automatic token for the badge branch, gist
    token) are secrets of the workflow owner.

* __Threats__:

  * Malicious file contents or names in the graded project, e.g. in a pull
    request of a fork.
  * Tampered downloads of the tools the Action installs (golangci-lint, Go
    toolchains).
  * Malformed or unexpected golangci-lint output.
  * Leakage of a token.
  * Pull requests overwriting the published badge.
  * Reports injecting markup into web pages (job summaries, gists, badges).

* __Mitigation__:

  The project's files are only parsed, never executed by *goreca*;
  golangci-lint analyzes them without executing them either. The Action is
  meant to be triggered by `pull_request`, which gives pull requests of forks
  a read-only token, never by `pull_request_target` (see the README). It
  verifies the golangci-lint release binary against the published checksums;
  Go toolchains requested by a project are downloaded by the go command,
  which verifies them via the Go checksum database. Tool output is parsed as
  JSON into fixed structures. Reports escape all texts originating
  from the project. Tokens are only passed via environment variables: the
  gist token to the GitHub CLI, the badge token to git as an HTTP header
  (masked in the log, never written to a file). Only runs on the default
  branch publish, pull requests can not change the badge.

Secure Design Principles (Saltzer & Schroeder)
----------------------------------------------

We applied the following principles:

* __Economy of Mechanism__:

  *goreca* uses only the Go standard library; its module requires no other
  module. The development tools are pinned in a separate module, so neither
  the command nor users of the library inherit their dependencies. The
  analysis itself is delegated to golangci-lint, the de-facto
  standard for Go linting, instead of re-implementing linters.

* __Least Privilege__:

  *goreca* requires no root privileges and no network access of its own. It
  writes only to the report files explicitly requested and to a temporary
  directory, which is removed afterwards. The GitHub Action needs no
  permissions beyond reading the repository, unless it publishes: the badge
  branch needs write access to the repository (granted to the job only), the
  gist a separate token restricted to gists. Publishing never touches other
  branches than the configured badge branch.

* __Fail-safe Defaults__:

  If a check cannot be run, the result is marked as erroneous and *goreca* exits
  with code 2, the GitHub Action then leaves the published badge untouched. A
  configuration file in the graded project is ignored, so the grade can not be
  influenced by the project itself.

Countering Common Weaknesses (CWE / OWASP)
------------------------------------------

*goreca* is designed to mitigate common implementation weaknesses:

* __OS Command Injection (CWE-78)__:

  golangci-lint is started directly, without a shell, with a fixed argument
  list. Values from the graded project never become arguments. The GitHub
  Action passes all inputs via environment variables instead of expanding them
  inside scripts.

* __Path Traversal (CWE-22)__:

  Findings are only accepted for files inside the graded directory; paths
  reported by golangci-lint that lie outside of it are dropped. Symbolic links
  are not followed when walking the project.

* __Improper Neutralization of Output (CWE-79, CWE-116)__:

  The SVG badge escapes its texts as XML, the Markdown report escapes
  characters with special meaning in Markdown and HTML.

* __Uncontrolled Resource Consumption (CWE-400)__:

  The golangci-lint run is limited by a timeout (default 30 minutes). The
  Markdown report lists at most 200 findings per check, the JSON report
  contains them all.

* __Insertion of Sensitive Information into Log File (CWE-532)__:

  The tokens are never printed; the derived HTTP header is masked explicitly.
  The platforms additionally mask secrets in logs.

Evidence of Assurance
---------------------

* __Static Analysis__:

  Continuous scanning via [golangci-lint](https://golangci-lint.run)
  (including gosec), staticcheck, CodeQL and govulncheck. *goreca* grades
  itself at its strictest practical level `high`.

* __Dynamic Analysis__:

  The tests run with the race detector; the format check and the report
  parser are fuzz tested.

* __Test Coverage__:

  High statement coverage is tracked in CI to increase confidence that
  error-handling paths (fail-safes) are exercised.

* __Build Integrity__:

  SLSA Level 3 provenance provides build traceability and stronger assurance
  that distributed artifacts were produced by the documented build process from
  the declared source and inputs.
