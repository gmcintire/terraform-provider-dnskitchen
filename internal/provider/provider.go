// Package provider implements the dns.kitchen Terraform provider.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/gmcintire/terraform-provider-dnskitchen/internal/client"
)

const (
	envAPIKey  = "DNSKITCHEN_API_KEY"
	envBaseURL = "DNSKITCHEN_BASE_URL"
)

var _ provider.Provider = (*dnsKitchenProvider)(nil)

type dnsKitchenProvider struct {
	version string
}

type providerModel struct {
	APIKey  types.String `tfsdk:"api_key"`
	BaseURL types.String `tfsdk:"base_url"`
}

// New returns a constructor for the provider at the given version.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &dnsKitchenProvider{version: version}
	}
}

func (p *dnsKitchenProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "dnskitchen"
	resp.Version = p.version
}

func (p *dnsKitchenProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages zones and resource records on DNS Kitchen (https://dns.kitchen).",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Description: "DNS Kitchen API key from the countertop. Falls back to the " + envAPIKey + " environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
			"base_url": schema.StringAttribute{
				Description: "API host. Defaults to " + client.DefaultBaseURL + ", or the " + envBaseURL + " environment variable.",
				Optional:    true,
			},
		},
	}
}

func (p *dnsKitchenProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := firstSet(cfg.APIKey, os.Getenv(envAPIKey))
	if apiKey == "" {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "Missing DNS Kitchen API key",
			"Set api_key in the provider block or the "+envAPIKey+" environment variable. Generate a key on the DNS Kitchen countertop.")
		return
	}
	baseURL := firstSet(cfg.BaseURL, os.Getenv(envBaseURL))
	if baseURL == "" {
		baseURL = client.DefaultBaseURL
	}

	c := client.New(baseURL, apiKey, "terraform-provider-dnskitchen/"+p.version)
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *dnsKitchenProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newZoneResource,
		newZoneRecordResource,
	}
}

func (p *dnsKitchenProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		newZoneDataSource,
		newZoneRecordsDataSource,
	}
}

func firstSet(v types.String, fallback string) string {
	if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		return v.ValueString()
	}
	return fallback
}
