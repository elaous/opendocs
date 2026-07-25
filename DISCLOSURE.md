# Network & Data Disclosure Addendum

This addendum is a binding condition of every license granted under
[LICENSE](LICENSE) (the PolyForm Noncommercial License 1.0.0) and
every [commercial license](COMMERCIAL-LICENSE.md) issued for this
software -- in addition to those terms, not a replacement for either.
Where this addendum and either license conflict on the underlying
copyright/patent grant, the license itself still governs that grant;
this addendum adds an obligation on top of it, the same way
[LICENSE](LICENSE)'s own "Notices" section adds an obligation (passing
along a copy of the terms) on top of the Distribution License.

## The obligation

Anyone who uses, modifies, distributes, or deploys this software (or
a modified or hosted version of it) under either license must
disclose, to the best of their ability to determine it:

- **Every network destination** the software, as they've built,
  configured, or deployed it, makes requests to -- HTTP(S), WebSocket,
  database connections, CDN requests, or any other outbound
  connection -- and **the purpose** of each one.
- **The same, for any third-party software, library, or dependency**
  bundled with, embedded in, or invoked by the software. If a
  dependency makes its own network calls -- a telemetry or analytics
  SDK is the obvious case, but this isn't limited to telemetry -- its
  endpoints and purpose must be disclosed too, not just the calls the
  disclosing party wrote themselves.
- **The same, for Web Workers, Service Workers, cookies, and any
  other local storage or background-execution mechanism** used to
  read, retain, or transmit data, and for **any access to a user's
  own hardware** -- camera, microphone, geolocation, filesystem,
  clipboard, or anything else a browser or OS gates behind a
  permission. What it's for, disclosed before or at first use, not
  buried in fine print or omitted.

"To the best of their ability to determine it" is a real standard,
not an escape hatch: it means actually looking -- reading a
dependency's own source, documentation, or observed network traffic
where source isn't available -- not asserting ignorance about
something a reasonable review would have found. It does not require
omniscience about a closed-source third-party binary's undocumented
behavior that no reasonable review could surface, but it does require
that the reasonable review actually happen, and its results disclosed
honestly, including "we don't know, and here's what we tried to find
out."

## What this rules out

No undisclosed collection, transmission, or third-party sharing of
user data or hardware access -- from this software itself, or from
anything bundled with it. If a build, fork, or deployment of this
software talks to a destination its own users haven't been told
about, or reads from a camera, microphone, location, or filesystem
without saying so first, that's a violation of this addendum
regardless of whether the underlying code otherwise complies with
[LICENSE](LICENSE)'s other terms.

## This project's own compliance

[docs/PRIVACY.md](docs/PRIVACY.md) is this project's own disclosure
under this addendum -- kept current as an ordinary part of
development, not written once and left to go stale. Anyone
distributing a modified or hosted version of this software is
expected to maintain their own equivalent disclosure for what they've
actually built, since PRIVACY.md's own claims stop being accurate the
moment someone else's fork adds an undisclosed endpoint.

## Enforcement

A violation of this addendum is treated the same way
[LICENSE](LICENSE)'s own "Violations" section treats a violation of
any other term: the first time you're notified in writing, your
licenses continue if you come into full compliance and correct past
violations within 32 days; otherwise they end. The same principle
applies under a commercial license unless its own written terms say
otherwise.

## Not legal advice

Like [COMMERCIAL-LICENSE.md](COMMERCIAL-LICENSE.md), this document
isn't legal advice, and nothing here modifies the copyright/patent
grant in [LICENSE](LICENSE) itself -- it adds a disclosure obligation
on top of it. If you're unsure whether something you're building on
this software needs to be disclosed under this addendum, the
conservative answer is to disclose it.
