data "netapp-ontap_network_fc_interface" "fc_interface" {
  # required to know which system to interface with
  cx_profile_name = "hw-cluster"
  name            = "tf_test"
  svm_name        = "vs2"
}
