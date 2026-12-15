data "netapp-ontap_fcp_services" "protocols_fcp_services" {
  # required to know which system to interface with
  cx_profile_name = "hw-cluster"
  filter = {
    svm_name = "svm"
  }
}
