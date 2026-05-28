// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package lang

import (
	"github.com/hashicorp/hcl/v2"
)

// MissingRequiredAttributesDiagnosticExtra is attached to the Extra field of
// an hcl.Diagnostic reporting missing required attributes. It carries the
// machine-readable data a language server needs to offer a quickfix code
// action that inserts the missing attributes.
type MissingRequiredAttributesDiagnosticExtra struct {
	Kind              string    `json:"kind"`
	MissingAttributes []string  `json:"missingAttributes"`
	InsertAfterRange  hcl.Range `json:"insertAfterRange"`
}

func (e MissingRequiredAttributesDiagnosticExtra) DiagnosticExtraUnwrap() interface{} {
	return nil
}
