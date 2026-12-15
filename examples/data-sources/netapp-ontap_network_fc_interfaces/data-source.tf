data "netapp-ontap_network_fc_interfaces" "fc_interfaces" {
  # required to know which system to interface with
  cx_profile_name = "hw-cluster"
  filter = {
    name          = "*test*"
    svm_name      = "vs2"
    data_protocol = "fcp"
  }
}
