// Copyright 2024 Adam Chalkley
//
// https://github.com/atc0005/check-whois
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/atc0005/check-whois/internal/config"
	"github.com/atc0005/check-whois/internal/domain/metadata"
	payload "github.com/atc0005/domain-payload"
	"github.com/atc0005/domain-payload/input"
	"github.com/atc0005/go-nagios"
	"github.com/rs/zerolog"
)

// addDomainPayload appends a given domain metadata payload (as a JSON encoded
// value) to plugin output.
func addDomainPayload(domain metadata.Domain, plugin *nagios.Plugin, cfg *config.Config) error {
	log := cfg.Log.With().Logger()

	// We convert the last exit code registered with the plugin to a suitable
	// service check state.
	serviceState := nagios.ExitCodeToStateLabel(plugin.ExitStatusCode)

	log.Debug().Msgf("%d errors registered with plugin", len(plugin.Errors))

	inputData := input.Values{
		Name:                                 domain.Name,
		Status:                               domain.Status,
		DataSource:                           domain.DataSource,
		Errors:                               plugin.Errors,
		RegistrarName:                        domain.RegistrarName,
		RegistrantName:                       domain.RegistrantName,
		RegistrantEmail:                      domain.RegistrantEmail,
		ExpirationDate:                       domain.ExpirationDate,
		UpdatedDate:                          domain.UpdatedDate,
		CreatedDate:                          domain.CreatedDate,
		ExpirationAgeInDaysWarningThreshold:  cfg.AgeWarning,
		ExpirationAgeInDaysCriticalThreshold: cfg.AgeCritical,
		ServiceState:                         serviceState,
	}

	stableFormats := payload.AvailableStableFormatVersions()

	if cfg.PayloadFormatVersion == payload.UnstablePayloadVersion {
		log.Warn().Msg("WARNING: Unstable/development payload format version chosen.")
		log.Warn().Msgf("It is recommended that you use a stable payload format version (available: %v).", stableFormats)
	}

	encodedPayload, encodedPayloadErr := payload.Encode(cfg.PayloadFormatVersion, inputData)

	if encodedPayloadErr != nil {
		return encodedPayloadErr
	}

	// fmt.Fprintln(os.Stderr, string(certChainSummary))
	// log.Debug().Str("json_payload", string(certChainSummary)).Msg("JSON payload before encoding")

	if zerolog.GlobalLevel() == zerolog.DebugLevel || zerolog.GlobalLevel() == zerolog.TraceLevel {
		log.Debug().Msg("JSON payload before encoding")

		var prettyJSON bytes.Buffer
		err := json.Indent(&prettyJSON, encodedPayload, "", "    ")
		if err == nil {
			fmt.Fprintln(os.Stderr, prettyJSON.String())
		}
	}

	// NOTE: AddPayloadString will NOT return an error if empty input is
	// provided.
	if _, err := plugin.AddPayloadBytes(encodedPayload); err != nil {
		return err
	}

	return nil
}
