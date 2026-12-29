// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/domain-payload
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

package input

import (
	"time"
)

// Values is a collection of input data values that was provided to the plugin
// (e.g., CLI flags), gathered by the plugin (e.g., domain metadata) without
// any sysadmin-specified filtering applied to create a domain metadata
// payload.
type Values struct {
	// Name is the plaintext label for the domain.
	Name string

	// Status is the collection of Domain Status values provided by the caller
	// as-is without normalization applied. Normalization between WHOIS and
	// RDAP status values will be performed as part of the encoding process.
	//
	// NOTE: If normalization is applied by the caller this will impact this
	// library's ability to properly detect and normalize WHOIS and RDAP
	// status values. The results from providing values normalized by the
	// caller are undefined.
	Status []string

	// DataSource indicates the source of retrieved domain metadata (i.e.,
	// WHOIS or RDAP).
	DataSource string

	// Errors represents a potential collection of errors encountered while
	// retrieving a domain's metadata.
	Errors []error

	// RegistrarName provides the registrar name value for the domain.
	RegistrarName string

	// RegistrantName provides the registrant name value for the domain.
	RegistrantName string

	// RegistrantEmail provides the registrant email value for the domain.
	RegistrantEmail string

	// ExpirationDate indicates when this domain expires.
	ExpirationDate time.Time

	// UpdatedDate indicates when the domain metadata was last updated.
	UpdatedDate time.Time

	// CreatedDate indicates when this domain was created/registered.
	CreatedDate time.Time

	// ExpirationAgeInDaysWarningThreshold is the number of days remaining
	// before domain expiration when the domain should be considered to be
	// expiring and in a WARNING state.
	ExpirationAgeInDaysWarningThreshold int

	// ExpirationAgeInDaysCriticalThreshold is the number of days remaining
	// before domain expiration when the domain should be considered to be
	// expiring and in a CRITICAL state.
	ExpirationAgeInDaysCriticalThreshold int

	// ServiceState is the monitoring system's evaluated state for the service
	// check performed against a given domain (e.g., OK, CRITICAL, WARNING,
	// UNKNOWN).
	ServiceState string
}
