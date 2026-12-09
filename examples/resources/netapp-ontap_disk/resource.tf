// update only pool
resource "netapp-ontap_disk" "storage_disk" {
  cx_profile_name = "csahu-cluster"
  name = "VMw-1.38"
  node = "sti248-vsim-ocvs079k"
  pool = "pool1"
}

// update pool and node
resource "netapp-ontap_disk" "storage_disk" {
  cx_profile_name = "csahu-cluster"
  name = "VMw-1.38"
  node = "sti248-vsim-ocvs079l"
  pool = "pool1"
}

// encryption operation
resource "netapp-ontap_disk" "storage_disk" {
  cx_profile_name = "csahu-cluster"
  name = "VMw-1.38"
  encryption_operation = "sanitize_disk"
}