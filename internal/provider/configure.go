package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/gmcintire/terraform-provider-dnskitchen/internal/client"
)

// clientFrom converts provider data into a client. It returns nil without an
// error when the provider is not configured yet, which happens during validation.
func clientFrom(data any, diags *diag.Diagnostics) *client.Client {
	if data == nil {
		return nil
	}
	c, ok := data.(*client.Client)
	if !ok {
		diags.AddError("Unexpected provider data", fmt.Sprintf("Expected *client.Client, got %T. Report this as a provider bug.", data))
		return nil
	}
	return c
}

func apiError(diags *diag.Diagnostics, action string, err error) {
	diags.AddError("DNS Kitchen API error", fmt.Sprintf("Could not %s: %s", action, err))
}
