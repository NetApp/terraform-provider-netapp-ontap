package networking_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	ntest "github.com/netapp/terraform-provider-netapp-ontap/internal/provider"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccNetworkFCInterfaceResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { ntest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ntest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// non-existant SVM return code 2621462. Must happen before create/read
			{
				Config:      testAccNetworkFCInterfaceResourceConfig("non-existant", "fcp_test", "fcp", "NSOL-NetApp-A70-T19U05a", "8a", true, "Test FCP interface"),
				ExpectError: regexp.MustCompile("2621462"),
			},
			// Create and Read
			{
				Config: testAccNetworkFCInterfaceResourceConfig("tf_acc_svm", "fcp_test", "fcp", "NSOL-NetApp-A70-T19U05a", "8a", true, "Test FCP interface"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "name", "fcp_test"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "svm_name", "tf_acc_svm"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "data_protocol", "fcp"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "location.home_node", "NSOL-NetApp-A70-T19U05a"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "location.home_port", "8a"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "enabled", "true"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "comment", "Test FCP interface"),
				),
			},
			// Update comment and enabled
			{
				Config: testAccNetworkFCInterfaceResourceConfig("tf_acc_svm", "fcp_test", "fcp", "NSOL-NetApp-A70-T19U05a", "8a", false, "Updated SAN fabric A"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "name", "fcp_test"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "enabled", "false"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "comment", "Updated SAN fabric A"),
				),
			},
			// Import and read
			{
				ResourceName:  "netapp-ontap_network_fc_interface.example",
				ImportState:   true,
				ImportStateId: fmt.Sprintf("%s,%s,%s", "fcp_test", "tf_acc_svm", "cluster4"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "name", "fcp_test"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "svm_name", "tf_acc_svm"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "data_protocol", "fcp"),
					resource.TestCheckResourceAttr("netapp-ontap_network_fc_interface.example", "location.home_port", "8a"),
				),
			},
		},
	})
}

func testAccNetworkFCInterfaceResourceConfig(svmName, name, dataProtocol, homeNode, homePort string, enabled bool, comment string) string {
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
      name = "cluster4"
      hostname = "%s"
      username = "%s"
      password = "%s"
      validate_certs = false
    },
  ]
}

resource "netapp-ontap_network_fc_interface" "example" {
  cx_profile_name = "cluster4"
  name            = "%s"
  svm_name        = "%s"
  data_protocol   = "%s"
  location = {
    home_node = "%s"
    home_port = "%s"
  }
  enabled = %t
  comment = "%s"
}
`, host, admin, password, name, svmName, dataProtocol, homeNode, homePort, enabled, comment)
}
