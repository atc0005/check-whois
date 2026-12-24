// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/domain-payload
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

package format0

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/atc0005/domain-payload/format/internal/shared"
	"github.com/atc0005/domain-payload/input"
)

// Encode processes the given domain metadata and returns a JSON payload of
// the specified format version. An error is returned if one occurs during
// processing or if an invalid payload version format is specified.
//
// NOTE: This function (and the rest of this package) is for the UNSTABLE
// payload format version 0. You are encouraged to use a stable format version
// instead of this UNSTABLE format version for any real work; the UNSTABLE
// payload format version 0 is for prototype and testing purposes only.
func Encode(inputData input.Values) ([]byte, error) {
	// FIXME: We may want to accept this as an argument for testing purposes.
	now := time.Now().UTC()

	domainExpireAgeWarning := now.AddDate(0, 0, inputData.ExpirationAgeInDaysWarningThreshold)
	domainExpireAgeCritical := now.AddDate(0, 0, inputData.ExpirationAgeInDaysCriticalThreshold)

	expiresText := shared.ExpirationStatus(
		inputData,
		domainExpireAgeCritical,
		domainExpireAgeWarning,
	)

	isExpiring := shared.IsExpiringDomain(inputData, domainExpireAgeCritical, domainExpireAgeWarning)
	isExpired := shared.IsExpiredDomain(inputData)

	domainIssues := DomainIssues{
		Warning: DomainIssuesWarning{
			Inactive:              shared.HasInactiveStatus(inputData),
			ClientRenewProhibited: shared.HasClientRenewProhibitedStatus(inputData),
			RenewProhibited:       shared.HasRenewProhibitedStatus(inputData),
			ServerRenewProhibited: shared.HasServerRenewProhibitedStatus(inputData),
			PendingRestore:        shared.HasPendingRestoreStatus(inputData),
			PendingTransfer:       shared.HasPendingTransferStatus(inputData),
			TransferPeriod:        shared.HasTransferPeriodStatus(inputData),
		},
		Critical: DomainIssuesCritical{
			ClientHold:       shared.HasClientHoldStatus(inputData),
			ServerHold:       shared.HasServerHoldStatus(inputData),
			PendingDelete:    shared.HasPendingDeleteStatus(inputData),
			RedemptionPeriod: shared.HasRedemptionPeriodStatus(inputData),
		},
		Potential: DomainIssuesPotential{
			PendingUpdate:            shared.HasPendingUpdateStatus(inputData),
			ClientUpdateProhibited:   shared.HasClientUpdateProhibitedStatus(inputData),
			ServerUpdateProhibited:   shared.HasServerUpdateProhibitedStatus(inputData),
			ServerTransferProhibited: shared.HasServerTransferProhibitedStatus(inputData),
		},
	}

	domainOverview := DomainOverview{
		OK: !isExpired &&
			!isExpiring &&
			!domainIssues.Confirmed() &&
			!domainIssues.Maybe(),
		Expiring:               isExpiring,
		Expired:                isExpired,
		ProblemStatusConfirmed: domainIssues.Confirmed(),
		ProblemStatusPotential: domainIssues.Maybe(),
	}

	domainExpMeta, lookupErr := shared.LookupDomainExpMetadata(inputData)
	if lookupErr != nil {
		return nil, lookupErr
	}

	domain := Domain{
		Name:                   inputData.Name,
		Status:                 shared.NormalizeStatusValues(inputData.Status),
		DataSource:             inputData.DataSource,
		RegistrarName:          inputData.RegistrarName,
		RegistrantName:         inputData.RegistrantName,
		RegistrantEmail:        inputData.RegistrantEmail,
		ExpirationDate:         inputData.ExpirationDate,
		UpdatedDate:            inputData.UpdatedDate,
		CreatedDate:            inputData.CreatedDate,
		DaysRemaining:          domainExpMeta.DaysRemainingPrecise,
		DaysRemainingTruncated: domainExpMeta.DaysRemainingTruncated,
		Summary:                expiresText,
	}

	payload := DomainPayload{
		FormatVersion: FormatVersion,
		FormatType:    FormatType,
		Errors:        shared.ErrorsToStrings(inputData.Errors),
		Domain:        domain,
		Overview:      domainOverview,
		Issues:        domainIssues,
		ServiceState:  inputData.ServiceState,
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf(
			"error marshaling cert chain payload as JSON: %w",
			err,
		)
	}

	return payloadJSON, nil
}
