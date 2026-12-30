// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/check-whois
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

package main

import (
	// "syscall"

	"github.com/atc0005/go-nagios"
)

// annotateError is a helper function used to add additional human-readable
// explanation for errors encountered during plugin execution.
func annotateErrors(plugin *nagios.Plugin) {
	// If nothing to process, skip setup/processing steps.
	if len(plugin.Errors) == 0 {
		return
	}

	// Start off with the default advice collection.
	errorAdviceMap := nagios.DefaultErrorAnnotationMappings()

	// Example: Override specific error with project-specific feedback.
	// errorAdviceMap[syscall.ECONNRESET] = connectionResetByPeerAdvice

	// Apply error advice annotations.
	plugin.AnnotateRecordedErrors(errorAdviceMap)
}
