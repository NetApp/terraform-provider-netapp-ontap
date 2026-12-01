package interfaces

import (
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/mitchellh/mapstructure"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/restclient"
	"github.com/netapp/terraform-provider-netapp-ontap/internal/utils"
)

// StorageVolumeFileMetadataGetDataModelONTAP describes the GET record data model using go types for mapping
type StorageVolumeFileMetadataGetDataModelONTAP struct {
	Path             string `mapstructure:"path"`
	Type             string `mapstructure:"type"`
	CreationTime     string `mapstructure:"creation_time"`
	ModifiedTime     string `mapstructure:"modified_time"`
	ChangedTime      string `mapstructure:"changed_time"`
	AccessedTime     string `mapstructure:"accessed_time"`
	UnixPermissions  int    `mapstructure:"unix_permissions"`
	OwnerID          int    `mapstructure:"owner_id"`
	GroupID          int    `mapstructure:"group_id"`
	Size             int    `mapstructure:"size"`
	HardLinksCount   int    `mapstructure:"hard_links_count"`
	InodeNumber      int    `mapstructure:"inode_number"`
	BytesUsed        int    `mapstructure:"bytes_used"`
	InodeGeneration  int    `mapstructure:"inode_generation"`
	IsVMAligned      bool   `mapstructure:"is_vm_aligned"`
	IsJunction       bool   `mapstructure:"is_junction"`
	IsSnapshot       bool   `mapstructure:"is_snapshot"`
	FillEnabled      bool   `mapstructure:"fill_enabled"`
	OverwriteEnabled bool   `mapstructure:"overwrite_enabled"`
}

// VolumeDataModel describes the volume data model using go types for mapping
type VolumeDataModel struct {
	UUID string `mapstructure:"uuid,omitempty"`
}

// StorageVolumeFileCloneResourceBodyDataModel describes the resource body data model using go types for mapping
type StorageVolumeFileCloneResourceBodyDataModel struct {
	Volume          VolumeDataModel `mapstructure:"volume"`
	SourcePath      string          `mapstructure:"source_path"`
	DestinationPath string          `mapstructure:"destination_path"`
	IsBackup        *bool           `mapstructure:"is_backup,omitempty"`
	Autodelete      *bool           `mapstructure:"autodelete,omitempty"`
}

// GetFileMetadata to get file metadata for given volume and destination path
func GetFileMetadata(errorHandler *utils.ErrorHandler, r restclient.RestClient, uuid string, path string) (*StorageVolumeFileMetadataGetDataModelONTAP, error) {
	api := "storage/volumes/" + uuid + "/files/" + url.PathEscape(path)
	query := r.NewQuery()
	query.Set("return_metadata", "true")
	statusCode, response, err := r.GetNilOrOneRecord(api, query, nil)
	if err != nil {
		return nil, errorHandler.MakeAndReportError(
			"error reading file metadata for given volume and destination path",
			fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode),
		)
	}
	if response == nil {
		return nil, nil
	}

	var dataONTAP StorageVolumeFileMetadataGetDataModelONTAP
	if err := mapstructure.Decode(response, &dataONTAP); err != nil {
		return nil, errorHandler.MakeAndReportError(
			fmt.Sprintf("failed to decode response from GET %s", api),
			fmt.Sprintf("error: %s, statusCode %d, response %#v", err, statusCode, response),
		)
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read file metadata for given volume and destination path: %#v", dataONTAP))
	return &dataONTAP, nil
}

// CreateFileClone creates a clone of a volume file.
func CreateFileClone(errorHandler *utils.ErrorHandler, r restclient.RestClient, request StorageVolumeFileCloneResourceBodyDataModel) error {
	api := "storage/file/clone"

	var body map[string]interface{}
	if err := mapstructure.Decode(request, &body); err != nil {
		return errorHandler.MakeAndReportError(
			"error encoding storage/file/clone body",
			fmt.Sprintf("error on encoding %s body: %s, request: %#v", api, err, request),
		)
	}

	statusCode, _, err := r.CallCreateMethod(api, nil, body)
	if err != nil {
		return errorHandler.MakeAndReportError(
			"error creating file clone",
			fmt.Sprintf("error on POST %s: %s, statusCode %d", api, err, statusCode),
		)
	}
	return nil
}

// Update operation not supported for storage/file/clone

// Utilizing DeleteVolumesFiles defined in storage_volume_file.go
