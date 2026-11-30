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
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &StorageVolumeFileCloneResource{}
var _ resource.ResourceWithImportState = &StorageVolumeFileCloneResource{}
var _ resource.ResourceWithModifyPlan = &StorageVolumeFileCloneResource{}

// NewStorageVolumeFileCloneResource is a helper function to simplify the provider implementation.
func NewStorageVolumeFileCloneResource() resource.Resource {
	return &StorageVolumeFileCloneResource{
		config: connection.ResourceOrDataSourceConfig{
			Name: "volume_file_clone",
		},
	}
}

// StorageVolumeFileCloneResource defines the resource implementation.
type StorageVolumeFileCloneResource struct {
	config connection.ResourceOrDataSourceConfig
}

// StorageVolumeFileCloneResourceModel describes the resource data model.
type StorageVolumeFileCloneResourceModel struct {
	CxProfileName   types.String `tfsdk:"cx_profile_name"`
	SVMName         types.String `tfsdk:"svm_name"`
	Volume          types.String `tfsdk:"volume"`
	SourcePath      types.String `tfsdk:"source_path"`
	DestinationPath types.String `tfsdk:"destination_path"`
	IsBackup        types.Bool   `tfsdk:"is_backup"`
	Autodelete      types.Bool   `tfsdk:"autodelete"`
	ID              types.String `tfsdk:"id"`
}

// Metadata returns the resource type name.
func (r *StorageVolumeFileCloneResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.config.Name
}

// Schema defines the schema for the resource.
func (r *StorageVolumeFileCloneResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Creates a clone of a file in an ONTAP volume.",
		Attributes: map[string]schema.Attribute{
			"cx_profile_name": schema.StringAttribute{
				MarkdownDescription: "Connection profile name.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"svm_name": schema.StringAttribute{
				MarkdownDescription: "Name of the SVM containing the volume.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"volume": schema.StringAttribute{
				MarkdownDescription: "Name of the volume containing the source and destination files.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"source_path": schema.StringAttribute{
				MarkdownDescription: "Source file path relative to the volume.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"destination_path": schema.StringAttribute{
				MarkdownDescription: "Clone file path relative to the volume.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"is_backup": schema.BoolAttribute{
				MarkdownDescription: `
				Whether the cloned file is marked as a backup.
				Requires ONTAP 9.8 or later.
				`,
				Optional:            true,
				WriteOnly:           true,
			},
			"autodelete": schema.BoolAttribute{
				MarkdownDescription: "Whether ONTAP may delete the cloned file when the volume is full.",
				Optional:            true,
				WriteOnly:           true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Destination file path.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// ModifyPlan keeps POST-only attributes available during creation, but ignores
// them after the clone exists because ONTAP cannot return or update them.
func (r *StorageVolumeFileCloneResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// A destroy plan has no planned state to modify.
	if req.Plan.Raw.IsNull() {
		return
	}

	// Terraform can provide an empty, non-null state object during creation.
	// Use the resource ID, rather than only Raw.IsNull, to detect an existing clone.
	if req.State.Raw.IsNull() {
		return
	}

	var state StorageVolumeFileCloneResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state.ID.IsNull() || state.ID.IsUnknown() || state.ID.ValueString() == "" {
		// Preserve configured values for Create, where they are sent in the POST.
		return
	}

	var plan StorageVolumeFileCloneResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// These write-only values cannot be refreshed by GET and are not supported
	// by an update API. Keep them out of plans for an existing clone.
	plan.IsBackup = types.BoolNull()
	plan.Autodelete = types.BoolNull()
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

// Configure adds the provider configured client to the resource.
func (r *StorageVolumeFileCloneResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// Read refreshes the Terraform state using the volume-file GET API.
func (r *StorageVolumeFileCloneResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data StorageVolumeFileCloneResourceModel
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

	volume, err := interfaces.GetStorageVolumeByName(
		errorHandler,
		*client,
		data.Volume.ValueString(),
		data.SVMName.ValueString(),
	)
	if err != nil {
		// error reporting done inside GetStorageVolumeByName
		return
	}
	if volume == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	restInfo, err := interfaces.GetFileMetadata(
		errorHandler,
		*client,
		volume.UUID,
		data.DestinationPath.ValueString(),
	)
	if err != nil {
		// error reporting done inside GetFileMetadata
		return
	}
	// The clone file removed outside Terraform
	if restInfo == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	data.ID = types.StringValue(restInfo.Path)
	tflog.Debug(ctx, fmt.Sprintf("read volume file clone resource: %#v", data))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Create creates a file clone and stores its destination path as the Terraform ID.
func (r *StorageVolumeFileCloneResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data StorageVolumeFileCloneResourceModel
	var config StorageVolumeFileCloneResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	// Write-only values are sourced from configuration because they are not
	// guaranteed to remain in the planned state.
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	errorHandler := utils.NewErrorHandler(ctx, &resp.Diagnostics)
	client, err := connection.GetRestClient(errorHandler, r.config, data.CxProfileName)
	if err != nil {
		// error reporting done inside NewClient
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

	var errors []string

	volume, err := interfaces.GetStorageVolumeByName(
		errorHandler,
		*client,
		data.Volume.ValueString(),
		data.SVMName.ValueString(),
	)
	if err != nil {
		// error reporting done inside GetStorageVolumeByName
		return
	}
	if volume == nil {
		errorHandler.MakeAndReportError(
			"No volume found",
			fmt.Sprintf("volume %q was not found in SVM %q", data.Volume.ValueString(), data.SVMName.ValueString()),
		)
		return
	}

	request := interfaces.StorageVolumeFileCloneResourceBodyDataModel{
		Volume: interfaces.VolumeDataModel{
			UUID: volume.UUID,
		},
		SourcePath:      data.SourcePath.ValueString(),
		DestinationPath: data.DestinationPath.ValueString(),
	}
	if !config.IsBackup.IsNull() && !config.IsBackup.IsUnknown() {
		if (cluster.Version.Generation == 9 && cluster.Version.Major >= 8) || cluster.Version.Generation > 9 {
			value := config.IsBackup.ValueBool()
			request.IsBackup = &value
		} else {
			errors = append(errors, "is_backup requires ONTAP 9.8 or later")
		}
	}
	if !config.Autodelete.IsNull() && !config.Autodelete.IsUnknown() {
		value := config.Autodelete.ValueBool()
		request.Autodelete = &value
	}

	if len(errors) > 0 {
		errorsString := strings.Join(errors, ", ")
		tflog.Error(ctx, fmt.Sprintf("The following options have ONTAP version constraints: %#v", errorsString))
		return
	}

	if err := interfaces.CreateFileClone(errorHandler, *client, request); err != nil {
		// error reporting done inside CreateFileClone
		return
	}

	data.ID = types.StringValue(data.DestinationPath.ValueString())
	// Write-only POST parameters must not be persisted in Terraform state.
	data.IsBackup = types.BoolNull()
	data.Autodelete = types.BoolNull()
	tflog.Trace(ctx, fmt.Sprintf("created file clone %q", data.ID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update is not called because every configurable attribute requires replacement.
func (r *StorageVolumeFileCloneResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError(
		"Update Not Supported",
		"File clones cannot be updated. Change the configuration to replace the resource.",
	)
}

// Delete deletes the destination file using the volume-file DELETE API.
func (r *StorageVolumeFileCloneResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data StorageVolumeFileCloneResourceModel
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

	volume, err := interfaces.GetStorageVolumeByName(
		errorHandler,
		*client,
		data.Volume.ValueString(),
		data.SVMName.ValueString(),
	)
	if err != nil {
		// error reporting done inside GetStorageVolumeByName
		return
	}
	if volume == nil {
		// The parent volume and its clone file no longer exist.
		return
	}

	destinationPath := data.ID.ValueString()
	if data.ID.IsNull() || data.ID.IsUnknown() || destinationPath == "" {
		destinationPath = data.DestinationPath.ValueString()
	}
	if err := interfaces.DeleteVolumesFiles(
		errorHandler,
		*client,
		destinationPath,
		volume.UUID,
	); err != nil {
		// error reporting done inside DeleteVolumesFiles
		return
	}
}

// ImportState imports a resource using ID from terraform import command by calling the Read method.
// The source_path cannot be recovered from ONTAP's file GET API and must be added
// to configuration after import.
func (r *StorageVolumeFileCloneResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, ",")
	if len(idParts) != 4 || strings.TrimSpace(idParts[0]) == "" ||
		strings.TrimSpace(idParts[1]) == "" || strings.TrimSpace(idParts[2]) == "" ||
		strings.TrimSpace(idParts[3]) == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: volume,svm_name,destination_path,cx_profile_name. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("destination_path"), strings.TrimSpace(idParts[0]))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("volume"), strings.TrimSpace(idParts[1]))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("svm_name"), strings.TrimSpace(idParts[2]))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("cx_profile_name"), strings.TrimSpace(idParts[3]))...)
}
