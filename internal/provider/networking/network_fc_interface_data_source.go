package networking

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/interfaces"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/provider/connection"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/utils"
)

// Ensure provider defined types fully satisfy framework interfaces
var _ datasource.DataSource = &FCInterfaceDataSource{}

// NewFCInterfaceDataSource is a helper function to simplify the provider implementation.
func NewFCInterfaceDataSource() datasource.DataSource {
	return &FCInterfaceDataSource{
		config: connection.ResourceOrDataSourceConfig{
			Name: "network_fc_interface",
		},
	}
}

// FCInterfaceDataSource defines the data source implementation.
type FCInterfaceDataSource struct {
	config connection.ResourceOrDataSourceConfig
}

// FCInterfaceLocationDataSourceModel describes the data source model for home node and port.
type FCInterfaceLocationDataSourceModel struct {
	HomeNode types.String `tfsdk:"home_node"`
	HomePort types.String `tfsdk:"home_port"`
}

// FCInterfaceDataSourceModel describes the data source data model.
type FCInterfaceDataSourceModel struct {
	CxProfileName types.String                        `tfsdk:"cx_profile_name"`
	Name          types.String                        `tfsdk:"name"`
	SVMName       types.String                        `tfsdk:"svm_name"`
	DataProtocol  types.String                        `tfsdk:"data_protocol"`
	Location      *FCInterfaceLocationDataSourceModel `tfsdk:"location"`
	Enabled       types.Bool                          `tfsdk:"enabled"`
	Comment       types.String                        `tfsdk:"comment"`
	ID            types.String                        `tfsdk:"id"`
}

// Metadata returns the data source type name.
func (d *FCInterfaceDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.config.Name
}

// Schema defines the schema for the data source.
func (d *FCInterfaceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "FC Interface data source",

		Attributes: map[string]schema.Attribute{
			"cx_profile_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Connection profile name",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the FC interface.",
			},
			"svm_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the SVM.",
			},
			"data_protocol": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The data protocol for which the FC interface is configured.",
			},
			"location": schema.SingleNestedAttribute{
				Computed:            true,
				MarkdownDescription: "The location of the FC interface.",
				Attributes: map[string]schema.Attribute{
					"home_node": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "Home node of the FC interface.",
					},
					"home_port": schema.StringAttribute{
						Computed:            true,
						MarkdownDescription: "Home port of the FC interface.",
					},
				},
			},
			"enabled": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "The administrative state of the FC interface.",
			},
			"comment": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "A user configurable comment.",
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The UUID of the FC interface.",
			},
		},
	}
}

// Configure adds the provider configured client to the data source.
func (d *FCInterfaceDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func fcInterfaceLocation(restInfo *interfaces.FCInterfaceGetDataModelONTAP) *FCInterfaceLocationDataSourceModel {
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
	return &FCInterfaceLocationDataSourceModel{
		HomeNode: types.StringValue(homeNode),
		HomePort: types.StringValue(homePort),
	}
}

// Read refreshes the Terraform state with the latest data.
func (d *FCInterfaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data FCInterfaceDataSourceModel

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

	restInfo, err := interfaces.GetFCInterfaceByName(errorHandler, *client, data.Name.ValueString(), data.SVMName.ValueString())
	if err != nil {
		// error reporting done inside GetFCInterfaceByName
		return
	}
	if restInfo == nil {
		errorHandler.MakeAndReportError("No Interface found", fmt.Sprintf("No FC interface %s found.", data.Name.ValueString()))
		return
	}

	data.Name = types.StringValue(restInfo.Name)
	data.ID = types.StringValue(restInfo.UUID)
	if restInfo.SVM.Name != "" {
		data.SVMName = types.StringValue(restInfo.SVM.Name)
	}
	data.DataProtocol = types.StringValue(restInfo.DataProtocol)
	data.Enabled = types.BoolValue(restInfo.Enabled)
	data.Comment = types.StringValue(restInfo.Comment)
	data.Location = fcInterfaceLocation(restInfo)

	// Write logs using the tflog package
	// Documentation: https://terraform.io/plugin/log
	tflog.Debug(ctx, fmt.Sprintf("read a data source: %#v", data))

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
