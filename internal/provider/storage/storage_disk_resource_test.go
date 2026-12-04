package storage_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	ntest "github.com/netapp/terraform-provider-netapp-ontap/internal/provider"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccStorageDiskResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { ntest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ntest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Creating storage disk negative test.
			{
				Config:      testAccStorageDiskResourceBasicConfig("dummy_disk"),
				ExpectError: regexp.MustCompile("Storage disk cannot be created. Import the resource instead."),
			},
			// Import and read
			{
				ResourceName:       "netapp-ontap_disk.example",
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateId:      fmt.Sprintf("%s,%s", "1.0.24", "hw-cluster"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("netapp-ontap_disk.example", "name", "1.0.24"),
					resource.TestCheckResourceAttr("netapp-ontap_disk.example", "pool", "pool0"),
					resource.TestCheckResourceAttr("netapp-ontap_disk.example", "node", "NSOL-NetApp-A70-T19U05b"),
				),
			},
			// Node and pool update could not be tested due to unavailability of spare disk.

			// // Update and read
			// // Update node and pool
			// {
			// 	Config: testAccStorageDiskResourceBasicConfig("1.0.24"),
			// 	// ExpectNonEmptyPlan: true,
			// 	Check: resource.ComposeTestCheckFunc(
			// 		resource.TestCheckResourceAttr("netapp-ontap_disk.example", "name", "1.0.24"),
			// 		resource.TestCheckResourceAttr("netapp-ontap_disk.example", "pool", "pool1"),
			// 		resource.TestCheckResourceAttr("netapp-ontap_disk.example", "node", "NSOL-NetApp-A70-T19U05a"),
			// 	),
			// },

			// Update and read
			// encrypt operation
			{
				Config: testAccStorageDiskResourceEncryptOperationConfig("1.0.24"),
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("netapp-ontap_disk.example", "name", "1.0.24"),
					resource.TestCheckResourceAttr("netapp-ontap_disk.example", "pool", "pool0"),
					resource.TestCheckResourceAttr("netapp-ontap_disk.example", "node", "NSOL-NetApp-A70-T19U05b"),
				),
			},
			// Delete operation is not supported by REST API, so it is not tested.
			// Remove the imported disk from the Terraform state without deleting it in ONTAP.
			{
				Config: testAccStorageDiskResourceRemovedConfig(),
			},
		},
	})
}

func testAccStorageDiskResourceBasicConfig(diskName string) string {
	host := os.Getenv("TF_ACC_NETAPP_HOST")
	admin := os.Getenv("TF_ACC_NETAPP_USER")
	password := os.Getenv("TF_ACC_NETAPP_PASS")
	if host == "" || admin == "" || password == "" {
		fmt.Println("TF_ACC_NETAPP_HOST, TF_ACC_NETAPP_USER, and TF_ACC_NETAPP_PASS must be set for acceptance tests")
		os.Exit(1)
	}
	return fmt.Sprintf(`
provider "netapp-ontap" {
 connection_profiles = [
	{
	  name = "hw-cluster"
	  hostname = "%s"
	  username = "%s"
	  password = "%s"
	  validate_certs = false
	},
  ]
}

resource "netapp-ontap_disk" "example" {
  # required to know which system to interface with
  cx_profile_name = "hw-cluster"
  name = "%s"
  pool = "pool1"
  node = "NSOL-NetApp-A70-T19U05a"
}`, host, admin, password, diskName)
}

func testAccStorageDiskResourceEncryptOperationConfig(diskName string) string {
	host := os.Getenv("TF_ACC_NETAPP_HOST")
	admin := os.Getenv("TF_ACC_NETAPP_USER")
	password := os.Getenv("TF_ACC_NETAPP_PASS")
	if host == "" || admin == "" || password == "" {
		fmt.Println("TF_ACC_NETAPP_HOST, TF_ACC_NETAPP_USER, and TF_ACC_NETAPP_PASS must be set for acceptance tests")
		os.Exit(1)
	}
	return fmt.Sprintf(`
provider "netapp-ontap" {
 connection_profiles = [
    {
      name = "hw-cluster"
      hostname = "%s"
      username = "%s"
      password = "%s"
      validate_certs = false
    },
  ]
}

resource "netapp-ontap_disk" "example" {
  # required to know which system to interface with
  cx_profile_name = "hw-cluster"
  name = "%s"
  encryption_operation = "sanitize_disk"
}`, host, admin, password, diskName)
}

func testAccStorageDiskResourceRemovedConfig() string {
	host := os.Getenv("TF_ACC_NETAPP_HOST")
	admin := os.Getenv("TF_ACC_NETAPP_USER")
	password := os.Getenv("TF_ACC_NETAPP_PASS")
	if host == "" || admin == "" || password == "" {
		fmt.Println("TF_ACC_NETAPP_HOST, TF_ACC_NETAPP_USER, and TF_ACC_NETAPP_PASS must be set for acceptance tests")
		os.Exit(1)
	}
	return fmt.Sprintf(`
provider "netapp-ontap" {
  connection_profiles = [
    {
      name           = "hw-cluster"
      hostname       = "%s"
      username       = "%s"
      password       = "%s"
      validate_certs = false
    },
  ]
}

removed {
  from = netapp-ontap_disk.example

  lifecycle {
    destroy = false
  }
}`, host, admin, password)
}
