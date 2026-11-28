package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/gmcintire/terraform-provider-dnskitchen/internal/client"
)

var (
	_ datasource.DataSource              = (*zoneDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*zoneDataSource)(nil)
)

type zoneDataSource struct {
	client *client.Client
}

type zoneDataSourceModel struct {
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Created           types.String `tfsdk:"created"`
	Updated           types.String `tfsdk:"updated"`
	RecordCount       types.Int64  `tfsdk:"record_count"`
	RecordCountByType types.Map    `tfsdk:"record_count_by_type"`
}

func newZoneDataSource() datasource.DataSource {
	return &zoneDataSource{}
}

func (d *zoneDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zone"
}

func (d *zoneDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Information about an existing DNS Kitchen zone.",
		Attributes: map[string]schema.Attribute{
			"id":      schema.StringAttribute{Description: "The zone name.", Computed: true},
			"name":    schema.StringAttribute{Description: "The zone name, such as example.com.", Required: true},
			"created": schema.StringAttribute{Description: "When the zone was created.", Computed: true},
			"updated": schema.StringAttribute{Description: "When the zone last changed.", Computed: true},
			"record_count": schema.Int64Attribute{
				Description: "Number of records in the zone, including SOA and NS.",
				Computed:    true,
			},
			"record_count_by_type": schema.MapAttribute{
				Description: "Number of records per record type, such as {NS = 3, TXT = 2}.",
				ElementType: types.Int64Type,
				Computed:    true,
			},
		},
	}
}

func (d *zoneDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (d *zoneDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg zoneDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	name := cfg.Name.ValueString()
	z, err := d.client.GetZone(ctx, name)
	if err != nil {
		apiError(&resp.Diagnostics, "read zone "+name, err)
		return
	}
	counts := make(map[string]int64, len(z.RecordCountByType))
	for t, n := range z.RecordCountByType {
		counts[t] = int64(n)
	}
	byType, diags := types.MapValueFrom(ctx, types.Int64Type, counts)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, zoneDataSourceModel{
		ID:                types.StringValue(name),
		Name:              types.StringValue(name),
		Created:           types.StringValue(z.Created),
		Updated:           types.StringValue(z.Updated),
		RecordCount:       types.Int64Value(int64(z.RecordCount)),
		RecordCountByType: byType,
	})...)
}
