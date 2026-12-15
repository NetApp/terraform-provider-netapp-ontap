data "netapp-ontap_fcp_service" "protocols_fcp_service" {
  # required to know which system to interface with
  cx_profile_name = "hw-cluster"
  svm_name        = "svm1"
}
