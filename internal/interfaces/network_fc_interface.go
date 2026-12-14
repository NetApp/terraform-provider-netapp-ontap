package interfaces

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/mitchellh/mapstructure"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/restclient"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/utils"
)

const fcInterfaceAPI = "network/fc/interfaces"

var fcInterfaceFields = []string{
	"name",
	"uuid",
	"svm.name",
	"data_protocol",
	"enabled",
	"comment",
	"location",
}

// FCInterfaceGetDataModelONTAP describes the GET record data model using go types for mapping.
// https://docs.netapp.com/us-en/ontap-restapi/ontap/get-network-fc-interfaces-.html
type FCInterfaceGetDataModelONTAP struct {
	Comment      string                 `mapstructure:"comment"`
	DataProtocol string                 `mapstructure:"data_protocol"`
	Enabled      bool                   `mapstructure:"enabled"`
	Location     FCInterfaceGetLocation `mapstructure:"location"`
	Name         string                 `mapstructure:"name"`
	SVM          FCInterfaceSVM         `mapstructure:"svm"`
	UUID         string                 `mapstructure:"uuid"`
}

// FCInterfaceGetLocation describes the GET location object.
type FCInterfaceGetLocation struct {
	HomeNode FCInterfaceNamedObject `mapstructure:"home_node"`
	HomePort FCInterfacePort        `mapstructure:"home_port"`
	Node     FCInterfaceNamedObject `mapstructure:"node"`
	Port     FCInterfacePort        `mapstructure:"port"`
}

// FCInterfaceResourceBodyDataModelONTAP describes the POST/PATCH body.
// https://docs.netapp.com/us-en/ontap-restapi/ontap/post-network-fc-interfaces.html
type FCInterfaceResourceBodyDataModelONTAP struct {
	Comment      *string                  `mapstructure:"comment,omitempty"`
	DataProtocol string                   `mapstructure:"data_protocol,omitempty"`
	Enabled      *bool                    `mapstructure:"enabled,omitempty"`
	Location     *FCInterfaceLocationBody `mapstructure:"location,omitempty"`
	Name         string                   `mapstructure:"name,omitempty"`
	SVM          *FCInterfaceSVM          `mapstructure:"svm,omitempty"`
}

// FCInterfaceLocationBody is the create/update location payload.
// POST/PATCH require location.port.name and location.port.node.name.
type FCInterfaceLocationBody struct {
	Port FCInterfacePort `mapstructure:"port,omitempty"`
}

// FCInterfacePort describes an FC port by name and node.
type FCInterfacePort struct {
	Name string                 `mapstructure:"name,omitempty"`
	Node FCInterfaceNamedObject `mapstructure:"node,omitempty"`
	UUID string                 `mapstructure:"uuid,omitempty"`
}

// FCInterfaceNamedObject describes a named ONTAP object.
type FCInterfaceNamedObject struct {
	Name string `mapstructure:"name,omitempty"`
}

// FCInterfaceSVM describes the SVM for an FC interface.
type FCInterfaceSVM struct {
	Name string `mapstructure:"name,omitempty"`
	UUID string `mapstructure:"uuid,omitempty"`
}

// FCInterfaceDataSourceFilterModel describes filter model.
type FCInterfaceDataSourceFilterModel struct {
	Name         string `tfsdk:"name"`
	SVMName      string `tfsdk:"svm_name"`
	DataProtocol string `tfsdk:"data_protocol"`
}

// GetFCInterface to get fc_interface info by UUID
func GetFCInterface(errorHandler *utils.ErrorHandler, r restclient.RestClient, id string) (*FCInterfaceGetDataModelONTAP, error) {
	api := fcInterfaceAPI + "/" + id
	query := r.NewQuery()
	query.Fields(fcInterfaceFields)
	statusCode, response, err := r.GetNilOrOneRecord(api, query, nil)
	if err == nil && response == nil {
		err = fmt.Errorf("no response for GET %s", api)
	}
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error reading fc_interface info", fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode))
	}

	var dataONTAP FCInterfaceGetDataModelONTAP
	if err := mapstructure.Decode(response, &dataONTAP); err != nil {
		return nil, errorHandler.MakeAndReportError(fmt.Sprintf("failed to decode response from GET %s", api),
			fmt.Sprintf("error: %s, statusCode %d, response %#v", err, statusCode, response))
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read fc_interface: %#v", dataONTAP))
	return &dataONTAP, nil
}

// GetFCInterfaceByName to get fc_interface info by name and SVM
func GetFCInterfaceByName(errorHandler *utils.ErrorHandler, r restclient.RestClient, name string, svmName string) (*FCInterfaceGetDataModelONTAP, error) {
	api := fcInterfaceAPI
	query := r.NewQuery()
	query.Set("name", name)
	query.Set("svm.name", svmName)
	query.Fields(fcInterfaceFields)
	statusCode, response, err := r.GetNilOrOneRecord(api, query, nil)
	if err == nil && response == nil {
		err = fmt.Errorf("no response for GET %s", api)
	}
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error reading fc_interface info", fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode))
	}

	var dataONTAP FCInterfaceGetDataModelONTAP
	if err := mapstructure.Decode(response, &dataONTAP); err != nil {
		return nil, errorHandler.MakeAndReportError(fmt.Sprintf("failed to decode response from GET %s", api),
			fmt.Sprintf("error: %s, statusCode %d, response %#v", err, statusCode, response))
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read fc_interface by name: %#v", dataONTAP))
	return &dataONTAP, nil
}

// GetListFCInterfaces to get fc_interfaces info
func GetListFCInterfaces(errorHandler *utils.ErrorHandler, r restclient.RestClient, filter *FCInterfaceDataSourceFilterModel) ([]FCInterfaceGetDataModelONTAP, error) {
	api := fcInterfaceAPI
	query := r.NewQuery()
	query.Fields(fcInterfaceFields)
	if filter != nil {
		if filter.Name != "" {
			query.Set("name", filter.Name)
		}
		if filter.SVMName != "" {
			query.Set("svm.name", filter.SVMName)
		}
		if filter.DataProtocol != "" {
			query.Set("data_protocol", filter.DataProtocol)
		}
	}

	statusCode, response, err := r.GetZeroOrMoreRecords(api, query, nil)
	if err == nil && response == nil {
		err = fmt.Errorf("no response for GET %s", api)
	}
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error reading fc_interfaces info", fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode))
	}

	var dataONTAP []FCInterfaceGetDataModelONTAP
	for _, info := range response {
		var record FCInterfaceGetDataModelONTAP
		if err := mapstructure.Decode(info, &record); err != nil {
			return nil, errorHandler.MakeAndReportError(fmt.Sprintf("failed to decode response from GET %s", api),
				fmt.Sprintf("error: %s, statusCode %d, info %#v", err, statusCode, info))
		}
		dataONTAP = append(dataONTAP, record)
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read fc_interfaces data source: %#v", dataONTAP))
	return dataONTAP, nil
}

// CreateFCInterface to create fc_interface
func CreateFCInterface(errorHandler *utils.ErrorHandler, r restclient.RestClient, body FCInterfaceResourceBodyDataModelONTAP) (*FCInterfaceGetDataModelONTAP, error) {
	api := fcInterfaceAPI
	var bodyMap map[string]interface{}
	if err := mapstructure.Decode(body, &bodyMap); err != nil {
		return nil, errorHandler.MakeAndReportError("error encoding fc_interface body", fmt.Sprintf("error on encoding %s body: %s, body: %#v", api, err, body))
	}
	query := r.NewQuery()
	query.Add("return_records", "true")
	statusCode, response, err := r.CallCreateMethod(api, query, bodyMap)
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error creating fc_interface", fmt.Sprintf("error on POST %s: %s, statusCode %d", api, err, statusCode))
	}

	var dataONTAP FCInterfaceGetDataModelONTAP
	if err := mapstructure.Decode(response.Records[0], &dataONTAP); err != nil {
		return nil, errorHandler.MakeAndReportError("error decoding fc_interface info", fmt.Sprintf("error on decode network/fc/interfaces info: %s, statusCode %d, response %#v", err, statusCode, response))
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Create fc_interface: %#v", dataONTAP))
	return &dataONTAP, nil
}

// UpdateFCInterface to update fc_interface
func UpdateFCInterface(errorHandler *utils.ErrorHandler, r restclient.RestClient, body FCInterfaceResourceBodyDataModelONTAP, id string) error {
	api := fmt.Sprintf("%s/%s", fcInterfaceAPI, id)
	var bodyMap map[string]interface{}
	if err := mapstructure.Decode(body, &bodyMap); err != nil {
		return errorHandler.MakeAndReportError("error encoding fc_interface body", fmt.Sprintf("error on encoding %s body: %s, body: %#v", api, err, body))
	}
	statusCode, _, err := r.CallUpdateMethod(api, nil, bodyMap)
	if err != nil {
		return errorHandler.MakeAndReportError("error updating fc_interface", fmt.Sprintf("error on PATCH %s: %s, statusCode %d", api, err, statusCode))
	}
	return nil
}

// DeleteFCInterface to delete fc_interface
func DeleteFCInterface(errorHandler *utils.ErrorHandler, r restclient.RestClient, uuid string) error {
	api := fmt.Sprintf("%s/%s", fcInterfaceAPI, uuid)
	statusCode, _, err := r.CallDeleteMethod(api, nil, nil)
	if err != nil {
		return errorHandler.MakeAndReportError("error deleting fc_interface", fmt.Sprintf("error on DELETE %s: %s, statusCode %d", api, err, statusCode))
	}
	return nil
}
