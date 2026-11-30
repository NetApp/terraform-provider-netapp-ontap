# Create a clone of the specified file
resource "netapp-ontap_volume_file_clone" "file_clone" {
  cx_profile_name = "csahu-cluster"
  svm_name = "svm1"
  volume = "vol1"
  source_path = "dir1/file1.txt"
  destination_path = "dir1/file1_clone1.txt"
  is_backup = true
  autodelete = true
}
