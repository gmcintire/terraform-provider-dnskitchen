package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/gmcintire/terraform-provider-dnskitchen/internal/client"
)

const defaultTTL = 3600

var (
	_ resource.Resource                   = (*zoneRecordResource)(nil)
	_ resource.ResourceWithConfigure      = (*zoneRecordResource)(nil)
	_ resource.ResourceWithImportState    = (*zoneRecordResource)(nil)
	_ resource.ResourceWithValidateConfig = (*zoneRecordResource)(nil)
)

type zoneRecordResource struct {
	client *client.Client
}

type zoneRecordModel struct {
	ID            types.String `tfsdk:"id"`
	ZoneName      types.String `tfsdk:"zone_name"`
	Name          types.String `tfsdk:"name"`
	QualifiedName types.String `tfsdk:"qualified_name"`
	Type          types.String `tfsdk:"type"`
	TTL           types.Int64  `tfsdk:"ttl"`
	Data          types.String `tfsdk:"data"`
}

func newZoneRecordResource() resource.Resource {
	return &zoneRecordResource{}
}

func (r *zoneRecordResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zone_record"
}

func (r *zoneRecordResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A resource record in a DNS Kitchen zone. DNS Kitchen may assign a new record ID when a record changes, so plans show id as known after apply.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The record ID. It may change when the record changes.",
				Computed:    true,
			},
			"zone_name": schema.StringAttribute{
				Description:   "The zone that holds the record, such as example.com. Changing it creates a new record.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Description: "The name relative to the zone, such as www. Leave empty for the zone apex.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
			},
			"qualified_name": schema.StringAttribute{
				Description: "The fully qualified name with a trailing dot, such as www.example.com.",
				Computed:    true,
			},
			"type": schema.StringAttribute{
				Description: "The record type in upper case, such as A, AAAA, CNAME, MX, TXT, SRV or CAA.",
				Required:    true,
			},
			"ttl": schema.Int64Attribute{
				Description: fmt.Sprintf("Time to live in seconds. Defaults to %d.", defaultTTL),
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(defaultTTL),
			},
			"data": schema.StringAttribute{
				Description: "The record data in zone file form, such as 192.0.2.1, \"10 mail.example.com.\" for MX, or the text of a TXT record. Write hostnames with a trailing dot.",
				Required:    true,
			},
		},
	}
}

func (r *zoneRecordResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var cfg zoneRecordModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !cfg.Name.IsNull() && !cfg.Name.IsUnknown() {
		name := cfg.Name.ValueString()
		if name == "@" || strings.HasSuffix(name, ".") {
			resp.Diagnostics.AddAttributeError(path.Root("name"), "Invalid record name",
				fmt.Sprintf("name %q must be relative to the zone without a trailing dot. Use \"\" for the zone apex.", name))
		}
	}
	if !cfg.Type.IsNull() && !cfg.Type.IsUnknown() {
		t := cfg.Type.ValueString()
		if t != strings.ToUpper(t) {
			resp.Diagnostics.AddAttributeError(path.Root("type"), "Invalid record type",
				fmt.Sprintf("type %q must be upper case, such as %q.", t, strings.ToUpper(t)))
		}
		if strings.ToUpper(t) == "SOA" {
			resp.Diagnostics.AddAttributeError(path.Root("type"), "Invalid record type",
				"DNS Kitchen manages the SOA record. It is read-only.")
		}
	}
}

func (r *zoneRecordResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *zoneRecordResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan zoneRecordModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	zone := plan.ZoneName.ValueString()
	id, err := r.client.CreateRecord(ctx, zone, recordInput(plan))
	if err != nil {
		apiError(&resp.Diagnostics, fmt.Sprintf("create %s record %q in zone %s", plan.Type.ValueString(), plan.Name.ValueString(), zone), err)
		return
	}
	plan.ID = types.StringValue(id)
	plan.QualifiedName = types.StringValue(qualifiedName(plan.Name.ValueString(), zone))
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *zoneRecordResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state zoneRecordModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	zone := state.ZoneName.ValueString()
	records, err := r.client.ListRecords(ctx, zone)
	if err != nil && r.client.ZoneMissing(ctx, zone, err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		apiError(&resp.Diagnostics, "list records in zone "+zone, err)
		return
	}
	rec, ok := client.FindRecord(records, state.ID.ValueString())
	if !ok {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, mergeRecord(state, rec, zone))...)
}

func (r *zoneRecordResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state zoneRecordModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	zone := plan.ZoneName.ValueString()
	newID, err := r.client.UpdateRecord(ctx, zone, state.ID.ValueString(), recordInput(plan))
	if err != nil {
		apiError(&resp.Diagnostics, fmt.Sprintf("update record %s in zone %s", state.ID.ValueString(), zone), err)
		return
	}
	plan.ID = types.StringValue(newID)
	plan.QualifiedName = types.StringValue(qualifiedName(plan.Name.ValueString(), zone))
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *zoneRecordResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state zoneRecordModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	zone := state.ZoneName.ValueString()
	err := r.client.DeleteRecord(ctx, zone, state.ID.ValueString())
	if err != nil && !r.client.ZoneMissing(ctx, zone, err) {
		apiError(&resp.Diagnostics, fmt.Sprintf("delete record %s in zone %s", state.ID.ValueString(), zone), err)
	}
}

// ImportState accepts "<zone>/<record id>", such as example.com/6cc44df4c5d02ea9.
func (r *zoneRecordResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	i := strings.LastIndex(req.ID, "/")
	if i <= 0 || i == len(req.ID)-1 {
		resp.Diagnostics.AddError("Invalid import ID",
			fmt.Sprintf("Got %q. Use <zone>/<record id>, such as example.com/6cc44df4c5d02ea9.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("zone_name"), req.ID[:i])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID[i+1:])...)
}

func recordInput(m zoneRecordModel) client.RecordInput {
	return client.RecordInput{
		Name: qualifiedName(m.Name.ValueString(), m.ZoneName.ValueString()),
		TTL:  int(m.TTL.ValueInt64()),
		Type: m.Type.ValueString(),
		Data: m.Data.ValueString(),
	}
}

// mergeRecord applies API values to state. It keeps the configured spelling of
// name, type and data when the API returns an equivalent form, so a quoted TXT
// value or an "@" apex does not show up as a diff.
func mergeRecord(state zoneRecordModel, rec client.Record, zone string) zoneRecordModel {
	name := relativeName(rec.Name, zone)
	if state.Name.IsNull() || !strings.EqualFold(state.Name.ValueString(), name) {
		state.Name = types.StringValue(name)
	}
	if state.Type.IsNull() || !strings.EqualFold(state.Type.ValueString(), rec.Type) {
		state.Type = types.StringValue(strings.ToUpper(rec.Type))
	}
	if state.Data.IsNull() || !sameData(rec.Type, state.Data.ValueString(), rec.Data) {
		state.Data = types.StringValue(apiDataForState(rec))
	}
	state.TTL = types.Int64Value(int64(rec.TTL))
	state.ID = types.StringValue(rec.ID)
	state.ZoneName = types.StringValue(zone)
	state.QualifiedName = types.StringValue(qualifiedName(state.Name.ValueString(), zone))
	return state
}

// apiDataForState strips the quotes the API adds around single-string TXT data,
// so imported TXT records read the same way people write them in config.
func apiDataForState(rec client.Record) string {
	if strings.EqualFold(rec.Type, "TXT") && !strings.Contains(unquote(rec.Data), `"`) {
		return unquote(rec.Data)
	}
	return rec.Data
}
