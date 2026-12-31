<!-- SPDX-FileCopyrightText: 2027 The goreca contributors.
     SPDX-License-Identifier: MPL-2.0
-->

Security Policy
===============

Supported Versions
------------------

| Version        | Supported          |
|----------------|--------------------|
| master         | :white_check_mark: |
| releases 0.x   | :white_check_mark: |
| other branches | :x:                |

As this project uses semantic versioning, it is safe to upgrade to a later minor version,
i.e. an upgrade from v0.3.0 to v0.7.0 is without worries.

### Scope and Duration of Support

Only the latest release receives bug fixes and security fixes. A release is
supported until a newer minor (or patch) release is published; from then on it
no longer receives any fixes, including security fixes. Fixes are not backported
to older releases, users are expected to upgrade to the latest release, which
is possible without effort according to semantic versioning. This applies to
the command line program and the GitHub Action alike.

The support of earlier major versions will be defined, once a new major version
is released.


Handling of Secrets
-------------------

Secrets and credentials used by the CI/CD pipelines are stored exclusively as
encrypted GitHub Actions secrets. They are never committed to the repository,
printed in logs or passed to untrusted code, e.g. workflows triggered from
forks.

* Access to the secrets is restricted to the persons listed in
  [GOVERNANCE.md](GOVERNANCE.md#access-to-sensitive-resources).
* No workflow is triggered by `pull_request_target` or otherwise runs code of
  a pull request with access to secrets or a writable token. The same applies
  to users of the goreca action, see the warning in the
  [README](README.md#2-publish-the-badge).
* Workflows use the automatically provided, short-lived `GITHUB_TOKEN` wherever
  possible. Its permissions are set to read-only by default and only extended
  per job as far as required.
* Additional tokens are granted the minimal permissions offered by the issuing
  service, e.g. the token for the gist holding the badge is restricted to gists.
* Long-lived tokens do not expire on a schedule. They are revoked and rotated
  immediately if a compromise is suspected or a person with access to them
  leaves the project.

The GitHub Action of *goreca* receives the tokens of its users as inputs: the
token for the badge branch (by default the automatic token of the workflow
run) and the gist token. It passes them only via environment variables, the
gist token to the GitHub CLI, the badge token to git as HTTP header (masked
in the log), never on a command line or into a script, and does not print
them.


Reporting a Vulnerability
-------------------------

In case of a vulnerability contact the maintainer of the project.

Vulnerabilities should be treated confidential during a period of at most 90 days.
This finishes earlier, if there is a fix made available.

This project has private reporting enabled, follow the instructions
[here](https://docs.github.com/en/code-security/security-advisories/guidance-on-reporting-and-writing/privately-reporting-a-security-vulnerability).

Fixed vulnerabilities are to be included in the CHANGELOG and contain
also (if not otherwise requested) the name of the reporter of said vulnerability.
