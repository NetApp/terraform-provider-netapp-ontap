resource "netapp-ontap_fcp_service" "example" {
  cx_profile_name = "hw-cluster"
  svm_name        = "svm"
  enabled = false
}
