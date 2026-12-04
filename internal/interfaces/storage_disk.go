package interfaces

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/mitchellh/mapstructure"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/restclient"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/utils"
)

// StorageDiskGetDataModelONTAP describes the GET record data model using go types for mapping
type StorageDiskGetDataModelONTAP struct {
	Name           string         `mapstructure:"name"`
	UID            string         `mapstructure:"uid"`
	SerialNumber   string         `mapstructure:"serial_number"`
	Pool           *string        `mapstructure:"pool"`
	Node           *NodeDataModel `mapstructure:"node"`
	Model          string         `mapstructure:"model"`
	Vendor         string         `mapstructure:"vendor"`
	PhysicalSize   *int64         `mapstructure:"physical_size"`
	UsableSize     int64          `mapstructure:"usable_size"`
	Class          string         `mapstructure:"class"`
	Type           string         `mapstructure:"type"`
	ContainerType  string         `mapstructure:"container_type"`
	State          string         `mapstructure:"state"`
	SelfEncrypting bool           `mapstructure:"self_encrypting"`
	FipsCertified  bool           `mapstructure:"fips_certified"`
}

// NodeDataModel describes the resource data model.
type NodeDataModel struct {
	Name string `mapstructure:"name,omitempty"`
}

// StorageDiskResourceBodyDataModel describes the resource body data model using go types for mapping
type StorageDiskResourceBodyDataModel struct {
	Pool *string        `mapstructure:"pool,omitempty"`
	Node *NodeDataModel `mapstructure:"node,omitempty"`
}

// StorageDisksResourceBodyDataModel describes the data source filter model for storage disks
type StorageDisksFilterModel struct {
	Name string `mapstructure:"name"`
	Pool string `mapstructure:"pool"`
	Node string `mapstructure:"node"`
}

// GetStorageDisk to get storage disk information for the given disk name
func GetStorageDisk(errorHandler *utils.ErrorHandler, r restclient.RestClient, name string, version versionModelONTAP) (*StorageDiskGetDataModelONTAP, error) {
	api := "storage/disks"

	query := r.NewQuery()
	query.Set("name", name)
	var fields = []string{
		"name",
		"uid",
		"serial_number",
		"model",
		"vendor",
		"usable_size",
		"class",
		"type",
		"container_type",
		"state",
		"self_encrypting",
		"fips_certified",
	}
	if (version.Generation == 9 && version.Major >= 8) || (version.Generation > 9) {
		fields = append(fields, "node")
	}
	if (version.Generation == 9 && version.Major >= 11) || (version.Generation > 9) {
		fields = append(fields, "pool", "physical_size")
	}
	query.Fields(fields)

	statusCode, response, err := r.GetNilOrOneRecord(api, query, nil)
	if err == nil && response == nil {
		err = fmt.Errorf("no response for GET %s", api)
	}
	if err != nil {
		return nil, errorHandler.MakeAndReportError(
			"error reading storage disk info",
			fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode),
		)
	}

	var dataONTAP StorageDiskGetDataModelONTAP
	if err := mapstructure.Decode(response, &dataONTAP); err != nil {
		return nil, errorHandler.MakeAndReportError(
			fmt.Sprintf("failed to decode response from GET %s", api),
			fmt.Sprintf("error: %s, statusCode %d, response %#v", err, statusCode, response),
		)
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read disk data source: %#v", dataONTAP))
	return &dataONTAP, nil
}

// GetStorageDisks to get the list of disks from the cluster
func GetStorageDisks(errorHandler *utils.ErrorHandler, r restclient.RestClient, filter *StorageDisksFilterModel, version versionModelONTAP) ([]StorageDiskGetDataModelONTAP, error) {
	api := "storage/disks"

	query := r.NewQuery()
	var fields = []string{
		"name",
		"uid",
		"serial_number",
		"model",
		"vendor",
		"usable_size",
		"class",
		"type",
		"container_type",
		"state",
		"self_encrypting",
		"fips_certified",
	}
	if (version.Generation == 9 && version.Major >= 8) || (version.Generation > 9) {
		fields = append(fields, "node")
	}
	if (version.Generation == 9 && version.Major >= 11) || (version.Generation > 9) {
		fields = append(fields, "pool", "physical_size")
	}
	query.Fields(fields)

	if filter != nil {
		var filterMap map[string]interface{}
		if err := mapstructure.Decode(filter, &filterMap); err != nil {
			return nil, errorHandler.MakeAndReportError(
				"error encoding storage disks filter info",
				fmt.Sprintf("error on filter %#v: %s", filter, err),
			)
		}
		query.SetValues(filterMap)
	}

	statusCode, response, err := r.GetZeroOrMoreRecords(api, query, nil)
	if err == nil && response == nil {
		err = fmt.Errorf("no response for GET %s", api)
	}
	if err != nil {
		return nil, errorHandler.MakeAndReportError(
			"error reading storage disks info",
			fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode),
		)
	}

	var dataONTAP []StorageDiskGetDataModelONTAP
	for _, info := range response {
		var record StorageDiskGetDataModelONTAP
		if err := mapstructure.Decode(info, &record); err != nil {
			return nil, errorHandler.MakeAndReportError(
				fmt.Sprintf("failed to decode response from GET %s", api),
				fmt.Sprintf("error: %s, statusCode %d, info %#v", err, statusCode, info),
			)
		}
		dataONTAP = append(dataONTAP, record)
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read disks data source: %#v", dataONTAP))
	return dataONTAP, nil
}

// REST doesn't support CREATE operation for storage disks

// REST doesn't support DELETE operation for storage disks

// UpdateStorageDisk modifies attributes of a given storage disk
func UpdateStorageDisk(errorHandler *utils.ErrorHandler, r restclient.RestClient, request StorageDiskResourceBodyDataModel, query *restclient.RestQuery, version versionModelONTAP) error {
	if version.Generation == 9 && version.Major < 7 {
		return errorHandler.MakeAndReportError(
			"error modifying storage disk info",
			"storage/disks API supported on ONTAP version 9.7 or later",
		)
	}
	api := "storage/disks"

	var body map[string]interface{}
	if err := mapstructure.Decode(request, &body); err != nil {
		return errorHandler.MakeAndReportError(
			"error encoding storage/disks body",
			fmt.Sprintf("error on encoding %s body: %s, request: %#v", api, err, request),
		)
	}

	statusCode, _, err := r.CallUpdateMethod(api, query, body)
	if err != nil {
		return errorHandler.MakeAndReportError(
			"error modifying storage disk",
			fmt.Sprintf("error on PATCH %s: %s, statusCode %d", api, err, statusCode),
		)
	}
	return nil
}
