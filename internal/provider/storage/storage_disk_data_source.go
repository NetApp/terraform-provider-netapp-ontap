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
var _ datasource.DataSource = &StorageDiskDataSource{}

// NewStorageDiskDataSource is a helper function to simplify the provider implementation.
func NewStorageDiskDataSource() datasource.DataSource {
	return &StorageDiskDataSource{
		config: connection.ResourceOrDataSourceConfig{
			Name: "disk",
		},
	}
}

// StorageDiskDataSource defines the data source implementation.
type StorageDiskDataSource struct {
	config connection.ResourceOrDataSourceConfig
}

// StorageDiskDataSourceModel describes the data source data model.
type StorageDiskDataSourceModel struct {
	CxProfileName  types.String `tfsdk:"cx_profile_name"`
	Name           types.String `tfsdk:"name"`
	UID            types.String `tfsdk:"uid"`
	SerialNumber   types.String `tfsdk:"serial_number"`
	Pool           types.String `tfsdk:"pool"`
	Node           types.String `tfsdk:"node"`
	Model          types.String `tfsdk:"model"`
	Vendor         types.String `tfsdk:"vendor"`
	PhysicalSize   types.Int64  `tfsdk:"physical_size"`
	UsableSize     types.Int64  `tfsdk:"usable_size"`
	Class          types.String `tfsdk:"class"`
	Type           types.String `tfsdk:"type"`
	ContainerType  types.String `tfsdk:"container_type"`
	State          types.String `tfsdk:"state"`
	SelfEncrypting types.Bool   `tfsdk:"self_encrypting"`
	FipsCertified  types.Bool   `tfsdk:"fips_certified"`
}

// StorageDiskDataSourceFilterModel describes the data source data model for queries.
type StorageDiskDataSourceFilterModel struct {
	Name types.String `tfsdk:"name"`
	Pool types.String `tfsdk:"pool"`
	Node types.String `tfsdk:"node"`
}

// Metadata returns the data source type name.
func (d *StorageDiskDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.config.Name
}

// Schema defines the schema for the data source.
func (d *StorageDiskDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "StorageDisk data source",

		Attributes: map[string]schema.Attribute{
			"cx_profile_name": schema.StringAttribute{
				MarkdownDescription: "Connection profile name",
				Required:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Cluster-wide disk name.",
				Required:            true,
			},
			"uid": schema.StringAttribute{
				MarkdownDescription: "The unique identifier of the disk.",
				Computed:            true,
			},
			"serial_number": schema.StringAttribute{
				MarkdownDescription: "The serial number of the disk.",
				Computed:            true,
			},
			"pool": schema.StringAttribute{
				MarkdownDescription: "Pool to which disk is assigned.",
				Computed:            true,
			},
			"node": schema.StringAttribute{
				MarkdownDescription: "The node that owns the disk.",
				Computed:            true,
			},
			"model": schema.StringAttribute{
				MarkdownDescription: "The model of the disk.",
				Computed:            true,
			},
			"vendor": schema.StringAttribute{
				MarkdownDescription: "The vendor of the disk.",
				Computed:            true,
			},
			"physical_size": schema.Int64Attribute{
				MarkdownDescription: "Physical size, in bytes.",
				Computed:            true,
			},
			"usable_size": schema.Int64Attribute{
				MarkdownDescription: "Usable size, in bytes.",
				Computed:            true,
			},
			"class": schema.StringAttribute{
				MarkdownDescription: "Disk class.",
				Computed:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Disk interface type.",
				Computed:            true,
			},
			"container_type": schema.StringAttribute{
				MarkdownDescription: "Type of overlying disk container.",
				Computed:            true,
			},
			"state": schema.StringAttribute{
				MarkdownDescription: "The state of the disk.",
				Computed:            true,
			},
			"self_encrypting": schema.BoolAttribute{
				MarkdownDescription: "Indicates whether the disk is self-encrypting.",
				Computed:            true,
			},
			"fips_certified": schema.BoolAttribute{
				MarkdownDescription: "Indicates whether the disk is FIPS certified.",
				Computed:            true,
			},
		},
	}
}

// Configure adds the provider configured client to the data source.
func (d *StorageDiskDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
	}
	d.config.ProviderConfig = config
}

// Read refreshes the Terraform state with the latest data.
func (d *StorageDiskDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data StorageDiskDataSourceModel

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
	if restInfo == nil {
		errorHandler.MakeAndReportError("No storage disk found", "storage disk not found")
		return
	}
	data.Name = types.StringValue(restInfo.Name)
	data.UID = types.StringValue(restInfo.UID)
	data.SerialNumber = types.StringValue(restInfo.SerialNumber)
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
	data.Model = types.StringValue(restInfo.Model)
	data.Vendor = types.StringValue(restInfo.Vendor)
	if restInfo.PhysicalSize != nil {
		data.PhysicalSize = types.Int64Value(*restInfo.PhysicalSize)
	} else {
		data.PhysicalSize = types.Int64Null()
	}
	data.UsableSize = types.Int64Value(restInfo.UsableSize)
	data.Class = types.StringValue(restInfo.Class)
	data.Type = types.StringValue(restInfo.Type)
	data.ContainerType = types.StringValue(restInfo.ContainerType)
	data.State = types.StringValue(restInfo.State)
	data.SelfEncrypting = types.BoolValue(restInfo.SelfEncrypting)
	data.FipsCertified = types.BoolValue(restInfo.FipsCertified)

	// Write logs using the tflog package
	// Documentation: https://terraform.io/plugin/log
	tflog.Debug(ctx, fmt.Sprintf("read a data source: %#v", data))

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
