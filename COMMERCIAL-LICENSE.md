# Commercial Licensing

[LICENSE](LICENSE) (the PolyForm Noncommercial License 1.0.0) covers
noncommercial use of this software: personal projects, research,
education, and use by charitable/public-interest organizations, all
free of charge, source available. It does not cover commercial use --
running this software (or a modified/hosted version of it) as part of
a business, a paid product, or any other for-profit activity.

A separate commercial license is available for that. It grants the
same rights the noncommercial license does (use, modify, distribute
changes and new works), without the noncommercial-purpose
restriction.

A commercial license carries the same [DISCLOSURE.md](DISCLOSURE.md)
addendum the noncommercial license does -- network endpoints (and
their purpose), including ones reached by bundled third-party
software, plus Web Workers/Service Workers/cookies/hardware access,
must be disclosed regardless of which license you're operating under.

## How it's priced

Two shapes, not mutually exclusive -- which one (or mix) fits depends
on how you're using the software:

- **A flat license fee** (per organization, per seat, or per
  deployment, however best fits the actual usage shape) -- the
  simpler of the two to administer for both sides: no ongoing revenue
  reporting, no audit trail needed, a predictable cost up front. The
  default starting point for most commercial licensees.
- **A revenue share / royalty** (a percentage of the revenue a
  product built on or incorporating this software generates) -- makes
  more sense for a large-scale commercial deployment or a reseller
  where a flat fee would either badly under- or over-charge relative
  to the actual value extracted. The tradeoff, worth naming plainly:
  a royalty model only works with some form of self-reported revenue
  and audit rights, since this software deliberately has no
  phone-home telemetry to verify usage automatically (see
  [docs/PRIVACY.md](docs/PRIVACY.md)) -- the same "no tracking"
  posture that's part of the pitch also means enforcing a royalty
  requires trusting the licensee's own reporting, backed by an audit
  clause, rather than metering it directly. For that reason, a flat
  fee is the simpler default recommendation for most licensees, with
  a royalty structure offered specifically where both sides agree
  it's a better fit.

Neither of the above is a fixed price list -- terms are negotiated per
licensee, since "commercial use" covers everything from a single
internal deployment to a redistributed hosted product, and a one-size
number would misprice most of that range.

## Getting a commercial license

Open an issue on this repository's GitHub page describing your
intended use (what you're building, how the software would be
used/distributed, and roughly what scale), and terms can be worked out
from there.

## Not legal advice

This document describes how commercial licensing works for this
project; it isn't legal advice, and nothing here modifies
[LICENSE](LICENSE) itself. If you're unsure whether your intended use
needs a commercial license, ask before you build on that assumption --
[LICENSE](LICENSE)'s own "Noncommercial Purposes"/"Personal
Uses"/"Noncommercial Organizations" sections are the actual, binding
scope of what's free.
