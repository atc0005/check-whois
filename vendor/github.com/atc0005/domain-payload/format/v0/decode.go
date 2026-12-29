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
	"io"

	"github.com/atc0005/domain-payload/format/common"
)

// Decode accepts a Reader which provides a domain metadata payload and
// decodes/unmarshals it into the given destination. An error is returned if
// one occurs when decoding the payload.
//
// NOTE: This function (and the rest of this package) is for the UNSTABLE
// payload format version 0. You are encouraged to use a stable format version
// instead of this UNSTABLE format version for any real work; the UNSTABLE
// payload format version 0 is for prototype and testing purposes only.
//
// Unlike some stable payload format versions, automatic Forward Format
// Compatibility (FFC) is unsupported for format version 0. Also, unlike other
// format versions, this function *intentionally* omits much of the validation
// applied to input payload format versions and decoding destination targets.
// YMMV.
//
// NOTE: The option to permit decoding unknown JSON fields into a given
// destination is available to the caller, but the results are unlikely to be
// useful. Use this option with caution.
func Decode(dest *DomainPayload, input io.Reader, allowUnknownFields bool) error {
	dec := json.NewDecoder(input)

	if !allowUnknownFields {
		dec.DisallowUnknownFields()
	}

	// Decode the first JSON object.
	if err := dec.Decode(dest); err != nil {
		return fmt.Errorf(
			"failed to decode domain payload: %w",
			err,
		)
	}

	// If there is more than one object, something is off.
	if dec.More() {
		return fmt.Errorf(
			"input contains multiple JSON objects;"+
				" only one JSON object is supported: %w",
			ErrInvalidPayloadFormat,
		)
	}

	if dest.FormatType != FormatType {
		return fmt.Errorf(
			"payload format type %s specified: %w",
			dest.FormatType,
			common.ErrUnsupportedPayloadFormatType,
		)
	}

	return nil
}
