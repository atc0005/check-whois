// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/rdapbootstrap
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

// Package rdapbootstrap provides a copy of the RDAP Bootstrap Service
// Registry for Domain Name Space (dns.json) file for Go applications that
// wish to use a cached copy of the file easily kept up to date using tools
// such as Dependabot.
//
// Using a cached (but current) copy of the file allows diagnostic tools to
// skip downloading a fresh copy for each invocation. This may be required for
// use cases such as monitoring plugins which may run many times in parallel
// and do not want the complexity of downloading and maintaining a locally
// synced copy of the file or the potential abuse of data.iana.org systems
// from repeat (uncached) downloads of the file.
package rdapbootstrap
