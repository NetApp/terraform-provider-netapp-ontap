package networking

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/interfaces"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/provider/connection"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/utils"
)

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &FCInterfaceResource{}
var _ resource.ResourceWithImportState = &FCInterfaceResource{}

// NewFCInterfaceResource is a helper function to simplify the provider implementation.
func NewFCInterfaceResource() resource.Resource {
	return &FCInterfaceResource{
		config: connection.ResourceOrDataSourceConfig{
			Name: "network_fc_interface",
		},
	}
}

// FCInterfaceResource defines the resource implementation.
type FCInterfaceResource struct {
	config connection.ResourceOrDataSourceConfig
}

// FCInterfaceResourceLocation describes home node and port.
type FCInterfaceResourceLocation struct {
	HomeNode types.String `tfsdk:"home_node"`
	HomePort types.String `tfsdk:"home_port"`
}

// FCInterfaceResourceModel describes the resource data model.
type FCInterfaceResourceModel struct {
	CxProfileName types.String                 `tfsdk:"cx_profile_name"`
	Name          types.String                 `tfsdk:"name"`
	SVMName       types.String                 `tfsdk:"svm_name"`
	DataProtocol  types.String                 `tfsdk:"data_protocol"`
	Location      *FCInterfaceResourceLocation `tfsdk:"location"`
	Enabled       types.Bool                   `tfsdk:"enabled"`
	Comment       types.String                 `tfsdk:"comment"`
	ID            types.String                 `tfsdk:"id"`
}

// Metadata returns the resource type name.
func (r *FCInterfaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.config.Name
}

// Schema defines the schema for the resource.
func (r *FCInterfaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "FC Interface resource",
		Attributes: map[string]schema.Attribute{
			"cx_profile_name": schema.StringAttribute{
				MarkdownDescription: "Connection profile name",
				Required:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the FC interface.",
				Required:            true,
			},
			"svm_name": schema.StringAttribute{
				MarkdownDescription: "The name of the SVM in which to create the FC interface.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"data_protocol": schema.StringAttribute{
				MarkdownDescription: "The data protocol for which the FC interface is configured. Valid values: `fcp`, `fc_nvme`.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("fcp", "fc_nvme"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"location": schema.SingleNestedAttribute{
				MarkdownDescription: "The location of the FC interface. An FC port is identified by a combination of its cluster node name and port name.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"home_node": schema.StringAttribute{
						MarkdownDescription: "Home node of the FC interface.",
						Optional:            true,
						Computed:            true,
					},
					"home_port": schema.StringAttribute{
						MarkdownDescription: "Home port of the FC interface.",
						Optional:            true,
						Computed:            true,
					},
				},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "The administrative state of the FC interface. Defaults to true.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"comment": schema.StringAttribute{
				MarkdownDescription: "A user configurable comment. To clear a prior comment, set the property to an empty string.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "The UUID of the FC interface.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Configure adds the provider configured client to the resource.
func (r *FCInterfaceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	config, ok := req.ProviderData.(connection.Config)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected Config, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
	}
	r.config.ProviderConfig = config
}

func setFCInterfaceModel(data *FCInterfaceResourceModel, restInfo *interfaces.FCInterfaceGetDataModelONTAP) {
	data.Name = types.StringValue(restInfo.Name)
	data.ID = types.StringValue(restInfo.UUID)
	if restInfo.SVM.Name != "" {
		data.SVMName = types.StringValue(restInfo.SVM.Name)
	}
	data.DataProtocol = types.StringValue(restInfo.DataProtocol)
	data.Enabled = types.BoolValue(restInfo.Enabled)
	data.Comment = types.StringValue(restInfo.Comment)
	if data.Location == nil {
		data.Location = &FCInterfaceResourceLocation{}
	}
	homeNode := restInfo.Location.HomeNode.Name
	if homeNode == "" {
		homeNode = restInfo.Location.Node.Name
	}
	if homeNode == "" {
		homeNode = restInfo.Location.Port.Node.Name
	}
	homePort := restInfo.Location.HomePort.Name
	if homePort == "" {
		homePort = restInfo.Location.Port.Name
	}
	data.Location.HomeNode = types.StringValue(homeNode)
	data.Location.HomePort = types.StringValue(homePort)
}

func fcInterfaceLocationBody(location *FCInterfaceResourceLocation) *interfaces.FCInterfaceLocationBody {
	if location == nil {
		return nil
	}
	if location.HomePort.ValueString() == "" && location.HomeNode.ValueString() == "" {
		return nil
	}
	// POST/PATCH require location.port.name and location.port.node.name
	return &interfaces.FCInterfaceLocationBody{
		Port: interfaces.FCInterfacePort{
			Name: location.HomePort.ValueString(),
			Node: interfaces.FCInterfaceNamedObject{
				Name: location.HomeNode.ValueString(),
			},
		},
	}
}

// Read refreshes the Terraform state with the latest data.
func (r *FCInterfaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data FCInterfaceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	errorHandler := utils.NewErrorHandler(ctx, &resp.Diagnostics)
	client, err := connection.GetRestClient(errorHandler, r.config, data.CxProfileName)
	if err != nil {
		// error reporting done inside NewClient
		return
	}

	var restInfo *interfaces.FCInterfaceGetDataModelONTAP
	if data.ID.IsNull() || data.ID.IsUnknown() || strings.TrimSpace(data.ID.ValueString()) == "" {
		restInfo, err = interfaces.GetFCInterfaceByName(errorHandler, *client, data.Name.ValueString(), data.SVMName.ValueString())
		if err != nil {
			// error reporting done inside GetFCInterfaceByName
			return
		}
	} else {
		restInfo, err = interfaces.GetFCInterface(errorHandler, *client, data.ID.ValueString())
		if err != nil {
			// error reporting done inside GetFCInterface
			return
		}
	}
	if restInfo == nil {
		errorHandler.MakeAndReportError("No Interface found", fmt.Sprintf("No FC interface %s found.", data.Name.ValueString()))
		return
	}

	setFCInterfaceModel(&data, restInfo)
	tflog.Debug(ctx, fmt.Sprintf("read a resource: %#v", data))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Create a resource and retrieve ID
func (r *FCInterfaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *FCInterfaceResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	errorHandler := utils.NewErrorHandler(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	body := interfaces.FCInterfaceResourceBodyDataModelONTAP{
		Name:         data.Name.ValueString(),
		DataProtocol: data.DataProtocol.ValueString(),
		SVM: &interfaces.FCInterfaceSVM{
			Name: data.SVMName.ValueString(),
		},
		Location: fcInterfaceLocationBody(data.Location),
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		enabled := data.Enabled.ValueBool()
		body.Enabled = &enabled
	}
	if !data.Comment.IsNull() && !data.Comment.IsUnknown() && data.Comment.ValueString() != "" {
		comment := data.Comment.ValueString()
		body.Comment = &comment
	}

	client, err := connection.GetRestClient(errorHandler, r.config, data.CxProfileName)
	if err != nil {
		// error reporting done inside NewClient
		return
	}

	resource, err := interfaces.CreateFCInterface(errorHandler, *client, body)
	if err != nil {
		return
	}

	data.ID = types.StringValue(resource.UUID)
	restInfo, err := interfaces.GetFCInterface(errorHandler, *client, data.ID.ValueString())
	if err != nil {
		return
	}
	setFCInterfaceModel(data, restInfo)

	tflog.Trace(ctx, fmt.Sprintf("created a resource, UUID=%s", data.ID))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *FCInterfaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *FCInterfaceResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	errorHandler := utils.NewErrorHandler(ctx, &resp.Diagnostics)
	body := interfaces.FCInterfaceResourceBodyDataModelONTAP{
		Name:     data.Name.ValueString(),
		Location: fcInterfaceLocationBody(data.Location),
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		enabled := data.Enabled.ValueBool()
		body.Enabled = &enabled
	}
	if !data.Comment.IsNull() && !data.Comment.IsUnknown() {
		comment := data.Comment.ValueString()
		body.Comment = &comment
	}

	client, err := connection.GetRestClient(errorHandler, r.config, data.CxProfileName)
	if err != nil {
		// error reporting done inside NewClient
		return
	}

	err = interfaces.UpdateFCInterface(errorHandler, *client, body, data.ID.ValueString())
	if err != nil {
		return
	}

	restInfo, err := interfaces.GetFCInterface(errorHandler, *client, data.ID.ValueString())
	if err != nil {
		return
	}
	setFCInterfaceModel(data, restInfo)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *FCInterfaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *FCInterfaceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	errorHandler := utils.NewErrorHandler(ctx, &resp.Diagnostics)
	client, err := connection.GetRestClient(errorHandler, r.config, data.CxProfileName)
	if err != nil {
		// error reporting done inside NewClient
		return
	}

	if data.ID.IsNull() || data.ID.IsUnknown() || strings.TrimSpace(data.ID.ValueString()) == "" {
		errorHandler.MakeAndReportError("UUID is null", "fc_interface ID is null")
		return
	}

	err = interfaces.DeleteFCInterface(errorHandler, *client, data.ID.ValueString())
	if err != nil {
		return
	}
}

// ImportState imports a resource using ID from terraform import command by calling the Read method.
func (r *FCInterfaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Debug(ctx, fmt.Sprintf("import req a network fc interface resource: %#v", req))
	idParts := strings.Split(req.ID, ",")
	if len(idParts) != 3 || idParts[0] == "" || idParts[1] == "" || idParts[2] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: name,svm_name,cx_profile_name. Got: %q", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("svm_name"), idParts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("cx_profile_name"), idParts[2])...)
}
