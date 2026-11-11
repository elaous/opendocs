# Security policy

## Supported versions

OpenDocs has no tagged releases yet. Security fixes MUST target the `main` branch only.

## Reporting a vulnerability

Reporters MUST NOT open a public issue or pull request for a vulnerability.

Use GitHub private vulnerability reporting: open the repository's **Security** tab, choose
**Report a vulnerability**, and describe the problem. This creates a private security advisory visible only to
the maintainers and you.

A report SHOULD include:

- the affected version or commit;
- steps to reproduce, or a proof of concept;
- the impact you expect (for example: reading a document the person did not share, bypassing the encrypted store,
  or leaking a key).

The maintainers will try to acknowledge a report within 7 days and to agree on a fix and disclosure date with you.
Reporters SHOULD allow time for a fix before disclosing publicly.

## Scope

In scope: the code in this repository (the editor page, its file worker, the encrypted store in `encstore` and the
directory client in `dirclient`) and its container image.

Out of scope: vulnerabilities in the [gojiberry](https://github.com/elaous/gojiberry) module, which SHOULD be
reported in that repository, and vulnerabilities in third-party servers the page can be pointed at.
