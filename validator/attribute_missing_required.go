// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package validator

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/hcl-lang/lang"
	"github.com/hashicorp/hcl-lang/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

type MissingRequiredAttribute struct{}

func (v MissingRequiredAttribute) Visit(ctx context.Context, node hclsyntax.Node, nodeSchema schema.Schema) (context.Context, hcl.Diagnostics) {
	var diags hcl.Diagnostics

	body, ok := node.(*hclsyntax.Body)
	if !ok {
		return ctx, diags
	}

	if nodeSchema == nil {
		return ctx, diags
	}

	bodySchema := nodeSchema.(*schema.BodySchema)
	if bodySchema.Attributes == nil {
		return ctx, diags
	}

	var missing []string
	for name, attr := range bodySchema.Attributes {
		if attr.IsRequired {
			if _, ok := body.Attributes[name]; !ok {
				missing = append(missing, name)
			}
		}
	}
	if len(missing) == 0 {
		return ctx, diags
	}
	sort.Strings(missing)

	quoted := make([]string, len(missing))
	for i, name := range missing {
		quoted[i] = fmt.Sprintf("%q", name)
	}

	var summary, detail string
	if len(missing) == 1 {
		summary = fmt.Sprintf("Required attribute %s not specified", quoted[0])
		detail = fmt.Sprintf("An attribute named %s is required here", quoted[0])
	} else {
		summary = fmt.Sprintf("Required attributes not specified: %s", strings.Join(quoted, ", "))
		detail = fmt.Sprintf("The following attributes are required here: %s", strings.Join(quoted, ", "))
	}

	diags = append(diags, &hcl.Diagnostic{
		Severity: hcl.DiagError,
		Summary:  summary,
		Detail:   detail,
		Subject:  body.SrcRange.Ptr(),
		Extra: lang.MissingRequiredAttributesDiagnosticExtra{
			Kind:              "missingRequiredAttributes",
			MissingAttributes: missing,
			InsertAfterRange:  body.EndRange,
		},
	})

	return ctx, diags
}
