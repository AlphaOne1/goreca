<!-- SPDX-FileCopyrightText: 2027 The goreca contributors.
     SPDX-License-Identifier: MPL-2.0
-->

Roadmap
=======

*goreca* covers the use case of Go Report Card without a central service.
This roadmap describes what is planned for the next year (2027) and what is
deliberately not planned. There are some points that could be improved upon:

Short Term
----------

* __Further Levels__

  Additional levels between the existing ones, e.g. between `normal` and
  `high`, so that projects can raise their standard step by step and show
  each step with a badge.

* __Prebuilt Binaries for the GitHub Action__

  The GitHub Action already installs golangci-lint as release binary, but
  still builds *goreca* from source. Using the goreca release binaries,
  verified via their SLSA provenance, would speed up the Action further.

* __Machine Readable Findings__

  An output in SARIF format would allow uploading the findings to the GitHub
  code scanning dashboard.

Long Term
---------

* __Stable Release 1.0__

  The 0.x releases are used in practice first. Once inputs, outputs and
  scoring have proven themselves, version 1.0 fixes them, and the GitHub
  Action gets a major version tag (`@v1`) following the latest release.

* __In Design: Scoring of the Strict Levels__

  In the levels `high` and `extreme`, a file fails as soon as any linter
  reports a finding. This mirrors Go Report Card, but makes good grades very
  hard to reach. A scoring that takes the number of findings per line of code
  into account is under consideration.

* __In Design: Configurable Scoring in Points__

  Instead of the fixed scale from F to A+, each linter could be assigned a
  number of points, and the result would be shown as the sum reached, e.g.
  `go report: 180 points`. This needs a point system that is fixed once, so
  that results stay comparable between projects and versions.

Not Planned
-----------

* __No Central Service__

  *goreca* runs in the workflows of its users or locally. It will not host
  reports or badges, nor collect any data of the graded projects.

* __No Own Linters__

  Apart from the format check, all checks are delegated to golangci-lint;
  new checks are added there, not in *goreca*.

* __No Changes to the Level `classic`__

  The level `classic` keeps the checks, weights and thresholds of Go Report
  Card, apart from the documented corrections. New scoring ideas go into the
  other levels.

Community & Documentation
-------------------------

* __Improved Documentation__

  The documentation of *goreca* is surely not perfect. If you are a new user
  and find a question not properly answered, feel free to ask, or even better,
  send improvements.

* __Further CI Systems__

  *goreca* itself runs anywhere, but only an action for GitHub and Forgejo
  (also Gitea) is provided. Examples for other CI systems, e.g. GitLab CI, are
  welcome.
