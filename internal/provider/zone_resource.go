package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/gmcintire/terraform-provider-dnskitchen/internal/client"
)

var (
	_ resource.Resource                = (*zoneResource)(nil)
	_ resource.ResourceWithConfigure   = (*zoneResource)(nil)
	_ resource.ResourceWithImportState = (*zoneResource)(nil)
)

type zoneResource struct {
	client *client.Client
}

type zoneResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Created     types.String `tfsdk:"created"`
	Updated     types.String `tfsdk:"updated"`
	RecordCount types.Int64  `tfsdk:"record_count"`
}

func newZoneResource() resource.Resource {
	return &zoneResource{}
}

func (r *zoneResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zone"
}

func (r *zoneResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A DNS zone on DNS Kitchen. A new zone starts with an SOA record and three NS records. Destroying the zone deletes every record in it.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The zone name.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description:   "The zone name, such as example.com. Changing it creates a new zone.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"created": schema.StringAttribute{
				Description: "When the zone was created, as reported by DNS Kitchen.",
				Computed:    true,
			},
			"updated": schema.StringAttribute{
				Description: "When the zone last changed, as reported by DNS Kitchen.",
				Computed:    true,
			},
			"record_count": schema.Int64Attribute{
				Description: "Number of records in the zone, including SOA and NS.",
				Computed:    true,
			},
		},
	}
}

func (r *zoneResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *zoneResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan zoneResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	name := plan.Name.ValueString()
	if err := r.client.CreateZone(ctx, name); err != nil {
		apiError(&resp.Diagnostics, "create zone "+name, err)
		return
	}
	z, err := r.client.GetZone(ctx, name)
	if err != nil {
		apiError(&resp.Diagnostics, "read zone "+name+" after creating it", err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, zoneModelFrom(z, name))...)
}

func (r *zoneResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state zoneResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	name := state.ID.ValueString()
	z, err := r.client.GetZone(ctx, name)
	if err != nil && r.client.ZoneMissing(ctx, name, err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		apiError(&resp.Diagnostics, "read zone "+name, err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, zoneModelFrom(z, name))...)
}

// Update is never called with a real change: name forces replacement and the other
// attributes are computed. It copies the plan so refreshed values persist.
func (r *zoneResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan zoneResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *zoneResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state zoneResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	name := state.ID.ValueString()
	err := r.client.DeleteZone(ctx, name)
	if err != nil && !r.client.ZoneMissing(ctx, name, err) {
		apiError(&resp.Diagnostics, "delete zone "+name, err)
	}
}

func (r *zoneResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), req.ID)...)
}

func zoneModelFrom(z *client.Zone, name string) zoneResourceModel {
	return zoneResourceModel{
		ID:          types.StringValue(name),
		Name:        types.StringValue(name),
		Created:     types.StringValue(z.Created),
		Updated:     types.StringValue(z.Updated),
		RecordCount: types.Int64Value(int64(z.RecordCount)),
	}
}
