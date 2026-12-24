// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/domain-payload
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

package format0

// Confirmed is a helper function to indicate whether confirmed issues are
// present with the evaluated domain metadata. See also [DomainIssues.Maybe].
//
// NOTE: This function (and the rest of this package) is for the UNSTABLE
// payload format version 0. You are encouraged to use a stable format version
// instead of this UNSTABLE format version for any real work; the UNSTABLE
// payload format version 0 is for prototype and testing purposes only.
func (di DomainIssues) Confirmed() bool {
	switch {
	case di.Warning.Inactive:
		return true

	case di.Warning.ClientRenewProhibited:
		return true

	case di.Warning.RenewProhibited:
		return true

	case di.Warning.ServerRenewProhibited:
		return true

	case di.Warning.PendingRestore:
		return true

	case di.Warning.PendingTransfer:
		return true

	case di.Warning.TransferPeriod:
		return true

	case di.Critical.ClientHold:
		return true

	case di.Critical.ServerHold:
		return true

	case di.Critical.PendingDelete:
		return true

	case di.Critical.RedemptionPeriod:
		return true

	default:
		return false
	}
}

// Maybe is a helper function to indicate whether unconfirmed but potential
// issues are present with the evaluated domain metadata. This helper function
// does not indicate whether confirmed issues are present. See also
// [DomainIssues.Confirmed].
//
// NOTE: This function (and the rest of this package) is for the UNSTABLE
// payload format version 0. You are encouraged to use a stable format version
// instead of this UNSTABLE format version for any real work; the UNSTABLE
// payload format version 0 is for prototype and testing purposes only.
func (di DomainIssues) Maybe() bool {
	switch {
	case di.Potential.PendingUpdate:
		return true

	case di.Potential.ClientUpdateProhibited:
		return true

	case di.Potential.ServerUpdateProhibited:
		return true

	case di.Potential.ServerTransferProhibited:
		return true

	default:
		return false
	}
}
