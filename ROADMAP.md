<!-- SPDX-FileCopyrightText: 2027 The goreca contributors.
     SPDX-License-Identifier: MPL-2.0
-->

Roadmap
=======

*goreca* covers the use case of Go Report Card without a central service.
There are some points that could be improved upon:

Upcoming
--------

* __Stable Release 1.0__

  The 0.x releases are used in practice first. Once inputs, outputs and
  scoring have proven themselves, version 1.0 fixes them, and the GitHub
  Action gets a major version tag (`@v1`) following the latest release.

* __Prebuilt Binaries for the GitHub Action__

  The GitHub Action already installs golangci-lint as release binary, but
  still builds *goreca* from source. Using the goreca release binaries,
  verified via their SLSA provenance, would speed up the Action further.

* __In Design: Scoring of the Strict Levels__

  In the levels `high` and `extreme`, a file fails as soon as any linter
  reports a finding. This mirrors Go Report Card, but makes good grades very
  hard to reach. A scoring that takes the number of findings per line of code
  into account is under consideration.

* __Machine Readable Findings__

  An output in SARIF format would allow uploading the findings to the GitHub
  code scanning dashboard.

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
