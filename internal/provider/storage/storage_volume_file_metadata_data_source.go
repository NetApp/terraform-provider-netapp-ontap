package storage

import (
	"context"
	"fmt"

	"github.com/netapp/terraform-provider-netapp-ontap/internal/interfaces"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/provider/connection"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/utils"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces
var _ datasource.DataSource = &StorageVolumeFileMetadataDataSource{}

// NewStorageVolumeFileMetadataDataSource is a helper function to simplify the provider implementation.
func NewStorageVolumeFileMetadataDataSource() datasource.DataSource {
	return &StorageVolumeFileMetadataDataSource{
		config: connection.ResourceOrDataSourceConfig{
			Name: "volume_file_metadata",
		},
	}
}

// StorageVolumeFileMetadataDataSource defines the data source implementation.
type StorageVolumeFileMetadataDataSource struct {
	config connection.ResourceOrDataSourceConfig
}

// StorageVolumeFileMetadataDataSourceModel describes the data source data model.
type StorageVolumeFileMetadataDataSourceModel struct {
	CxProfileName    types.String `tfsdk:"cx_profile_name"`
	SVMName          types.String `tfsdk:"svm_name"`
	Volume           types.String `tfsdk:"volume"`
	Path             types.String `tfsdk:"path"`
	Type             types.String `tfsdk:"type"`
	CreationTime     types.String `tfsdk:"creation_time"`
	ModifiedTime     types.String `tfsdk:"modified_time"`
	ChangedTime      types.String `tfsdk:"changed_time"`
	AccessedTime     types.String `tfsdk:"accessed_time"`
	UnixPermissions  types.Int64  `tfsdk:"unix_permissions"`
	OwnerID          types.Int64  `tfsdk:"owner_id"`
	GroupID          types.Int64  `tfsdk:"group_id"`
	Size             types.Int64  `tfsdk:"size"`
	HardLinksCount   types.Int64  `tfsdk:"hard_links_count"`
	InodeNumber      types.Int64  `tfsdk:"inode_number"`
	BytesUsed        types.Int64  `tfsdk:"bytes_used"`
	InodeGeneration  types.Int64  `tfsdk:"inode_generation"`
	IsVMAligned      types.Bool   `tfsdk:"is_vm_aligned"`
	IsJunction       types.Bool   `tfsdk:"is_junction"`
	IsSnapshot       types.Bool   `tfsdk:"is_snapshot"`
	FillEnabled      types.Bool   `tfsdk:"fill_enabled"`
	OverwriteEnabled types.Bool   `tfsdk:"overwrite_enabled"`
}

// Metadata returns the data source type name.
func (d *StorageVolumeFileMetadataDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.config.Name
}

// Schema defines the schema for the data source.
func (d *StorageVolumeFileMetadataDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "StorageVolumeFileMetadata data source",

		Attributes: map[string]schema.Attribute{
			"cx_profile_name": schema.StringAttribute{
				MarkdownDescription: "Connection profile name.",
				Required:            true,
			},
			"svm_name": schema.StringAttribute{
				MarkdownDescription: "The name of the SVM.",
				Required:            true,
			},
			"volume": schema.StringAttribute{
				MarkdownDescription: "The name of the volume.",
				Required:            true,
			},
			"path": schema.StringAttribute{
				MarkdownDescription: "Relative path of a file in the volume.",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Type of the file.",
				Computed:            true,
			},
			"creation_time": schema.StringAttribute{
				MarkdownDescription: "Creation time of the file in date-time format.",
				Computed:            true,
			},
			"modified_time": schema.StringAttribute{
				MarkdownDescription: "Last data modification time of the file in date-time format.",
				Computed:            true,
			},
			"changed_time": schema.StringAttribute{
				MarkdownDescription: "Last time data or attributes changed on the file in date-time format.",
				Computed:            true,
			},
			"accessed_time": schema.StringAttribute{
				MarkdownDescription: "Last access time of the file in date-time format.",
				Computed:            true,
			},
			"unix_permissions": schema.Int64Attribute{
				MarkdownDescription: "The UNIX permissions of the file.",
				Computed:            true,
			},
			"owner_id": schema.Int64Attribute{
				MarkdownDescription: "The integer ID of the file owner.",
				Computed:            true,
			},
			"group_id": schema.Int64Attribute{
				MarkdownDescription: "The integer ID of the group of the file owner.",
				Computed:            true,
			},
			"size": schema.Int64Attribute{
				MarkdownDescription: "The size of the file, in bytes.",
				Computed:            true,
			},
			"hard_links_count": schema.Int64Attribute{
				MarkdownDescription: "The number of hard links to the file.",
				Computed:            true,
			},
			"inode_number": schema.Int64Attribute{
				MarkdownDescription: "The file inode number.",
				Computed:            true,
			},
			"bytes_used": schema.Int64Attribute{
				MarkdownDescription: "The actual number of bytes used on disk by this file.",
				Computed:            true,
			},
			"inode_generation": schema.Int64Attribute{
				MarkdownDescription: "Inode generation number.",
				Computed:            true,
			},
			"is_vm_aligned": schema.BoolAttribute{
				MarkdownDescription: "Returns true if the file is vm-aligned.",
				Computed:            true,
			},
			"is_junction": schema.BoolAttribute{
				MarkdownDescription: "Returns true if the directory is a junction.",
				Computed:            true,
			},
			"is_snapshot": schema.BoolAttribute{
				MarkdownDescription: "Returns true if the directory is a snapshot.",
				Computed:            true,
			},
			"fill_enabled": schema.BoolAttribute{
				MarkdownDescription: "Returns true if the space reservation is enabled.",
				Computed:            true,
			},
			"overwrite_enabled": schema.BoolAttribute{
				MarkdownDescription: "Returns true if the space reservation for overwrites is enabled.",
				Computed:            true,
			},
		},
	}
}

// Configure adds the provider configured client to the data source.
func (d *StorageVolumeFileMetadataDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}
	config, ok := req.ProviderData.(connection.Config)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected Config, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	d.config.ProviderConfig = config
}

// Read refreshes the Terraform state with the latest data.
func (d *StorageVolumeFileMetadataDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data StorageVolumeFileMetadataDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	errorHandler := utils.NewErrorHandler(ctx, &resp.Diagnostics)
	// we need to defer setting the client until we can read the connection profile name
	client, err := connection.GetRestClient(errorHandler, d.config, data.CxProfileName)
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
		errorHandler.MakeAndReportError("Volume not found", "volume not found")
		return
	}

	restInfo, err := interfaces.GetFileMetadata(
		errorHandler,
		*client,
		volume.UUID,
		data.Path.ValueString(),
	)
	if err != nil {
		// error reporting done inside GetFileMetadata
		return
	}
	if restInfo == nil {
		errorHandler.MakeAndReportError("File not found", "file metadata not found")
		return
	}
	data.SVMName = types.StringValue(data.SVMName.ValueString())
	data.Volume = types.StringValue(volume.Name)
	data.Path = types.StringValue(restInfo.Path)
	data.Type = types.StringValue(restInfo.Type)
	data.CreationTime = types.StringValue(restInfo.CreationTime)
	data.ModifiedTime = types.StringValue(restInfo.ModifiedTime)
	data.ChangedTime = types.StringValue(restInfo.ChangedTime)
	data.AccessedTime = types.StringValue(restInfo.AccessedTime)
	data.UnixPermissions = types.Int64Value(int64(restInfo.UnixPermissions))
	data.OwnerID = types.Int64Value(int64(restInfo.OwnerID))
	data.GroupID = types.Int64Value(int64(restInfo.GroupID))
	data.Size = types.Int64Value(int64(restInfo.Size))
	data.HardLinksCount = types.Int64Value(int64(restInfo.HardLinksCount))
	data.InodeNumber = types.Int64Value(int64(restInfo.InodeNumber))
	data.BytesUsed = types.Int64Value(int64(restInfo.BytesUsed))
	data.InodeGeneration = types.Int64Value(int64(restInfo.InodeGeneration))
	data.IsVMAligned = types.BoolValue(restInfo.IsVMAligned)
	data.IsJunction = types.BoolValue(restInfo.IsJunction)
	data.IsSnapshot = types.BoolValue(restInfo.IsSnapshot)
	data.FillEnabled = types.BoolValue(restInfo.FillEnabled)
	data.OverwriteEnabled = types.BoolValue(restInfo.OverwriteEnabled)

	// Write logs using the tflog package
	// Documentation: https://terraform.io/plugin/log
	tflog.Debug(ctx, fmt.Sprintf("read a data source: %#v", data))

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
