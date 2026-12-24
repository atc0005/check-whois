// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/domain-payload
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.
//
// Code in this file inspired by or generated with the help of ChatGPT, OpenAI.

package shared

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/atc0005/domain-payload/input"
	"github.com/atc0005/domain-payload/internal/textutils"
)

// Nagios plugin/service check state "labels". These values are used (where
// applicable) by the DomainPayload `ServiceState` field.
const (
	StateOKLabel        string = "OK"
	StateWARNINGLabel   string = "WARNING"
	StateCRITICALLabel  string = "CRITICAL"
	StateUNKNOWNLabel   string = "UNKNOWN"
	StateDEPENDENTLabel string = "DEPENDENT"
)

// DomainExpirationMetadata is a bundle of domain expiration related metadata
// used when preparing a domain payload for inclusion in plugin output.
type DomainExpirationMetadata struct {
	DaysRemainingTruncated int
	DaysRemainingPrecise   float64
}

// DomainStatusSearchTerms represents the pair of RDAP and WHOIS status values
// that are matched against the domain status values provided by a domain's
// metadata.
type DomainStatusSearchTerms struct {
	StatusTextRDAP  string
	StatusTextWHOIS string
}

// LookupDomainExpMetadata is a helper function used to lookup specific domain
// expiration metadata values used when preparing a domain metadata payload
// for inclusion in plugin output.
func LookupDomainExpMetadata(inputData input.Values) (DomainExpirationMetadata, error) {
	if inputData.CreatedDate.IsZero() || inputData.ExpirationDate.IsZero() {
		return DomainExpirationMetadata{}, fmt.Errorf(
			"unable to determine expiration: %w",
			ErrMissingValue,
		)
	}

	daysRemainingTruncated, expLookupErr := ExpiresInDays(inputData)
	if expLookupErr != nil {
		return DomainExpirationMetadata{}, fmt.Errorf(
			"error calculating the number of days until the domain %s expires: %w",
			inputData.Name,
			expLookupErr,
		)
	}

	daysRemainingPrecise, expLookupErrPrecise := ExpiresInDaysPrecise(inputData)
	if expLookupErrPrecise != nil {
		return DomainExpirationMetadata{}, fmt.Errorf(
			"error calculating the number of days until the domain %s expires: %w",
			inputData.Name,
			expLookupErrPrecise,
		)
	}

	return DomainExpirationMetadata{
		DaysRemainingPrecise:   daysRemainingPrecise,
		DaysRemainingTruncated: daysRemainingTruncated,
	}, nil
}

// ExpirationStatus receives domain metadata and the expiration threshold
// values for CRITICAL and WARNING states and returns a human-readable string
// indicating the overall status at a glance.
func ExpirationStatus(inputData input.Values, ageCritical time.Time, ageWarning time.Time) string {
	var expiresText string
	domainExpiration := inputData.ExpirationDate

	switch {
	case domainExpiration.Before(time.Now()):
		expiresText = fmt.Sprintf(
			"[EXPIRED] %s",
			FormattedExpiration(domainExpiration),
		)

	case domainExpiration.Before(ageCritical):
		expiresText = fmt.Sprintf(
			"[%s] %s",
			StateCRITICALLabel,
			FormattedExpiration(domainExpiration),
		)

	case domainExpiration.Before(ageWarning):
		expiresText = fmt.Sprintf(
			"[%s] %s",
			StateWARNINGLabel,
			FormattedExpiration(domainExpiration),
		)

	default:
		expiresText = fmt.Sprintf(
			"[%s] %s",
			StateOKLabel,
			FormattedExpiration(domainExpiration),
		)

	}

	return expiresText
}

// IsExpiredDomain receives domain metadata and returns a boolean value
// indicating whether the domain has expired.
// func IsExpiredDomain(inputData input.Values) bool {
// 	return inputData.ExpirationDate.Before(time.Now())
// }

// IsExpiredDomain asserts that the given domain metadata indicates that the
// domain is expired.
func IsExpiredDomain(inputData input.Values) bool {
	if inputData.CreatedDate.IsZero() || inputData.ExpirationDate.IsZero() {
		return false // we can't make this determination using a zero value
	}

	return inputData.ExpirationDate.Before(time.Now())
}

// IsExpiringDomain asserts that the given domain metadata indicates the
// domain is expiring.
func IsExpiringDomain(inputData input.Values, ageCritical time.Time, ageWarning time.Time) bool {
	if inputData.CreatedDate.IsZero() || inputData.ExpirationDate.IsZero() {
		return false // we can't make this determination using a zero value
	}

	switch {
	case !IsExpiredDomain(inputData) && inputData.ExpirationDate.Before(ageCritical):
		return true

	case !IsExpiredDomain(inputData) && inputData.ExpirationDate.Before(ageWarning):
		return true
	}

	return false
}

// ExpiresInDays evaluates the given domain metadata and returns the number of
// days until the domain expires. If already expired, a negative number is
// returned indicating how many days the domain is past expiration.
//
// An error is returned if the domain metadata indicates it is a zero value.
func ExpiresInDays(inputData input.Values) (int, error) {
	if inputData.CreatedDate.IsZero() || inputData.ExpirationDate.IsZero() {
		return 0, fmt.Errorf(
			"func ExpiresInDays: unable to determine expiration: %w",
			ErrMissingValue,
		)
	}

	timeRemaining := time.Until(inputData.ExpirationDate).Hours()

	// Toss remainder so that we only get the whole number of days
	daysRemaining := int(math.Trunc(timeRemaining / 24))

	return daysRemaining, nil
}

// ExpiresInDaysPrecise evaluates the given domain and returns the number
// of days until the domain expires as a floating point number. This
// number is rounded down.
//
// If already expired, a negative number is returned indicating how many days
// the domain is past expiration.
//
// An error is returned if the domain metadata indicates it is a zero value.
func ExpiresInDaysPrecise(inputData input.Values) (float64, error) {
	if inputData.CreatedDate.IsZero() || inputData.ExpirationDate.IsZero() {
		return 0, fmt.Errorf(
			"func ExpiresInDaysPrecise: unable to determine expiration: %w",
			ErrMissingValue,
		)
	}

	timeRemaining := time.Until(inputData.ExpirationDate).Hours()

	// Round down to the nearest two decimal places.
	daysRemaining := timeRemaining / 24
	daysRemaining = math.Floor(daysRemaining*100) / 100

	return daysRemaining, nil
}

// FormattedExpiration receives a Time value and converts it to a string
// representing the largest useful whole units of time in days and hours. For
// example, if a domain has 1 year, 2 days and 3 hours remaining until
// expiration, this function will return the string '367d 3h remaining', but
// if only 3 hours remain then '3h remaining' will be returned. If a
// domain has expired, the 'ago' suffix will be used instead. For
// example, if a domain has expired 3 hours ago, '3h ago' will be
// returned.
func FormattedExpiration(expireTime time.Time) string {
	timeRemaining := time.Until(expireTime).Hours()

	var domainExpired bool
	var formattedTimeRemainingStr string
	var daysRemainingStr string
	var hoursRemainingStr string

	// Flip sign back to positive, note that domain is expired for later use
	if timeRemaining < 0 {
		domainExpired = true
		timeRemaining *= -1
	}

	// Toss remainder so that we only get the whole number of days
	daysRemaining := math.Trunc(timeRemaining / 24)

	if daysRemaining > 0 {
		daysRemainingStr = fmt.Sprintf("%dd", int64(daysRemaining))
	}

	// Multiply the whole number of days by 24 to get the hours value, then
	// subtract from the original number of hours until domain expiration to
	// get the number of hours leftover from the days calculation.
	hoursRemaining := math.Trunc(timeRemaining - (daysRemaining * 24))

	hoursRemainingStr = fmt.Sprintf("%dh", int64(hoursRemaining))

	// Only join days and hours remaining if there *are* days remaining.
	switch {
	case daysRemainingStr != "":
		formattedTimeRemainingStr = strings.Join(
			[]string{daysRemainingStr, hoursRemainingStr},
			" ",
		)
	default:
		formattedTimeRemainingStr = hoursRemainingStr
	}

	switch {
	case !domainExpired:
		formattedTimeRemainingStr = strings.Join([]string{formattedTimeRemainingStr, "remaining"}, " ")
	case domainExpired:
		formattedTimeRemainingStr = strings.Join([]string{formattedTimeRemainingStr, "ago"}, " ")
	}

	return formattedTimeRemainingStr

}

// ErrorsToStrings converts a collection of error interfaces to string values.
func ErrorsToStrings(errs []error) []string {
	stringErrs := make([]string, 0, len(errs))
	for _, err := range errs {
		stringErrs = append(stringErrs, err.Error())
	}

	return stringErrs
}

// HasPendingRenewStatus indicates whether the given WHOIS or RDAP domain
// metadata indicates that domain has a PendingRenew status.
func HasPendingRenewStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPPendingRenew,
		StatusTextWHOIS: StatusTextWHOISPendingRenew,
	})
}

// HasPendingRestoreStatus indicates whether the given WHOIS or RDAP domain
// metadata indicates that domain has a PendingRestore status.
func HasPendingRestoreStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPPendingRestore,
		StatusTextWHOIS: StatusTextWHOISPendingRestore,
	})
}

// HasTransferPeriodStatus indicates whether the given WHOIS or RDAP domain
// metadata indicates that domain has a TransferPeriod status.
func HasTransferPeriodStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPTransferPeriod,
		StatusTextWHOIS: StatusTextWHOISTransferPeriod,
	})
}

// HasPendingTransferStatus indicates whether the given WHOIS or RDAP domain
// metadata indicates that domain has a PendingTransfer status.
func HasPendingTransferStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPPendingTransfer,
		StatusTextWHOIS: StatusTextWHOISPendingTransfer,
	})
}

// HasPendingDeleteStatus indicates whether the given WHOIS or RDAP domain
// metadata indicates that domain has a PendingDelete status.
func HasPendingDeleteStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPPendingDelete,
		StatusTextWHOIS: StatusTextWHOISPendingDelete,
	})
}

// HasRedemptionPeriodStatus indicates whether the given WHOIS or RDAP domain
// metadata indicates that domain has a RedemptionPeriod status.
func HasRedemptionPeriodStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPRedemptionPeriod,
		StatusTextWHOIS: StatusTextWHOISRedemptionPeriod,
	})
}

// HasClientRenewProhibitedStatus indicates whether the given WHOIS or RDAP
// domain metadata indicates that domain has a ClientRenewProhibited status.
func HasClientRenewProhibitedStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPClientRenewProhibited,
		StatusTextWHOIS: StatusTextWHOISClientRenewProhibited,
	})
}

// HasRenewProhibitedStatus indicates whether the given WHOIS or RDAP
// domain metadata indicates that domain has a RenewProhibited status.
func HasRenewProhibitedStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPRenewProhibited,
		StatusTextWHOIS: StatusTextWHOISRenewProhibited,
	})
}

// HasServerRenewProhibitedStatus indicates whether the given WHOIS or RDAP
// domain metadata indicates that domain has a ServerRenewProhibited status.
func HasServerRenewProhibitedStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPServerRenewProhibited,
		StatusTextWHOIS: StatusTextWHOISServerRenewProhibited,
	})
}

// HasInactiveStatus indicates whether the given WHOIS or RDAP
// domain metadata indicates that domain has an Inactive status.
func HasInactiveStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPInactive,
		StatusTextWHOIS: StatusTextWHOISInactive,
	})
}

// HasClientHoldStatus indicates whether the given WHOIS or RDAP
// domain metadata indicates that domain has a ClientHold status.
func HasClientHoldStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPClientHold,
		StatusTextWHOIS: StatusTextWHOISClientHold,
	})
}

// HasServerHoldStatus indicates whether the given WHOIS or RDAP
// domain metadata indicates that domain has a ServerHold status.
func HasServerHoldStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPServerHold,
		StatusTextWHOIS: StatusTextWHOISServerHold,
	})
}

// HasPendingUpdateStatus indicates whether the given WHOIS or RDAP
// domain metadata indicates that domain has a PendingUpdate status.
func HasPendingUpdateStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPPendingUpdate,
		StatusTextWHOIS: StatusTextWHOISPendingUpdate,
	})
}

// HasServerUpdateProhibitedStatus indicates whether the given WHOIS or RDAP
// domain metadata indicates that domain has a ServerUpdateProhibited status.
func HasServerUpdateProhibitedStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPServerUpdateProhibited,
		StatusTextWHOIS: StatusTextWHOISServerUpdateProhibited,
	})
}

// HasServerTransferProhibitedStatus indicates whether the given WHOIS or RDAP
// domain metadata indicates that domain has a ServerTransferProhibitedSstatus.
func HasServerTransferProhibitedStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPServerTransferProhibited,
		StatusTextWHOIS: StatusTextWHOISServerTransferProhibited,
	})
}

// HasClientUpdateProhibitedStatus indicates whether the given WHOIS or RDAP
// domain metadata indicates that domain has a ClientUpdateProhibited status.
func HasClientUpdateProhibitedStatus(inputData input.Values) bool {
	return hasStatus(inputData.Status, DomainStatusSearchTerms{
		StatusTextRDAP:  StatusTextRDAPClientUpdateProhibited,
		StatusTextWHOIS: StatusTextWHOISClientUpdateProhibited,
	})
}

// hasStatus is a helper function which asserts that the status values in a
// domain's metadata reflect a given WHOIS or RDAP status.
// func hasStatus(domainStatusVals []string, whoisStatusText string, rdapStatusText string) bool {
func hasStatus(domainStatusVals []string, statusSearchTerms DomainStatusSearchTerms) bool {
	statusValsTrimmed := textutils.TrimSpace(domainStatusVals)

	switch {
	case textutils.InList(statusSearchTerms.StatusTextRDAP, statusValsTrimmed, true):
		return true

	case textutils.InList(statusSearchTerms.StatusTextWHOIS, statusValsTrimmed, true):
		return true

	default:
		return false
	}
}

// buildStatusNormalizationMap creates a lookup map for WHOIS to RDAP status
// values.
func buildStatusNormalizationMap() map[string]string {
	var statusMappings = []struct {
		whois string
		rdap  string
	}{
		{StatusTextWHOISActive, StatusTextRDAPActive},
		{StatusTextWHOISAddPeriod, StatusTextRDAPAddPeriod},
		{StatusTextWHOISAssociated, StatusTextRDAPAssociated},
		{StatusTextWHOISAutoRenewPeriod, StatusTextRDAPAutoRenewPeriod},
		{StatusTextWHOISClientDeleteProhibited, StatusTextRDAPClientDeleteProhibited},
		{StatusTextWHOISClientHold, StatusTextRDAPClientHold},
		{StatusTextWHOISClientRenewProhibited, StatusTextRDAPClientRenewProhibited},
		{StatusTextWHOISClientTransferProhibited, StatusTextRDAPClientTransferProhibited},
		{StatusTextWHOISClientUpdateProhibited, StatusTextRDAPClientUpdateProhibited},
		{StatusTextWHOISInactive, StatusTextRDAPInactive},
		{StatusTextWHOISPendingCreate, StatusTextRDAPPendingCreate},
		{StatusTextWHOISPendingDelete, StatusTextRDAPPendingDelete},
		{StatusTextWHOISPendingRenew, StatusTextRDAPPendingRenew},
		{StatusTextWHOISPendingRestore, StatusTextRDAPPendingRestore},
		{StatusTextWHOISPendingTransfer, StatusTextRDAPPendingTransfer},
		{StatusTextWHOISPendingUpdate, StatusTextRDAPPendingUpdate},
		{StatusTextWHOISRedemptionPeriod, StatusTextRDAPRedemptionPeriod},
		{StatusTextWHOISRenewPeriod, StatusTextRDAPRenewPeriod},
		{StatusTextWHOISServerDeleteProhibited, StatusTextRDAPServerDeleteProhibited},
		{StatusTextWHOISServerHold, StatusTextRDAPServerHold},
		{StatusTextWHOISServerRenewProhibited, StatusTextRDAPServerRenewProhibited},
		{StatusTextWHOISServerTransferProhibited, StatusTextRDAPServerTransferProhibited},
		{StatusTextWHOISServerUpdateProhibited, StatusTextRDAPServerUpdateProhibited},
		{StatusTextWHOISTransferPeriod, StatusTextRDAPTransferPeriod},
	}

	m := make(map[string]string, len(statusMappings)*2)

	for _, mapping := range statusMappings {
		m[strings.ToLower(mapping.whois)] = mapping.rdap
		m[strings.ToLower(mapping.rdap)] = mapping.rdap
	}

	return m
}

// normalizeStatusValue attempts to normalize the given WHOIS or RDAP status
// value into an equivalent RDAP status value.
func normalizeStatusValue(val string) string {
	statusNormalizationMap := buildStatusNormalizationMap()

	if status, ok := statusNormalizationMap[strings.ToLower(val)]; ok {
		return status
	}

	return fmt.Sprintf("unknown status: %s", val)
}

// NormalizeStatusValues accepts a collection of domain status values and
// returns an equivalent collection with consistent casing and text. If the
// input collection is nil or empty an empty collection is returned.
func NormalizeStatusValues(vals []string) []string {
	statusValsTrimmed := textutils.TrimSpace(vals)
	normalizedVals := make([]string, 0, len(vals))

	for _, val := range statusValsTrimmed {
		normalizedVals = append(normalizedVals, normalizeStatusValue(val))
	}

	return normalizedVals
}
