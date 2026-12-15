resource "netapp-ontap_network_fc_interface" "example" {
  cx_profile_name = "hw-cluster"

  name          = "tf_test"
  svm_name      = "vs2"
  data_protocol = "fcp"

  location = {
    home_node = "sti245-vsim-ocvs033b"
    home_port = "0b"
  }
  enabled = false
  comment = "test comment"
}
