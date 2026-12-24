<!-- omit in toc -->
# domain-payload

Support for encoding and decoding domain metadata payloads associated with the
`check_whois` plugin from the `atc0005/check-whois` project.

[![Latest Release](https://img.shields.io/github/release/atc0005/domain-payload.svg?style=flat-square)](https://github.com/atc0005/domain-payload/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/atc0005/domain-payload.svg)](https://pkg.go.dev/github.com/atc0005/domain-payload)
[![go.mod Go version](https://img.shields.io/github/go-mod/go-version/atc0005/domain-payload)](https://github.com/atc0005/domain-payload)
[![Lint and Build](https://github.com/atc0005/domain-payload/actions/workflows/lint-and-build.yml/badge.svg)](https://github.com/atc0005/domain-payload/actions/workflows/lint-and-build.yml)
[![Project Analysis](https://github.com/atc0005/domain-payload/actions/workflows/project-analysis.yml/badge.svg)](https://github.com/atc0005/domain-payload/actions/workflows/project-analysis.yml)

<!-- omit in toc -->
## Table of contents

- [Overview](#overview)
- [Status](#status)
  - [Stability goals](#stability-goals)
  - [Format versions](#format-versions)
  - [Breaking changes](#breaking-changes)
  - [Forward Format Compatibility (FFC)](#forward-format-compatibility-ffc)
- [Contributions](#contributions)
- [Features](#features)
- [Additional notes](#additional-notes)
- [Changelog](#changelog)
- [Examples](#examples)
  - [Imports](#imports)
  - [Encoding a payload](#encoding-a-payload)
  - [Decoding a payload](#decoding-a-payload)
- [License](#license)
- [Used by](#used-by)
- [References](#references)

## Overview

This library provides support and functionality for encoding and decoding
domain metadata payloads in JSON format.

Using this library, the `check_whois` plugin (from the `atc0005/check-whois`
project) creates fixed format version payloads. Using a different library
(e.g., `atc0005/go-nagios`) those payloads are embedded in monitoring plugin
output where they can later be extracted, decoded and then unmarshaled back
into a specific format version of a native Go type provided by this project.

This library exists to allow client code (such as the `check_whois` plugin) to
easily generate domain metadata payloads and various other tools to unpack
them for analysis, reporting and actionable/automation purposes.

## Status

### Stability goals

While attempts are made to provide stability, this codebase is subject to
change without notice and may break client code that depends on it. You are
encouraged to [vendor](#references) this package if you find it useful until
such time that the API is considered stable. You are also encouraged to only
use tagged (non-alpha/beta) releases for the same reason.

### Format versions

> [!NOTE]
>
> The specific domain metadata payload format versions provided by this
project are *intended* to be supported indefinitely once the format is
declared stable.

Top-level library constants are provided which identity the oldest and newest
stable format versions along with separate constants which identify the oldest
and newest format versions regardless of stability expectations. See those
constants for more information.

### Breaking changes

> [!WARNING]
>
> `format0` is an unstable/development format version used for testing changes
> in behavior prior to *potentially* including them in a later stable format
> version. You are encouraged to use a stable format version (e.g., `1`)
> instead of using the unstable format version.

`format1` and other stable format versions are subject to small compatible
changes as needed to fix discovered issues and clarify behavior.

Breaking changes to `format1` and later stable versions are handled by
creating a new format version with those changes. This includes (but may not
be limited to):

- modifying existing fields
- adding new fields

This stance is taken to avoid affecting client code which may make assumptions
based on increasing the generated payload size.

### Forward Format Compatibility (FFC)

This library will attempt to automatically "upgrade" an older stable payload
format version to a later stable version when a given decoding destination is
for a newer format version than a given input payload.

Known conversion "upgrade" failure conditions:

- providing a decoding destination for a format version *older* than the given
  input payload
- providing a stable format version (format version `1` or greater) as
  decoding destination for an unstable input payload (format version `0`)
- providing an unstable format version (format version `0`) as decoding
  destination for a stable input payload (format version `1` or greater)

> [!NOTE]
>
> Forward format conversion from earlier stable payloads is a best-effort
> attempt; earlier stable payload formats may not provide all fields that
> later payload format versions do. Empty or placeholder values will be
> substituted as appropriate during conversion in those cases.
>
> Reporting/analysis tools that handle multiple payload versions should apply
> additional validation to ensure expected results.

In some cases two stable format versions may not be compatible and
substitutions are not available (e.g., a newer format version may drop a field
available in an earlier stable format version). This library will identify
incompatible conversion attempts and signal that situation to the caller by
returning an error.

> [!CAUTION]
>
> While best efforts are made to provide automatic conversion, sysadmins are
> encouraged to "lock" the payload format versions used in their environments
> for maximum compatibility. In the case of the `check_whois` plugin from the
> `atc0005/check-whois` project you can specify the desired payload via the
> `payload-format` flag. See the README for that project for additional
> details.

## Contributions

This library has a very narrow focus. While PRs may be accepted to resolve
typos, logic errors and enhance documentation, behavioral changes and feature
additions may be rejected as out of scope. Please [open a new
discussion](https://github.com/atc0005/domain-payload/discussions/new/choose)
and ask for feedback before investing significant effort into providing pull
requests for review.

## Features

- support for generating a JSON payload from a specified metadata payload
  format version
  - this can be generated by calling the `Encode` function from a specific
    format version or by calling the top-level `Encode` function and
    specifying a valid format version number
- support for decoding a given (valid) domain metadata payload
  - the intent is to support decoding any given payload matching the set of
    supported format versions
  - the caller provides an instance of a specific format version of
    the domain metadata payload and the `Decode` function for that
    format version is used
  - once a format version is stable, the intent is to support creating and
    decoding it using this library indefinitely
    - this allows the sysadmin using the `check_whois` plugin from the
      `atc0005/check-whois` project to specify what version of the payload
      format they wish to create (i.e., "locking" the chosen payload format
      version)
    - this allows the sysadmin using a reporting tool to consume a domain
      metadata payload generated by the `check_whois` plugin in the same fixed
      version as the one they asked the `check_whois` plugin to create
    - this process should continue to work as-is until the sysadmin decides to
      explicitly change the domain metadata payload format version
      they're working with; updating this library should not break payload
      generation or consumption

> [!NOTE]
>
> See the [Forward Format Compatibility
> (FFC)](#forward-format-compatibility-ffc) section for more information
> regarding (limited) automatic conversion support.

## Additional notes

For additional details, please see:

- the [format versions history](./format/CHANGES.md) doc for notable changes
  to the payload formats
- the [pkg.go.dev](https://pkg.go.dev/github.com/atc0005/domain-payload) site
  for usage details not covered by this README file

## Changelog

See the [`CHANGELOG.md`](CHANGELOG.md) file for the changes associated with
each release of this application. Changes that have been merged to `master`,
but not yet an official release may also be noted in the file under the
`Unreleased` section. A helpful link to the Git commit history since the last
official release is also provided for further review.

## Examples

### Imports

Add this line to your imports like so:

```golang
package main

import (
  "fmt"
  "log"
  "os"

  payload "github.com/atc0005/domain-payload"
)
```

and pull in a specific version of this library that you'd like to use.

```console
go get github.com/atc0005/domain-payload@v0.1.0
```

Alternatively, you can use the latest stable tag available to get started:

```console
go get github.com/atc0005/domain-payload@latest
```

See <https://pkg.go.dev/github.com/atc0005/domain-payload> for specific examples.

See <https://pkg.go.dev/github.com/atc0005/domain-payload?tab=importedby> for
projects that are using this library.

### Encoding a payload

See the `check_whois` monitoring plugin from the `atc0005/check-whois` project
for an example of how a domain metadata payload is generated and embedded
within plugin output (for later retrieval and parsing).

### Decoding a payload

See the Nagios XI API example in this repo for how to combine the use of this
library with the `atc0005/go-nagios` library to extract, decode and unmarshal
an embedded payload to a specific format version of a domain metadata
payload.

## License

From the [LICENSE](LICENSE) file:

```license
MIT License

Copyright (c) 2026 Adam Chalkley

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

## Used by

See the Known importers lists below for a dynamically updated list of projects
using either this library or the original project.

- [Known importers (pkg.go.dev)](https://pkg.go.dev/github.com/atc0005/domain-payload?tab=importedby)

## References

- <https://github.com/atc0005/go-nagios>
- <https://github.com/atc0005/check-whois>

See also the [Used by](#used-by) section for projects known to be using this
package. Please
[report](https://github.com/atc0005/domain-payload/issues/new/choose) any
additional projects that we've missed!
