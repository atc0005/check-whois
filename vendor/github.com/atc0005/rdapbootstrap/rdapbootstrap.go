// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/rdapbootstrap
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.
//
// Code in this file inspired by or generated with the help of Microsoft
// Copilot.

package rdapbootstrap

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
)

// RDAPBootstrap represents the RDAP DNS Bootstrap file published by IANA.
//
// See also:
//   - https://deployment.rdap.org/
//   - https://www.iana.org/assignments/rdap-dns
//   - https://data.iana.org/rdap/dns.json
//   - https://about.rdap.org/#additional
type RDAPBootstrap struct {
	Version     string        `json:"version"`
	Publication string        `json:"publication"`
	Description string        `json:"description"`
	Services    []RDAPService `json:"services"`
}

// RDAPService represents a service entry in the IANA RDAP DNS Bootstrap file
// provided as a two-element JSON array. The first element in the array is a
// collection of TLDs with the second element providing the RDAP server URLs
// used to query records for those TLDs.
//
// Example:
//
//	[
//		["com", "net"],
//		["https://rdap.verisign.com/com/v1/"]
//	]
type RDAPService struct {
	TLDs []string
	URLs []string
}

// EmbeddedRegistryFile is a bundled copy of the RDAP Bootstrap Service
// Registry for Domain Name Space file sourced periodically from
// https://data.iana.org/rdap/dns.json
//
// See also:
//   - https://deployment.rdap.org/
//   - https://www.iana.org/assignments/rdap-dns
//   - https://data.iana.org/rdap/dns.json
//   - https://about.rdap.org/#additional
//
//go:embed dns-current.json
var EmbeddedRegistryFile []byte //nolint:gochecknoglobals // embed requires this to be package level

// ErrInvalidInput indicates that invalid input was supplied.
var ErrInvalidInput = errors.New("invalid input")

// UnmarshalJSON implements json.Unmarshaler for RDAPService.
//
// Each service in the IANA RDAP bootstrap file is represented
// as a two-element JSON array.
//
// Example:
//
//	 [
//		["com", "net"],
//		["https://rdap.verisign.com/com/v1/"]
//	 ]
//
// The first element contains the TLDs, and the second contains
// the corresponding RDAP service URLs.
func (s *RDAPService) UnmarshalJSON(data []byte) error {
	var raw [][]string

	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("decode RDAP service: %w", err)
	}

	if len(raw) != 2 {
		return fmt.Errorf(
			"invalid RDAP service: expected 2 arrays, got %d: %w",
			len(raw),
			ErrInvalidInput,
		)
	}

	// Reject null or empty TLD arrays.
	if len(raw[0]) == 0 {
		return fmt.Errorf(
			"invalid RDAP service: TLD array is null or empty: %w",
			ErrInvalidInput,
		)
	}

	// Reject null or empty URL arrays.
	if len(raw[1]) == 0 {
		return fmt.Errorf(
			"invalid RDAP service: URL array is null or empty: %w",
			ErrInvalidInput,
		)
	}

	// Reject empty TLD strings.
	for i, tld := range raw[0] {
		if tld == "" {
			return fmt.Errorf(
				"invalid RDAP service: TLD at index %d is empty: %w",
				i,
				ErrInvalidInput,
			)
		}
	}

	// Reject empty URL strings.
	for i, url := range raw[1] {
		if url == "" {
			return fmt.Errorf(
				"invalid RDAP service: URL at index %d is empty: %w",
				i,
				ErrInvalidInput,
			)
		}
	}

	s.TLDs = raw[0]
	s.URLs = raw[1]

	return nil
}

// MarshalJSON implements json.Marshaler for RDAPService.
//
// It serializes the named fields into the two-element array
// format required by the IANA RDAP bootstrap specification.
func (s RDAPService) MarshalJSON() ([]byte, error) {
	return json.Marshal(
		[2][]string{
			s.TLDs,
			s.URLs,
		},
	)
}

// New returns a pointer to a RDAPBootstrap value represents the RDAP DNS
// Bootstrap file published by IANA. This value is generated using an embedded
// copy of that file which is sourced periodically from
// https://data.iana.org/rdap/dns.json
//
// See also:
//   - https://deployment.rdap.org/
//   - https://www.iana.org/assignments/rdap-dns
//   - https://data.iana.org/rdap/dns.json
//   - https://about.rdap.org/#additional
func New() (*RDAPBootstrap, error) {
	var bootstrap RDAPBootstrap

	if err := json.Unmarshal(EmbeddedRegistryFile, &bootstrap); err != nil {
		return nil, fmt.Errorf("failed to unmarshal DNS bootstrap: %v", err)
	}

	return &bootstrap, nil
}
