package storage

import (
	"context"
	"fmt"
	"strings"

	"github.com/netapp/terraform-provider-netapp-ontap/internal/interfaces"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/provider/connection"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/utils"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &StorageDiskResource{}
var _ resource.ResourceWithImportState = &StorageDiskResource{}
var _ resource.ResourceWithModifyPlan = &StorageDiskResource{}

// NewStorageDiskResource is a helper function to simplify the provider implementation.
func NewStorageDiskResource() resource.Resource {
	return &StorageDiskResource{
		config: connection.ResourceOrDataSourceConfig{
			Name: "disk",
		},
	}
}

// StorageDiskResource defines the resource implementation.
type StorageDiskResource struct {
	config connection.ResourceOrDataSourceConfig
}

// StorageDiskResourceModel describes the resource data model.
type StorageDiskResourceModel struct {
	CxProfileName       types.String `tfsdk:"cx_profile_name"`
	Name                types.String `tfsdk:"name"`
	Pool                types.String `tfsdk:"pool"`
	Node                types.String `tfsdk:"node"`
	EncryptionOperation types.String `tfsdk:"encryption_operation"`
	ID                  types.String `tfsdk:"id"`
}

// Metadata returns the resource type name.
func (r *StorageDiskResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.config.Name
}

// Schema defines the schema for the resource.
func (r *StorageDiskResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "StorageDisk resource",
		Attributes: map[string]schema.Attribute{
			"cx_profile_name": schema.StringAttribute{
				MarkdownDescription: "Connection profile name.",
				Required:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Cluster-wide disk name.",
				Required:            true,
			},
			"pool": schema.StringAttribute{
				MarkdownDescription: "Pool to which disk is assigned. Requires `node` when configured.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.AlsoRequires(path.Expressions{
						path.MatchRoot("node"),
					}...),
				},
			},
			"node": schema.StringAttribute{
				MarkdownDescription: "Specifies the node that owns the disk.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"encryption_operation": schema.StringAttribute{
				MarkdownDescription: `
				Name of the operation to apply to encrypting disks.
				'rekey_data_default' changes the data authentication key (AK) to the drive-unique Manufacture Secure ID (MSID) value.
				'rekey_data_auto_id' changes the data authentication key (AK) to an AK the cluster selects automatically. Enables data-at-rest protection.
				'sanitize_disk' resets the data AK to the drive-unique MSID value and disables data-at-rest protection.
				**Note:** This resource is not idempotent when this option is set.
				`,
				Optional:  true,
				WriteOnly: true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "The name of the disk.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Configure adds the provider configured client to the resource.
func (r *StorageDiskResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	config, ok := req.ProviderData.(connection.Config)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected Config, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.config.ProviderConfig = config
}

// ModifyPlan forces an update for the action-style encryption_operation
// while keeping the write-only value out of state.
func (r *StorageDiskResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var plan *StorageDiskResourceModel
	var config *StorageDiskResourceModel
	var state *StorageDiskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if !req.State.Raw.IsNull() {
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	// Only force a diff when the user explicitly requests an encryption action.
	changed := false
	if !config.EncryptionOperation.IsNull() &&
		!config.EncryptionOperation.IsUnknown() &&
		config.EncryptionOperation.ValueString() != "" {
		if state != nil && (configuredStringChanged(config.Pool, state.Pool) ||
			configuredStringChanged(config.Node, state.Node)) {
			resp.Diagnostics.AddError(
				"Invalid Disk Update",
				"encryption_operation must be applied alone. It cannot be combined with a change to pool or node.",
			)
			return
		}

		// Keep the write-only action out of the planned state and mark a
		// computed value unknown so Terraform schedules the PATCH.
		plan.EncryptionOperation = types.StringNull()
		plan.ID = types.StringUnknown()
		changed = true
	}

	if changed {
		resp.Diagnostics.Append(resp.Plan.Set(ctx, plan)...)
	}
}

// configuredStringChanged checks if the configured string has changed from the current string.
func configuredStringChanged(configured, current types.String) bool {
	return !configured.IsNull() && !configured.IsUnknown() && !configured.Equal(current)
}

// Read refreshes the Terraform state with the latest data.
func (r *StorageDiskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data StorageDiskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	errorHandler := utils.NewErrorHandler(ctx, &resp.Diagnostics)
	client, err := connection.GetRestClient(errorHandler, r.config, data.CxProfileName)
	if err != nil {
		// error reporting done inside GetRestClient
		return
	}

	cluster, err := interfaces.GetCluster(errorHandler, *client)
	if err != nil {
		// error reporting done inside GetCluster
		return
	}
	if cluster == nil {
		errorHandler.MakeAndReportError("No cluster found", "cluster not found")
		return
	}

	restInfo, err := interfaces.GetStorageDisk(errorHandler, *client, data.Name.ValueString(), cluster.Version)
	if err != nil {
		// error reporting done inside GetStorageDisk
		return
	}

	data.Name = types.StringValue(restInfo.Name)
	if restInfo.Pool != nil {
		data.Pool = types.StringValue(*restInfo.Pool)
	} else {
		data.Pool = types.StringNull()
	}
	if restInfo.Node != nil && restInfo.Node.Name != "" {
		data.Node = types.StringValue(restInfo.Node.Name)
	} else {
		data.Node = types.StringNull()
	}
	data.ID = types.StringValue(restInfo.Name)
	data.EncryptionOperation = types.StringNull()

	tflog.Debug(ctx, fmt.Sprintf("read a storage disk resource: %#v", data))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Create is not supported for storage disks.
func (r *StorageDiskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError(
		"Create Not Supported",
		"Storage disk cannot be created. Import the resource instead.",
	)
}

// Update modifies the pool, node, or encryption configuration of a disk.
func (r *StorageDiskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config StorageDiskResourceModel
	// Read the plan and state for normal attributes.
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	// Write-only attributes are deliberately null in the plan, so read
	// encryption_operation from configuration.
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	encryptionRequested := !config.EncryptionOperation.IsNull() &&
		!config.EncryptionOperation.IsUnknown() &&
		config.EncryptionOperation.ValueString() != ""
	if encryptionRequested && (configuredStringChanged(config.Pool, state.Pool) ||
		configuredStringChanged(config.Node, state.Node)) {
		resp.Diagnostics.AddError(
			"Invalid Disk Update",
			"encryption_operation must be applied alone. It cannot be combined with a change to pool or node.",
		)
		return
	}

	errorHandler := utils.NewErrorHandler(ctx, &resp.Diagnostics)
	client, err := connection.GetRestClient(errorHandler, r.config, state.CxProfileName)
	if err != nil {
		// error reporting done inside GetRestClient
		return
	}

	cluster, err := interfaces.GetCluster(errorHandler, *client)
	if err != nil {
		// error reporting done inside GetCluster
		return
	}
	if cluster == nil {
		errorHandler.MakeAndReportError("No cluster found", "cluster not found")
		return
	}

	var body interfaces.StorageDiskResourceBodyDataModel
	var errors []string
	poolSupported := cluster.Version.Generation > 9 ||
		(cluster.Version.Generation == 9 && cluster.Version.Major >= 11)
	nodeSupported := cluster.Version.Generation > 9 ||
		(cluster.Version.Generation == 9 && cluster.Version.Major >= 8)
	poolChanged := configuredStringChanged(config.Pool, state.Pool)
	nodeChanged := configuredStringChanged(config.Node, state.Node)

	if poolChanged && !poolSupported {
		errors = append(errors, "pool requires ONTAP 9.11 or later")
	}
	if nodeChanged && !nodeSupported {
		errors = append(errors, "node requires ONTAP 9.8 or later")
	}

	if len(errors) == 0 {
		// ONTAP requires node in the PATCH body whenever pool is supplied.
		if poolChanged {
			pool := config.Pool.ValueString()
			node := config.Node.ValueString()
			body.Pool = &pool
			body.Node = &interfaces.NodeDataModel{Name: node}
		} else if nodeChanged {
			body.Node = &interfaces.NodeDataModel{Name: config.Node.ValueString()}
		}
	}

	query := client.NewQuery()
	query.Set("name", state.Name.ValueString())
	query.Add("return_records", "true")
	if encryptionRequested {
		query.Set("encryption_operation", config.EncryptionOperation.ValueString())
	}

	if len(errors) > 0 {
		errorsString := strings.Join(errors, ", ")
		tflog.Error(ctx, fmt.Sprintf("The following options have ONTAP version constraints: %#v", errorsString))
		return
	}

	err = interfaces.UpdateStorageDisk(errorHandler, *client, body, query, cluster.Version)
	if err != nil {
		// error reporting done inside UpdateStorageDisk
		return
	}

	restInfo, err := interfaces.GetStorageDisk(errorHandler, *client, state.Name.ValueString(), cluster.Version)
	if err != nil {
		// error reporting done inside GetStorageDisk
		return
	}

	plan.Name = types.StringValue(restInfo.Name)
	plan.Pool = types.StringValue(*restInfo.Pool)
	plan.Node = types.StringValue(restInfo.Node.Name)
	plan.ID = types.StringValue(restInfo.Name)
	plan.EncryptionOperation = types.StringNull()

	tflog.Debug(ctx, fmt.Sprintf("updated storage disk resource: %#v", plan))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is not supported for storage disks.
func (r *StorageDiskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddError(
		"Delete Not Supported",
		"Storage disk cannot be deleted. Remove the resource from the configuration instead.",
	)
}

// ImportState imports a disk using name,cx_profile_name.
func (r *StorageDiskResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, ",")
	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: name,cx_profile_name. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("cx_profile_name"), idParts[1])...)
}
