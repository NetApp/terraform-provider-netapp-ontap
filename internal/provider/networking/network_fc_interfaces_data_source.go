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
var _ datasource.DataSource = &FCInterfacesDataSource{}

// NewFCInterfacesDataSource is a helper function to simplify the provider implementation.
func NewFCInterfacesDataSource() datasource.DataSource {
	return &FCInterfacesDataSource{
		config: connection.ResourceOrDataSourceConfig{
			Name: "network_fc_interfaces",
		},
	}
}

// FCInterfacesDataSource defines the data source implementation.
type FCInterfacesDataSource struct {
	config connection.ResourceOrDataSourceConfig
}

// FCInterfacesDataSourceModel describes the data source data model.
type FCInterfacesDataSourceModel struct {
	CxProfileName types.String                      `tfsdk:"cx_profile_name"`
	FCInterfaces  []FCInterfaceDataSourceModel      `tfsdk:"fc_interfaces"`
	Filter        *FCInterfaceDataSourceFilterModel `tfsdk:"filter"`
}

// FCInterfaceDataSourceFilterModel describes the data source data model for queries.
type FCInterfaceDataSourceFilterModel struct {
	Name         types.String `tfsdk:"name"`
	SVMName      types.String `tfsdk:"svm_name"`
	DataProtocol types.String `tfsdk:"data_protocol"`
}

// Metadata returns the data source type name.
func (d *FCInterfacesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.config.Name
}

// Schema defines the schema for the data source.
func (d *FCInterfacesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "FC Interfaces data source",

		Attributes: map[string]schema.Attribute{
			"cx_profile_name": schema.StringAttribute{
				MarkdownDescription: "Connection profile name",
				Required:            true,
			},
			"filter": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"name": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "The name of the FC interface.",
					},
					"svm_name": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "The name of the SVM.",
					},
					"data_protocol": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "The data protocol for which the FC interface is configured.",
					},
				},
				Optional: true,
			},
			"fc_interfaces": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"cx_profile_name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Connection profile name",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The name of the FC interface.",
						},
						"svm_name": schema.StringAttribute{
							Computed:            true,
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
				},
				Computed:            true,
				MarkdownDescription: "",
			},
		},
	}
}

// Configure adds the provider configured client to the data source.
func (d *FCInterfacesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *FCInterfacesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data FCInterfacesDataSourceModel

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

	var filter *interfaces.FCInterfaceDataSourceFilterModel
	if data.Filter != nil {
		filter = &interfaces.FCInterfaceDataSourceFilterModel{
			Name:         data.Filter.Name.ValueString(),
			SVMName:      data.Filter.SVMName.ValueString(),
			DataProtocol: data.Filter.DataProtocol.ValueString(),
		}
	}

	restInfo, err := interfaces.GetListFCInterfaces(errorHandler, *client, filter)
	if err != nil {
		// error reporting done inside GetListFCInterfaces
		return
	}

	data.FCInterfaces = make([]FCInterfaceDataSourceModel, len(restInfo))
	for index, record := range restInfo {
		rec := record
		data.FCInterfaces[index] = FCInterfaceDataSourceModel{
			CxProfileName: data.CxProfileName,
			Name:          types.StringValue(rec.Name),
			SVMName:       types.StringValue(rec.SVM.Name),
			DataProtocol:  types.StringValue(rec.DataProtocol),
			Location:      fcInterfaceLocation(&rec),
			Enabled:       types.BoolValue(rec.Enabled),
			Comment:       types.StringValue(rec.Comment),
			ID:            types.StringValue(rec.UUID),
		}
	}

	// Write logs using the tflog package
	// Documentation: https://terraform.io/plugin/log
	tflog.Debug(ctx, fmt.Sprintf("read a data source: %#v", data))

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
