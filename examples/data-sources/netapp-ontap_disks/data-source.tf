# retrieving a list of disks from the cluster
data "netapp-ontap_disks" "all_disks_info" {
  cx_profile_name = "csahu-cluster"
}

# retrieving a list of disks for the given node in the cluster
data "netapp-ontap_disks" "all_disks_info" {
  cx_profile_name = "csahu-cluster"
  filter = {
    node = "csahu-vsim1"
  }
}

# retrieving a list of disks from the given pool
data "netapp-ontap_disks" "all_disks_info" {
  cx_profile_name = "csahu-cluster"
  filter = {
    pool = "pool0"
  }
}
