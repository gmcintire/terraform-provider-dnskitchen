package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/gmcintire/terraform-provider-dnskitchen/internal/client"
)

var (
	_ datasource.DataSource              = (*zoneRecordsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*zoneRecordsDataSource)(nil)
)

type zoneRecordsDataSource struct {
	client *client.Client
}

type zoneRecordsModel struct {
	ID       types.String        `tfsdk:"id"`
	ZoneName types.String        `tfsdk:"zone_name"`
	Name     types.String        `tfsdk:"name"`
	Type     types.String        `tfsdk:"type"`
	Records  []recordObjectModel `tfsdk:"records"`
}

type recordObjectModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	QualifiedName types.String `tfsdk:"qualified_name"`
	Type          types.String `tfsdk:"type"`
	TTL           types.Int64  `tfsdk:"ttl"`
	Data          types.String `tfsdk:"data"`
}

func newZoneRecordsDataSource() datasource.DataSource {
	return &zoneRecordsDataSource{}
}

func (d *zoneRecordsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zone_records"
}

func (d *zoneRecordsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The resource records in a DNS Kitchen zone, optionally filtered by name and type.",
		Attributes: map[string]schema.Attribute{
			"id":        schema.StringAttribute{Description: "The zone name.", Computed: true},
			"zone_name": schema.StringAttribute{Description: "The zone to list, such as example.com.", Required: true},
			"name": schema.StringAttribute{
				Description: "Only return records with this name relative to the zone. Use \"\" for the apex.",
				Optional:    true,
			},
			"type": schema.StringAttribute{
				Description: "Only return records of this type, such as MX.",
				Optional:    true,
			},
			"records": schema.ListNestedAttribute{
				Description: "The matching records, in the order the API returns them.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":             schema.StringAttribute{Description: "The record ID.", Computed: true},
						"name":           schema.StringAttribute{Description: "The name relative to the zone; empty for the apex.", Computed: true},
						"qualified_name": schema.StringAttribute{Description: "The fully qualified name with a trailing dot.", Computed: true},
						"type":           schema.StringAttribute{Description: "The record type.", Computed: true},
						"ttl":            schema.Int64Attribute{Description: "Time to live in seconds.", Computed: true},
						"data":           schema.StringAttribute{Description: "The record data as DNS Kitchen stores it.", Computed: true},
					},
				},
			},
		},
	}
}

func (d *zoneRecordsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (d *zoneRecordsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg zoneRecordsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	zone := cfg.ZoneName.ValueString()
	records, err := d.client.ListRecords(ctx, zone)
	if err != nil {
		apiError(&resp.Diagnostics, "list records in zone "+zone, err)
		return
	}

	cfg.ID = types.StringValue(zone)
	cfg.Records = []recordObjectModel{}
	for _, rec := range records {
		name := relativeName(rec.Name, zone)
		if !cfg.Name.IsNull() && !strings.EqualFold(cfg.Name.ValueString(), name) {
			continue
		}
		if !cfg.Type.IsNull() && !strings.EqualFold(cfg.Type.ValueString(), rec.Type) {
			continue
		}
		cfg.Records = append(cfg.Records, recordObjectModel{
			ID:            types.StringValue(rec.ID),
			Name:          types.StringValue(name),
			QualifiedName: types.StringValue(qualifiedName(name, zone)),
			Type:          types.StringValue(rec.Type),
			TTL:           types.Int64Value(int64(rec.TTL)),
			Data:          types.StringValue(rec.Data),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, cfg)...)
}
