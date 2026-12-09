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
var _ datasource.DataSource = &StorageDisksDataSource{}

// NewStorageDisksDataSource is a helper function to simplify the provider implementation.
func NewStorageDisksDataSource() datasource.DataSource {
	return &StorageDisksDataSource{
		config: connection.ResourceOrDataSourceConfig{
			Name: "disks",
		},
	}
}

// StorageDisksDataSource defines the data source implementation.
type StorageDisksDataSource struct {
	config connection.ResourceOrDataSourceConfig
}

// StorageDisksDataSourceModel describes the data source data model.
type StorageDisksDataSourceModel struct {
	CxProfileName types.String                      `tfsdk:"cx_profile_name"`
	StorageDisks  []StorageDiskDataSourceModel      `tfsdk:"storage_disks"`
	Filter        *StorageDiskDataSourceFilterModel `tfsdk:"filter"`
}

// Metadata returns the data source type name.
func (d *StorageDisksDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.config.Name
}

// Schema defines the schema for the data source.
func (d *StorageDisksDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "StorageDisks data source",

		Attributes: map[string]schema.Attribute{
			"cx_profile_name": schema.StringAttribute{
				MarkdownDescription: "Connection profile name",
				Required:            true,
			},
			"filter": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"name": schema.StringAttribute{
						MarkdownDescription: "The name of the S3 service.",
						Optional:            true,
					},
					"pool": schema.StringAttribute{
						MarkdownDescription: "The name of the pool",
						Optional:            true,
					},
					"node": schema.StringAttribute{
						MarkdownDescription: "The name of the node",
						Optional:            true,
					},
				},
				Optional: true,
			},
			"storage_disks": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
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
				},
				Computed:            true,
				MarkdownDescription: "",
			},
		},
	}
}

// Configure adds the provider configured client to the data source.
func (d *StorageDisksDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *StorageDisksDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data StorageDisksDataSourceModel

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

	var filter *interfaces.StorageDisksFilterModel
	if data.Filter != nil {
		filter = &interfaces.StorageDisksFilterModel{
			Name: data.Filter.Name.ValueString(),
			Pool: data.Filter.Pool.ValueString(),
			Node: data.Filter.Node.ValueString(),
		}
	}
	restInfo, err := interfaces.GetStorageDisks(errorHandler, *client, filter, cluster.Version)
	if err != nil {
		// error reporting done inside GetStorageDisks
		return
	}

	data.StorageDisks = make([]StorageDiskDataSourceModel, len(restInfo))
	for index, record := range restInfo {
		pool := types.StringNull()
		node := types.StringNull()
		physicalSize := types.Int64Null()
		if record.Pool != nil {
			pool = types.StringValue(*record.Pool)
		}
		if record.Node != nil && record.Node.Name != "" {
			node = types.StringValue(record.Node.Name)
		}
		if record.PhysicalSize != nil {
			physicalSize = types.Int64Value(*record.PhysicalSize)
		}
		data.StorageDisks[index] = StorageDiskDataSourceModel{
			CxProfileName: types.String(data.CxProfileName),
			Name:          types.StringValue(record.Name),
			UID:           types.StringValue(record.UID),
			SerialNumber:  types.StringValue(record.SerialNumber),
			Pool:          pool,
			Node:          node,
			Model:         types.StringValue(record.Model),
			Vendor:        types.StringValue(record.Vendor),
			PhysicalSize:  physicalSize,
			UsableSize:    types.Int64Value(record.UsableSize),
			Class:         types.StringValue(record.Class),
			Type:          types.StringValue(record.Type),
			ContainerType: types.StringValue(record.ContainerType),
			State:         types.StringValue(record.State),
			SelfEncrypting: types.BoolValue(record.SelfEncrypting),
			FipsCertified:  types.BoolValue(record.FipsCertified),
		}
	}

	// Write logs using the tflog package
	// Documentation: https://terraform.io/plugin/log
	tflog.Debug(ctx, fmt.Sprintf("read a data source: %#v", data))

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
