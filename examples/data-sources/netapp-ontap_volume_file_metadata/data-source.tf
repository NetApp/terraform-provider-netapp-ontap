data "netapp-ontap_volume_file_metadata" "storage_file_metadata" {
  # required to know which system to interface with
  cx_profile_name = "csahu-cluster"
  svm_name = "svm1"
  volume = "vol1"
  path = "dir1/file1_clone1.txt"
}
