// Copyright 2021 Adam Chalkley
//
// https://github.com/atc0005/check-whois
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

module github.com/atc0005/check-whois

// Set module version to highest value used by dependencies
go 1.26.0

// Allow for testing local changes before they're published.
// replace github.com/atc0005/rdapbootstrap => ../rdapbootstrap-testing
// replace github.com/atc0005/rdapbootstrap => ../rdapbootstrap

// replace github.com/atc0005/domain-payload => ../domain-payload

require (
	github.com/atc0005/domain-payload v0.1.0
	github.com/atc0005/go-nagios v0.20.0
	github.com/atc0005/rdapbootstrap v0.1.2
	github.com/likexian/whois v1.15.7
	github.com/likexian/whois-parser v1.24.21
	github.com/openrdap/rdap v0.10.2
	github.com/rs/zerolog v1.35.1
)

require (
	github.com/alecthomas/kingpin/v2 v2.4.0 // indirect
	github.com/alecthomas/units v0.0.0-20240927000941-0f3dac36c52b // indirect
	github.com/likexian/gokit v0.25.16 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mitchellh/go-homedir v1.1.0 // indirect
	github.com/xhit/go-str2duration/v2 v2.2.0 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
