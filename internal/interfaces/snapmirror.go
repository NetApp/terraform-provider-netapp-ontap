package interfaces

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/mitchellh/mapstructure"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/restclient"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/utils"
)

// SnapmirrorGetDataModelONTAP defines the resource get data model
type SnapmirrorGetDataModelONTAP struct {
	Healthy          bool             `mapstructure:"healthy"`
	State            string           `mapstructure:"state"`
	UUID             string           `mapstructure:"uuid"`
	Source           EndPoint         `mapstructure:"source"`
	Destination      EndPoint         `mapstructure:"destination"`
	Policy           PolicySnapmirror `mapstructure:"policy"`
	TransferSchedule TransferSchedule `mapstructure:"transfer_schedule"`
}

// SnapmirrorGetRawDataModelONTAP defines the resource get data model
type SnapmirrorGetRawDataModelONTAP struct {
	UUID string `mapstructure:"uuid"`
}

// SnapmirrorResourceBodyDataModelONTAP defines the resource data model
type SnapmirrorResourceBodyDataModelONTAP struct {
	SourceEndPoint      EndPoint          `mapstructure:"source"`
	DestinationEndPoint EndPoint          `mapstructure:"destination"`
	CreateDestination   CreateDestination `mapstructure:"create_destination,omitempty"`
	Policy              PolicySnapmirror  `mapstructure:"policy,omitempty"`
	State               string            `mapstructure:"state,omitempty"`
	TransferSchedule    *TransferSchedule `mapstructure:"transfer_schedule,omitempty"`
}

// UpdateSnapmirrorResourceBodyDataModelONTAP defines the resource data model.
// TransferSchedule is the relationship schedule (ONTAP 9.11+). It is not nested under policy.
// A nil schedule omits the field. An empty schedule is sent as JSON null, which removes it.
type UpdateSnapmirrorResourceBodyDataModelONTAP struct {
	SourceEndPoint      *EndPoint         `mapstructure:"source,omitempty"`
	DestinationEndPoint *EndPoint         `mapstructure:"destination,omitempty"`
	Policy              *PolicySnapmirror `mapstructure:"policy,omitempty"`
	State               string            `mapstructure:"state,omitempty"`
	TransferSchedule    *TransferSchedule `mapstructure:"transfer_schedule,omitempty"`
}

// PolicySnapmirror describes the resource data model.
type PolicySnapmirror struct {
	Name string `mapstructure:"name,omitempty"`
	UUID string `mapstructure:"uuid,omitempty"`
}

// EndPoint defines source/destination endpoint data model.
type EndPoint struct {
	Cluster Cluster `mapstructure:"cluster,omitempty"`
	Path    string  `mapstructure:"path"`
}

type TransferSchedule struct {
	Name string `mapstructure:"name,omitempty"`
}

// CreateDestination defines CreateDestination data model.
type CreateDestination struct {
	Enabled bool `mapstructure:"enabled"`
}

// Cluster defines Cluster data model.
type Cluster struct {
	Name string `mapstructure:"name,omitempty"`
}

// SnapmirrorFilterModel Snapmirror filter model
type SnapmirrorFilterModel struct {
	DestinationPath string `mapstructure:"destination.path"`
}

// SnapmirrorDataSourceModel data model
type SnapmirrorDataSourceModel struct {
	Source           Source           `mapstructure:"source"`
	Destination      Destination      `mapstructure:"destination"`
	Healthy          bool             `mapstructure:"healthy"`
	Restore          bool             `mapstructure:"restore"`
	UUID             string           `mapstructure:"uuid"`
	State            string           `mapstructure:"state"`
	Policy           SnapmirrorPolicy `mapstructure:"policy"`
	TransferSchedule TransferSchedule `mapstructure:"transfer_schedule,omitempty"`
	GroupType        string           `mapstructure:"group_type"`
	Throttle         int              `mapstructure:"throttle"`
}

// Source data model
type Source struct {
	Cluster SnapmirrorCluster `mapstructure:"cluster"`
	Path    string            `mapstructure:"path"`
	Svm     SvmDataModelONTAP `mapstructure:"svm"`
}

// Destination data model
type Destination struct {
	Path string            `mapstructure:"path"`
	Svm  SvmDataModelONTAP `mapstructure:"svm"`
}

// SnapmirrorCluster data model
type SnapmirrorCluster struct {
	Name string `mapstructure:"name"`
	UUID string `mapstructure:"uuid"`
}

// SnapmirrorPolicy data model
type SnapmirrorPolicy struct {
	UUID string `mapstructure:"uuid"`
	Name string `mapstructure:"name"`
}

// GetSnapmirrorByID reads one SnapMirror relationship.
// includeTransferSchedule requests the relationship transfer_schedule. That field exists in ONTAP 9.11 and later.
func GetSnapmirrorByID(errorHandler *utils.ErrorHandler, r restclient.RestClient, id string, includeTransferSchedule bool) (*SnapmirrorGetDataModelONTAP, error) {
	api := "snapmirror/relationships/" + id
	query := r.NewQuery()
	fields := []string{"destination", "healthy", "policy.name", "policy.uuid", "source", "state", "uuid"}
	if includeTransferSchedule {
		fields = append(fields, "transfer_schedule")
	}
	query.Fields(fields)
	statusCode, response, err := r.GetNilOrOneRecord(api, query, nil)
	if err == nil && response == nil {
		err = fmt.Errorf("no response for GET %s", api)
	}
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error reading snapmirror info", fmt.Sprintf("error on GET %s: %s", api, err))
	}
	var rawDataONTAP SnapmirrorGetDataModelONTAP
	if err := mapstructure.Decode(response, &rawDataONTAP); err != nil {
		return nil, errorHandler.MakeAndReportError("error decoding snapmirror info", fmt.Sprintf("error on decode %s: %s, statusCode %d, response %#v", api, err, statusCode, response))
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read snapmirror source - udata: %#v", rawDataONTAP))
	return &rawDataONTAP, nil
}

// SnapmirrorScheduleName returns the schedule snapmirror show reports.
// A relationship transfer_schedule overrides the policy schedule. When it is unset, the schedule is the one on the policy.
func SnapmirrorScheduleName(errorHandler *utils.ErrorHandler, r restclient.RestClient, policyUUID, relationshipSchedule string) (string, error) {
	if relationshipSchedule != "" || policyUUID == "" {
		return relationshipSchedule, nil
	}
	api := "snapmirror/policies/" + policyUUID
	statusCode, response, err := r.GetNilOrOneRecord(api, nil, nil)
	if err == nil && response == nil {
		err = fmt.Errorf("no response for GET %s", api)
	}
	if err != nil {
		return "", errorHandler.MakeAndReportError("error reading snapmirror policy info", fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode))
	}
	scheduleMap, ok := response["transfer_schedule"].(map[string]interface{})
	if !ok {
		return "", nil
	}
	name, _ := scheduleMap["name"].(string)
	return name, nil
}

// GetSnapmirrorByDestinationPath to get snapmirror data source info by Destination Path
func GetSnapmirrorByDestinationPath(errorHandler *utils.ErrorHandler, r restclient.RestClient, destinationPath string, version *versionModelONTAP) (*SnapmirrorDataSourceModel, error) {
	api := "snapmirror/relationships"
	query := r.NewQuery()
	query.Add("destination.path", destinationPath)
	// policy.name and policy.uuid have to be requested explicitly, a bare "policy"
	// only returns the policy uuid on this endpoint.
	fields := []string{"destination", "healthy", "source", "restore", "policy.name", "policy.uuid", "state"}
	if version != nil && version.Generation == 9 && version.Major > 10 {
		fields = append(fields, "throttle", "group_type", "transfer_schedule")
	}
	query.Fields(fields)

	statusCode, response, err := r.GetNilOrOneRecord(api, query, nil)
	if err == nil && response == nil {
		err = fmt.Errorf("no response for GET %s", api)
	}
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error reading snapmirror/relationships info", fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode))
	}

	var dataONTAP SnapmirrorDataSourceModel

	if err := mapstructure.Decode(response, &dataONTAP); err != nil {
		return nil, errorHandler.MakeAndReportError(fmt.Sprintf("failed to decode response from GET %s", api),
			fmt.Sprintf("error: %s, statusCode %d, response %#v", err, statusCode, response))
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read snapmirror/relationships data source: %#v", dataONTAP))

	return &dataONTAP, nil
}

// GetSnapmirrors to get list of policies
func GetSnapmirrors(errorHandler *utils.ErrorHandler, r restclient.RestClient, filter *SnapmirrorFilterModel, version versionModelONTAP) ([]SnapmirrorDataSourceModel, error) {
	api := "snapmirror/relationships"
	query := r.NewQuery()

	fields := []string{"unhealthy_reason", "destination", "healthy", "source", "restore", "policy", "transfer", "state", "exported_snapshot", "lag_time"}
	if version.Generation == 9 && version.Major > 7 {
		fields = append(fields, "consistency_group_failover")
	}
	if version.Generation == 9 && version.Major > 10 {
		fields = append(fields, "identity_preservation", "throttle", "transfer_schedule", "group_type", "last_transfer_type")
	}
	if version.Generation == 9 && version.Major > 12 {
		fields = append(fields, "total_transfer_duration", "last_transfer_network_compression_ratio", "total_transfer_bytes", "svmdr_volumes")
	}
	query.Fields(fields)
	if filter != nil {
		var filterMap map[string]interface{}
		if err := mapstructure.Decode(filter, &filterMap); err != nil {
			return nil, errorHandler.MakeAndReportError("error encoding snapmirror/relationships filter info", fmt.Sprintf("error on filter %#v: %s", filter, err))
		}
		query.SetValues(filterMap)
	}
	statusCode, response, err := r.GetZeroOrMoreRecords(api, query, nil)
	if err == nil && response == nil {
		err = fmt.Errorf("no response for GET %s", api)
	}
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error reading snapmirror/relationships info", fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode))
	}

	var dataONTAP []SnapmirrorDataSourceModel
	for _, info := range response {
		var record SnapmirrorDataSourceModel
		if err := mapstructure.Decode(info, &record); err != nil {
			return nil, errorHandler.MakeAndReportError(fmt.Sprintf("failed to decode response from GET %s", api),
				fmt.Sprintf("error: %s, statusCode %d, info %#v", err, statusCode, info))
		}
		dataONTAP = append(dataONTAP, record)
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read snapmirror/relationships data source: %#v", dataONTAP))
	return dataONTAP, nil
}

// CreateSnapmirror to create snapmirror
func CreateSnapmirror(errorHandler *utils.ErrorHandler, r restclient.RestClient, body SnapmirrorResourceBodyDataModelONTAP) (*SnapmirrorGetRawDataModelONTAP, error) {
	api := "snapmirror/relationships"
	bodyMap, err := encodeSnapmirrorCreateBody(body)
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error encoding snapmirror/relationships body", fmt.Sprintf("error on encoding %s body: %s, body: %#v", api, err, body))
	}
	// tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read vserver info: %#v", bodyMap))
	query := r.NewQuery()
	query.Add("return_records", "true")
	statusCode, response, err := r.CallCreateMethod(api, query, bodyMap)
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error creating snapmirror", fmt.Sprintf("error on POST %s: %s, statusCode %d", api, err, statusCode))
	}

	var rawDataONTAP SnapmirrorGetRawDataModelONTAP
	if err := mapstructure.Decode(response.Records[0], &rawDataONTAP); err != nil {
		return nil, errorHandler.MakeAndReportError("error decoding snapmirror info", fmt.Sprintf("error on decode snapmirror info: %s, statusCode %d, response %#v", err, statusCode, response))
	}

	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Create snapmirror source - udata: %#v", rawDataONTAP))
	return &rawDataONTAP, nil
}

// InitializeSnapmirror ...
func InitializeSnapmirror(errorHandler *utils.ErrorHandler, r restclient.RestClient, id string, state string) error {
	api := "snapmirror/relationships/" + id
	body := map[string]interface{}{"state": state}
	query := r.NewQuery()
	query.Add("return_records", "true")
	statusCode, response, err := r.CallUpdateMethod(api, query, body)
	if err != nil {
		return errorHandler.MakeAndReportError("error initializing snapmirror", fmt.Sprintf("error on PATCH %s: %s, statusCode %d, response %#v", api, err, statusCode, response))
	}

	return nil
}

func encodeSnapmirrorCreateBody(data SnapmirrorResourceBodyDataModelONTAP) (map[string]interface{}, error) {
	var body map[string]interface{}
	if err := mapstructure.Decode(data, &body); err != nil {
		return nil, err
	}
	return body, nil
}

// encodeSnapmirrorUpdateBody maps the update struct. An empty transfer_schedule is JSON null.
// ONTAP removes the schedule when that value is null.
func encodeSnapmirrorUpdateBody(data UpdateSnapmirrorResourceBodyDataModelONTAP) (map[string]interface{}, error) {
	var body map[string]interface{}
	if err := mapstructure.Decode(data, &body); err != nil {
		return nil, err
	}
	encodeNullTransferSchedule(body)
	return body, nil
}

func encodeNullTransferSchedule(body map[string]interface{}) {
	if schedule, ok := body["transfer_schedule"].(map[string]interface{}); ok && len(schedule) == 0 {
		body["transfer_schedule"] = nil
	}
}

// UpdateSnapmirror updates Snapmirror
func UpdateSnapmirror(errorHandler *utils.ErrorHandler, r restclient.RestClient, data UpdateSnapmirrorResourceBodyDataModelONTAP, uuid string, force bool, quickResync bool) error {
	body, err := encodeSnapmirrorUpdateBody(data)
	if err != nil {
		return errorHandler.MakeAndReportError("error encoding snapmirror body", fmt.Sprintf("error on encoding snapmirror/relationships body: %s, body: %#v", err, data))
	}
	if quickResync {
		body["quick_resync"] = true
	}
	query := r.NewQuery()
	query.Add("return_records", "true")
	if force {
		query.Add("force", "true")
	}
	// API has no option to return records
	statusCode, _, err := r.CallUpdateMethod(fmt.Sprintf("snapmirror/relationships/%s", uuid), query, body)
	if err != nil {
		return errorHandler.MakeAndReportError("error updating snapmirror", fmt.Sprintf("error on PATCH snapmirror/relationships: %s, statusCode %d", err, statusCode))
	}
	return nil
}

// DeleteSnapmirror to delete ip_interface
func DeleteSnapmirror(errorHandler *utils.ErrorHandler, r restclient.RestClient, id string) error {
	api := "snapmirror/relationships/" + id
	statusCode, _, err := r.CallDeleteMethod(api, nil, nil)
	if err != nil {
		return errorHandler.MakeAndReportError("error deleting snapmirror/relationships", fmt.Sprintf("error on DELETE %s: %s, statusCode %d", api, err, statusCode))
	}
	return nil
}
