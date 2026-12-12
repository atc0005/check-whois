<!-- omit in toc -->
# rdapbootstrap

Package rdapbootstrap provides a copy of the [RDAP Bootstrap DNS Service
Registry][rdap-bootstrap-dns-service-registry-json] file for Go applications
that wish to use a cached copy of the file easily kept up to date using tools
such as Dependabot.

<!-- omit in toc -->
## Table of Contents

- [Project home](#project-home)
- [Overview](#overview)
- [Recommendations](#recommendations)
- [Stability](#stability)
- [Use cases](#use-cases)
- [Contributions](#contributions)
- [License](#license)
- [References](#references)
  - [Upstream](#upstream)
  - [Related projects](#related-projects)

## Project home

See [our GitHub repo][repo-url] for the latest code.

## Overview

This project provides a copy of the `dns.json` [RDAP Bootstrap DNS Service
Registry][rdap-bootstrap-dns-service-registry-json] file to determine RDAP
query compatibility for specified domain TLDs. Please see the [Bootstrap
Service Registry for Domain Name Space][rdap-bootstrap-service-registry] page
for additional details about this file.

## Recommendations

For best results your project should keep its `go.mod` file (and any vendored
copy of this library) up to date using tools such as Dependabot.

## Stability

This package is in the (very) early stages of development. The current
audience for this package is the `atc0005/check-whois` project which is itself
going through a lot of changes. As a result, this package may go through
further disruptive changes to accommodate that project's needs.

It is recommended that you do not use branches directly and instead only use
release tags. Until this package's design stabilizes current branches may
provide mixed results.

> [!WARNING]
>
> There is a prototype version of the project named `rdapbootstrap-testing`.
> That prototype is intended for testing new ideas and fleshing out the
> initial design of the library while reducing any potential impact on early
> adopters. It is recommended that you do not use that version of the library,
> but use `github.com/atc0005/rdapbootstrap` instead.

## Use cases

Go applications can use this bundled service registry file as an alternative
to downloading and maintaining a local copy of the file on each invocation.
This can allow diagnostic or monitoring tools (which may run many times in
parallel) to reduce the cost and complexity of maintaining the state for such
a file.

## Contributions

This project has a very narrow focus. While PRs may be accepted to resolve
typos, logic errors and enhance documentation, behavioral changes and feature
additions will likely be rejected as out of scope. If there is any doubt,
please open a new discussion and ask for feedback.

## License

The license for this project can be found within the [LICENSE](LICENSE) file.
That license is included verbatim here:

```license
MIT License

Copyright 2026 Adam Chalkley

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

The bundled copies of the [RDAP Bootstrap DNS Service
Registry][rdap-bootstrap-dns-service-registry-json] file are believed to fall
under the [IANA Licensing Terms][iana-licensing-terms].

Snippet from those licensing terms:

> IANA and IETF intend that the Protocol Registries may be freely used by any
party for any purpose. Both IANA and IETF believe that the Protocol Registries
consist primarily of factual information that is unlikely to be protectable as
a matter of copyright law. However, for additional clarity, and to avoid any
potential confusion about applicable rights, both IANA and IETF desire to (a)
dedicate any applicable copyright rights that they may own in the Protocol
Registries to the public domain, and (b) license any copyright or related
rights for which they are a licensee (with a right to sublicense) to the
broadest extent that they are permitted to do so. Accordingly, both IANA and
IETF affirm that any applicable rights that they may have in the Protocol
Registries are subject to the Creative Commons CC0 1.0 dedication found at
<https://creativecommons.org/publicdomain/zero/1.0/legalcode>.

Attributions for code sourced from LLM consultations are included where
appropriate.

Please file a GitHub issue if I've missed anything. Thank you in advance.

## References

### Upstream

- <https://www.iana.org/assignments/rdap-dns>
  - <https://data.iana.org/rdap/dns.json>
- <https://deployment.rdap.org/>
- <https://about.rdap.org/#additional>

### Related projects

- <https://github.com/atc0005/check-whois>
- <https://github.com/atc0005/rdapbootstrap-testing>
  - a prototype version of this project that acts as a sandbox for new ideas

<!-- Footnotes here  -->

[repo-url]: <https://github.com/atc0005/rdapbootstrap>  "This project's GitHub repo"

[rdap-bootstrap-service-registry]: <https://www.iana.org/assignments/rdap-dns>  "RDAP Bootstrap Service Registry"

[rdap-bootstrap-dns-service-registry-json]: <https://data.iana.org/rdap/dns.json>  "RDAP Bootstrap DNS Service Registry JSON file"

[iana-licensing-terms]: <https://www.iana.org/help/licensing-terms> "IANA Licensing Terms"
