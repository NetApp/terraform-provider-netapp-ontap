# 2.8.1 (2027-xx-xx)

FEATURES:

- **New Data Source:** `netapp-ontap_network_fc_interface` and `netapp-ontap_network_fc_interfaces` ([#773](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/773))
- **New Resource:** `netapp-ontap_network_fc_interface` ([#756](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/756))

# 2.8.0 (2026-12-08)

FEATURES:

- **New Data Source:** `netapp-ontap_volume_clone` and `netapp-ontap_volume_clones` ([#665](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/665))
- **New Resource:** `netapp-ontap_volume_clone` ([#665](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/665))
- **New Data Source:** `netapp-ontap_svm_audit` and `netapp-ontap_svm_audits` ([#712](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/712))
- **New Resource:** `netapp-ontap_svm_audit` ([#712](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/712))
- **New Data Source:** `netapp-ontap_s3_service` and `netapp-ontap_s3_services` ([#724](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/724))
- **New Resource:** `netapp-ontap_s3_service` ([#724](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/724))
- **New Data Source:** `netapp-ontap_name_services_name_mapping` and `netapp-ontap_name_services_name_mappings` ([#725](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/725))
- **New Resource:** `netapp-ontap_name_services_name_mapping` ([#725](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/725))

ENHANCEMENTS:

- **netapp-ontap_lun resource**, **netapp-ontap_lun_data_source**,**netapp-ontap_name_luns_data_source**: Added `space` parameter ([#722](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/722))
- **netapp-ontap_quota_rule**: New options under `space` added. ([#446](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/446))
- **netapp-ontap_snapmirror**: Added support for snapmirror break and resync. ([#728](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/728))
- **netapp-ontap_volume**: New options under `snaplock` added. ([#385](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/385))
- **netapp-ontap_svm**: New parameter `web.certificate`. Requires ONTAP 9.10 or later. ([#723](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/723))

BUG FIXES:

- **netapp-ontap_cluster_peer**: fixed issue where cluster peering between GCNV and ONTAP failed because both sides were using the same `ipspace`. Added `peer_ipspace` attribute to allow specifying separate IPspaces for local and peer clusters. ([#682](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/682))([#363](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/363))
- **netapp-ontap_volume resource**: Rectified validator for `analytics.state`. ([#734](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/734))
- **netapp-ontap_dns resource**: Fixed `skip_config_validation` causing persistent Terraform plan drift. ([#747](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/747))
- **netapp-ontap_cluster_peer resource**: Fixed issue with import of source details by setting the option as optional. ([#744](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/744))
- **netapp-ontap_snapshot_policy resource**: Fixed issue with importing snapshot policy name. ([#745](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/745))
- **netapp-ontap_nfs_export_policy_rule resource**: Fixed issue with omitempty of boolean values. ([#749](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/749))
- **provider**: Fixed ONTAP API calls ignoring `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY`. The custom HTTP transport used for certificate validation did not set `Proxy` to `http.ProxyFromEnvironment`, so requests connected directly instead of through the configured proxy. ([#750](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/750))

# 2.7.1 (2026-07-30)

BUG FIXES:

- **netapp-ontap_qtree resource**: Fixed intermittent resource failure after qtree creation. ([#710](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/710))
- **netapp-ontap_nfs_export_policy_rule resource**: Added support for setting index during export policy rule creation to avoid non-deterministic rule ordering during parallel creation. ([#713](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/713))
- **netapp-ontap_volume resource**: Fixed resizing error by ignoring nas path during update. ([#631](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/631))
- **netapp-ontap_cluster_peer resource**: Fixed issue with manual passphrase generation and unknown value error after apply for ipspace. ([#720](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/720))

# 2.7.0 (2026-07-09)

FEATURES:

- **New Data Source:** `netapp-ontap_unix_user` and `netapp-ontap_unix_users` ([#679](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/679))
- **New Resource:** `netapp-ontap_unix_user` ([#679](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/679))
- **New Data Source:** `netapp-ontap_unix_group` and `netapp-ontap_unix_groups` ([#680](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/680))
- **New Resource:** `netapp-ontap_unix_group` ([#680](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/680))
- **New Data Source:** `netapp-ontap_nvme_namespace` and `netapp-ontap_nvme_namespaces` ([#483](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/483))
- **New Resource:** `netapp-ontap_nvme_namespace` ([#482](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/482))
- **New Data Source:** `netapp-ontap_network_ipspace` and `netapp-ontap_network_ipspaces` ([#612](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/612))
- **New Resource:** `netapp-ontap_network_ipspace` ([#612](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/612))

ENHANCEMENTS:

- **netapp-ontap_s3_bucket**: New option `cors_rules` added, requires ONTAP 9.16 or later. ([#658](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/658))
- **netapp-ontap_volume resource**: added snapshot restore_to volume ([#677](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/677))
- **netapp-ontap_nfs_service resource**: Added support for in-place parameter updates. ([#688](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/688))

BUG FIXES:

- **ontap_volume_resource**, **ontap_volume_data_source**, **ontap_volumes_data_source**: Add support for tags and tiering_object_tags. ([#589](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/589))
- **netapp-ontap_flexcache_resource**, **netapp-ontap_flexcache_data_source**, **netapp-ontap_flexcaches_data_source**: Fix use of `use_tiered_aggregate` in netapp-ontap_flexcache. ([#581](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/581))
- **netapp-ontap_volume_resource**: fixed issue with volume size modify not working in GCNV ([#691](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/691))
- **netapp-ontap_nfs_service resource**: fixed issue with idempotency. ([#310](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/310))
- **netapp-ontap_volume_resource**: fixed issue with `autosize.maximum`. ([#692](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/692))
- **netapp-ontap_snapmirror**: fixed import so that source_endpoint, policy and initialize are populated, preventing the relationship from being recreated on the next plan. ([#694](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/694))
- **netapp-ontap_snapshot_policy_resource**: fixed issue with cluster scoped snapshot policy import ([#686](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/686))

# 2.6.1 (2026-04-21)

BUG FIXES:

- **provider**: fixed issue with AWS lambda client. ([#664](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/664))

# 2.6.0 (2026-04-16)

FEATURES:

- **New:** Support ONTAP-mode in Google Cloud NetApp Volumes (GCNV)
- **New Data Source:** `netapp-ontap_s3_user` and `netapp-ontap_s3_users`([#507](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/507))
- **New Resource:** `netapp-ontap_s3_user` ([#508](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/508))

ENHANCEMENTS:

- **netapp-ontap_cluster_peer resource**: add `ipspace` parameter ([#656](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/656))
- **netapp-ontap_name_services_dns_resource**, **netapp-ontap_name_services_dns_data_source**,**netapp-ontap_name_services_dnss_data_source**: Added dynamic_dns option and update support for all the options.([#646](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/646))

BUG FIXES:

- **netapp-ontap_snapmirror_policy resource**: fixed issue with create when `retention` is not set in config ([#647](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/647))
- **netapp-ontap_san_lun-maps**: Fixed Value Conversion Error when optional filter fields are not set ([#651](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/651))
- **netapp-ontap_cifs_share**: Fixed issue with creating ACLs resource ([#653](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/653))

# 2.5.0 (2026-03-12)

FEATURES:

- **New Data Source:** `netapp-ontap_s3_bucket` and `netapp-ontap_s3_buckets`([#637](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/637))
- **New Resource:** `netapp-ontap_s3_bucket` ([#637](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/637))
- **New Resource:** `netapp-ontap_fpolicy_policy` ([#623](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/623))
- **New Resource:** `netapp-ontap_fpolicy_event` ([#624](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/624))
- **New Data Source:** `netapp-ontap_network_ip_service_policy` and `netapp-ontap_network_ip_service_policies`([#621](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/621))
- **New Resource:** `netapp-ontap_network_ip_service_policy` ([#621](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/621))
- **New Data Source:** `netapp-ontap_fpolicy_external_engine` and `netapp-ontap_fpolicy_external_engines` ([#625](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/625))
- **New Resource:** `netapp-ontap_fpolicy_external_engine` ([#625](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/625))
- Configured SSL certificate based authentication in addition to basic username and password authentication in provider config.

ENHANCEMENTS:

- Fixed import documentation on resources which are supporting import. ([#613](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/613))
- **netapp-ontap_security_certificate**: added extra parameter to import to support for avoiding duplicate cert names across svms ([#614](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/614))

BUG FIXES:

- Fixed import documentation on resources which are supporting import. ([#613](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/613))
- **netapp-ontap_name_services_ldap_resource**: Fixed duplicate Set Element Error with `preferred_ad_servers` ([#615](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/615))
- **netapp-ontap_volumes**: fixed issue with data source ([#578](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/578))
- **netapp-ontap_svms_data_source**: Fixed `storage_limit` value conversion error. ([#574](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/574))
- **netapp-ontap_snapmirror**: fixed issue with reading `policy` option in resource. ([#641](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/641))
- **netapp-ontap_volume_snapshots data source**: The `name` field in the filter block is now optional.
- **netapp-ontap_volumes_files data source**: Fixed documentation with corrected terminology and renamed the documentation file from `volume_files.md` to `volumes_files.md`

# 2.4.0 (2025-11-20)

ENHANCEMENTS:

- **netapp-ontap_cifs_share**, **netapp-ontap_cifs_shares**: added `access_based_enumeration` option to data sources and resource. ([#259](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/259))

FEATURES:

- **New Data Source:** `netapp-ontap_autosupport` ([#555](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/555))
- **New Resource:** `netapp-ontap_autosupport` ([#555](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/555))
- **New Data Source:** `netapp-ontap_s3_policy` and `netapp-ontap_s3_policies`([#593](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/593))
- **New Resource:** `netapp-ontap_s3_policy` ([#594](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/594))
- **New Data Source:** `netapp-ontap_s3_group` ([#591](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/591))
- **New Data Source:** `netapp-ontap_s3_groups` ([#591](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/591))
- **New Resource:** `netapp-ontap_s3_group` ([#592](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/592))

# 2.3.0 (2025-07-22)

DOCUMENTATION:

- Corrected `aws` to `aws_lambda` in provider config.
- **netapp-ontap_lun**: updated documentation, added attribute validation ([#498](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/498))

BUG FIXES:

- **netapp-ontap_storage_volume**: Fixed autosize value conversion error. ([#494](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/494))
- **netapp-ontap_storage_volume**: Fixed modify error for security style ntfs.
- **netapp-ontap_port**: error when importing VLANs in multi-node clusters ([#479](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/479))
- **netapp-ontap_volume**: fixed issue with modifying `percent_snapshot_space` ([#497](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/497))
- **netapp-ontap_security_account**: unable to unlock existing `security_account` resource ([#499](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/499))
- **netapp-ontap_port**: fixed error when importing VLANs in multi-node clusters ([#479](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/479))
- **netapp-ontap_san_igroup**: fixed issue with adding initiators to new igroup ([#274](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/274))
- **netapp-ontap_nfs_service**: fixed `v41_enabled` to modify when disabled instead of forcing resource replacement. ([#523](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/523))

ENHANCEMENTS:

- **netapp-ontap_lun**: added `space.scsi_thin_provisioning_support_enabled` option. ([#496](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/496))
- **netapp-ontap_volume**, **netapp-ontap_volumes**: added `autosize.*` options to data sources. ([#509](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/509))
- **netapp-ontap_snapmirror**, **netapp-ontap_snapmirrors**: added `transfer_schedule.name` option to resource and data sources. ([#444](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/444))
- **netapp-ontap_security_certificate**: added `intermediate_certificates` option to resources. ([#484](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/484))
- **netapp-ontap_volume**: added `snapshot_locking_enabled` options to data sources and resources. ([#398](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/398))

# 2.2.0 (2025-05-01)

FEATURES:

- **New Data Source:** `netapp-ontap_iscsi_service` ([#442](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/442))
- **New Data Source:** `netapp-ontap_iscsi_services` ([#442](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/442))
- **New Resource:** `netapp-ontap_iscsi_service` ([#442](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/442))

ENHANCEMENTS:

- **netapp-ontap_aggregate_data_source**, **netapp-ontap_aggregates_data_source**: added `space.block_storage.available` option ([#256](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/256))
- **netapp-ontap_volume_resource**: added `autosize.*` options. ([#245](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/245))
- **netapp-ontap_networking_ip_interface**: added `ipspace` option ([#249](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/249))

BUG FIXES:

- **netapp-ontap_security_account**: Error importing security_account resource if same account exists on multiple SVMs([#457](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/457))
- **netapp-ontap_svm_qos_policy_activation**: ID parameter missing in QOS policy ([#429](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/429))
- **netapp-ontap_security_account**: password, comment and locked parameters not passed into body request for creating account ([#462](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/462))
- **netapp-ontap_security_account**: fixed inconsistency plan changes when re-run with terraform apply ([#465](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/465))
- Corrected Resource and Data Source documentation Names ([#441](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/441))
- **netapp-ontap_security_role**: Fixed provider produced inconsistent result after apply on privileges. Fixed Documentation typo. Removed delting default privileges after create. ([#469](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/469))
- **netapp-ontap_svm_qos_policy_activation**: Renamed documentation from `svm_qos_policy_activation_resource` to `svm_qos_policy_activation` ([#430](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/430))
- **netapp-ontap_cifs_service**: Fixed no resource state after creation by modifying the "kdc_encrytion" version check and also idempotency issue with CIFS server name ([#367](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/367))
- **netapp-ontap_volume**: Fixed an issue where modifying a volume incorrectly attempted an in-place update when changing the volume type from read-write (RW) to data-protection (DP), which now correctly triggers a resource replacement. ([#329](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/329))

# 2.1.1 (2025-02-26)

BUG FIXES:

- **netapp-ontap_network_broadcast_domain**: prepend port with node name, to prevent "duplicate ports" error in multi-node clusters ([#409](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/409))

DOCUMENTATION:

- **netapp-ontap_lun**: is now moved under category SAN ([#354](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/354))

# 2.1.0 (2025-02-12)

DOCUMENTATION:

- **netapp-ontap_san_igroup**: is now moved under category SAN ([#353](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/353))
- **netapp-ontap_san_lun-map**: is now moved under category SAN ([#353](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/353))

FEATURES:

- **New Data Source:** `netapp-ontap_network_broadcast_domain` ([#303](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/303))
- **New Data Source:** `netapp-ontap_network_broadcast_domains` ([#303](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/303))
- **New Data Source:** `netapp-ontap_port` ([#304](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/304))
- **New Data Source:** `netapp-ontap_ports` ([#304](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/304))
- **New Resource:** `netapp-ontap_network_broadcast_domain` ([#303](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/303))
- **New Resource:** `netapp-ontap_port` ([#304](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/304))
- **New Resource:** `netapp-ontap_svm_qos_policy_activation` ([#301](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/301))

ENHANCEMENTS:

- **netapp-ontap_svm**: added `storage_limit` option. ([#302](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/302))
- **netapp-ontap_network_ip_interface**: added `service_policy` option. ([#306](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/306))
- **netapp-ontap_network_ip_interface**: added `location.broadcast_domain` option. ([#305](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/305))

DOCUMENTATION:

- **netapp-ontap_cifs_service_resource**: Updated section `Example Usage` ([[#352](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/352)])

BUG FIXES:

- **netapp-ontap_storage_volume_resource**: fix on assigning `efficiency.policy.name` from `-` to `default` ([#255](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/255))

# 2.0.1 (2024-12-13)

DOCUMENTATION:

- Corrected Resource and Data Source Names

# 2.0.0 (2024-12-12)

BREAKING CHANGES:

Cluster

- **Rename Resource:** `netapp-ontap_cluster_licensing_license_resource` is now renamed to `netapp-ontap_cluster_licensing_license`
- **Rename Resource:** `netapp-ontap_cluster_peers_resource` is now renamed to `netapp-ontap_cluster_peer`
- **Rename Resource:** `netapp-ontap_cluster_schedule_resource` is now renamed to `netapp-ontap_cluster_schedule`
- **Rename Data Source:** `netapp-ontap_cluster_licensing_license_data_source` is now renamed to `netapp-ontap_cluster_licensing_license`
- **Rename Data Source:** `netapp-ontap_cluster_licensing_licenses_data_source` is now renamed to `netapp-ontap_cluster_licensing_licenses`
- **Rename Data Source:** `netapp-ontap_cluster_peer_data_source` is now renamed to `netapp-ontap_cluster_peer`
- **Rename Data Source:** `netapp-ontap_cluster_peers_data_source` is now renamed to `netapp-ontap_cluster_peers`
- **Rename Data Source:** `netapp-ontap_cluster_schedule_data_source` is now renamed to `netapp-ontap_cluster_schedule`
- **Rename Data Source:** `netapp-ontap_cluster_schedules_data_source` is now renamed to `netapp-ontap_cluster_schedules`

Name Services

- **Rename Resource:** `netapp-ontap_name_services_dns_resource` is now renamed to `netapp-ontap_dns`
- **Rename Resource:** `netapp-ontap_name_services_ldap_resource` is now renamed to `netapp-ontap_name_services_ldap`
- **Rename Data Source:** `netapp-ontap_name_services_dns_data_source` is now renamed to `netapp-ontap_dns`
- **Rename Data Source:** `netapp-ontap_name_services_dnss_data_source` is now renamed to `netapp-ontap_dnss`
- **Rename Data Source:** `netapp-ontap_name_services_ldap_data_source` is now renamed to `netapp-ontap_name_services_ldap`
- **Rename Data Source:** `netapp-ontap_name_services_ldaps_data_source` is now renamed to `netapp-ontap_name_services_ldaps`

Networking

- **Rename Resource:** `netapp-ontap_networking_ip_interface_resource` is now renamed to `netapp-ontap_network_ip_interface`
- **Rename Resource:** `netapp-ontap_networking_ip_route_resource` is now renamed to `netapp-ontap_network_ip_route`
- **Rename Data Source:** `netapp-ontap_networking_ip_interface_data_source` is now renamed to `netapp-ontap_network_ip_interface`
- **Rename Data Source:** `netapp-ontap_networking_ip_interfaces_data_source` is now renamed to `netapp-ontap_network_ip_interfaces`
- **Rename Data Source:** `netapp-ontap_networking_ip_route_data_source` is now renamed to `netapp-ontap_network_ip_route`
- **Rename Data Source:** `netapp-ontap_networking_ip_routes_data_source` is now renamed to `netapp-ontap_network_ip_routes`

Protocols

- **Rename Resource:** `netapp-ontap_cifs_local_group_member_resource` is now renamed to `netapp-ontap_cifs_local_group_members`
- **Rename Resource:** `netapp-ontap_cifs_local_group_resource` is now renamed to `netapp-ontap_cifs_local_group`
- **Rename Resource:** `netapp-ontap_cifs_local_user_resource` is now renamed to `netapp-ontap_cifs_local_user`
- **Rename Resource:** `netapp-ontap_cifs_service_resource` is now renamed to `netapp-ontap_cifs_service`
- **Rename Resource:** `netapp-ontap_cifs_share_resource` is now renamed to `netapp-ontap_cifs_share`
- **Rename Resource:** `netapp-ontap_cifs_user_group_privilege_resource` is now renamed to `netapp-ontap_cifs_user_group_privileges`
- **Rename Resource:** `netapp-ontap_nfs_export_policy_resource` is now renamed to `netapp-ontap_nfs_export_policy`
- **Rename Resource:** `netapp-ontap_nfs_export_policy_rule_resource` is now renamed to `netapp-ontap_nfs_export_policy_rule`
- **Rename Resource:** `netapp-ontap_nfs_service_resource` is now renamed to `netapp-ontap_nfs_service`
- **Rename Resource:** `netapp-ontap_san_igroup_resource` is now renamed to `netapp-ontap_san_igroup`
- **Rename Resource:** `netapp-ontap_san_lun-maps_resource` is now renamed to `netapp-ontap_san_lun-map`

- **Rename Data Source:** `netapp-ontap_cifs_local_group_member_data_source` is now renamed to `netapp-ontap_cifs_local_group_member`
- **Rename Data Source:** `netapp-ontap_cifs_local_group_members_data_source` is now renamed to `netapp-ontap_cifs_local_group_members`
- **Rename Data Source:** `netapp-ontap_cifs_local_group_data_source` is now renamed to `netapp-ontap_cifs_local_group`
- **Rename Data Source:** `netapp-ontap_cifs_local_groups_data_source` is now renamed to `netapp-ontap_cifs_local_groups`
- **Rename Data Source:** `netapp-ontap_cifs_local_user_data_source` is now renamed to `netapp-ontap_cifs_local_user`
- **Rename Data Source:** `netapp-ontap_cifs_local_users_data_source` is now renamed to `netapp-ontap_cifs_local_users`
- **Rename Data Source:** `netapp-ontap_cifs_service_data_source` is now renamed to `netapp-ontap_cifs_service`
- **Rename Data Source:** `netapp-ontap_cifs_services_data_source` is now renamed to `netapp-ontap_cifs_services`
- **Rename Data Source:** `netapp-ontap_cifs_share_data_source` is now renamed to `netapp-ontap_cifs_share`
- **Rename Data Source:** `netapp-ontap_cifs_shares_data_source` is now renamed to `netapp-ontap_cifs_shares`
- **Rename Data Source:** `netapp-ontap_cifs_user_group_privilege_data_source` is now renamed to `netapp-ontap_cifs_user_group_privilege`
- **Rename Data Source:** `netapp-ontap_cifs_user_group_privileges_data_source` is now renamed to `netapp-ontap_cifs_user_group_privileges`
- **Rename Data Source:** `netapp-ontap_nfs_export_policy_data_source` is now renamed to `netapp-ontap_nfs_export_policy`
- **Rename Data Source:** `netapp-ontap_nfs_export_policies_data_source` is now renamed to `netapp-ontap_nfs_export_policies`
- **Rename Data Source:** `netapp-ontap_nfs_export_policy_rule_data_source` is now renamed to `netapp-ontap_nfs_export_policy_rule`
- **Rename Data Source:** `netapp-ontap_nfs_export_policy_rules_data_source` is now renamed to `netapp-ontap_nfs_export_policy_rules`
- **Rename Data Source:** `netapp-ontap_nfs_service_data_source` is now renamed to `netapp-ontap_nfs_service`
- **Rename Data Source:** `netapp-ontap_nfs_services_data_source` is now renamed to `netapp-ontap_nfs_services`
- **Rename Data Source:** `netapp-ontap_san_igroup_data_source` is now renamed to `netapp-ontap_san_igroup`
- **Rename Data Source:** `netapp-ontap_san_igroups_data_source` is now renamed to `netapp-ontap_san_igroups`
- **Rename Data Source:** `netapp-ontap_san_lun-map_data_source` is now renamed to `netapp-ontap_san_lun-map`
- **Rename Data Source:** `netapp-ontap_san_lun-maps_data_source` is now renamed to `netapp-ontap_san_lun-maps`

Security

- **Rename Resource:** `netapp-ontap_security_accounts_resource` is now renamed to `netapp-ontap_security_account`
- **Rename Data Source:** `netapp-ontap_security_account_data_source` is now renamed to `netapp-ontap_security_account`
- **Rename Data Source:** `netapp-ontap_security_accounts_data_source` is now renamed to `netapp-ontap_security_accounts`

Snapmirror

- **Rename Resource:** `netapp-ontap_snapmirror_resource` is now renamed to `netapp-ontap_snapmirror`
- **Rename Resource:** `netapp-ontap_snapmirror_policy_resource` is now renamed to `netapp-ontap_snapmirror_policy`
- **Rename Data Source:** `netapp-ontap_snapmirror_data_source` is now renamed to `netapp-ontap_snapmirror`
- **Rename Data Source:** `netapp-ontap_snapmirrors_data_source` is now renamed to `netapp-ontap_snapmirrors`
- **Rename Data Source:** `netapp-ontap_snapmirror_policy_data_source` is now renamed to `netapp-ontap_snapmirror_policy`
- **Rename Data Source:** `netapp-ontap_snapmirror_policies_data_source` is now renamed to `netapp-ontap_snapmirror_policies`

Storage

- **Rename Resource:** `netapp-ontap_aggregate_resource` is now renamed to `netapp-ontap_aggregate`
- **Rename Resource:** `netapp-ontap_flexcache_resource` is now renamed to `netapp-ontap_flexcache`
- **Rename Resource:** `netapp-ontap_lun_resource` is now renamed to `netapp-ontap_lun`
- **Rename Resource:** `netapp-ontap_snapshot_policy_resource` is now renamed to `netapp-ontap_snapshot_policy`
- **Rename Resource:** `netapp-ontap_volume_resource` is now renamed to `netapp-ontap_volume`
- **Rename Resource:** `netapp-ontap_volume_snapshot_resource` is now renamed to `netapp-ontap_volume_snapshot`

- **Rename Data Source:** `netapp-ontap_aggregate_data_source` is now renamed to `netapp-ontap_aggregate`
- **Rename Data Source:** `netapp-ontap_aggregates_data_source` is now renamed to `netapp-ontap_aggregates`
- **Rename Data Source:** `netapp-ontap_flexcache_data_source` is now renamed to `netapp-ontap_flexcache`
- **Rename Data Source:** `netapp-ontap_flexcaches_data_source` is now renamed to `netapp-ontap_flexcaches`
- **Rename Data Source:** `netapp-ontap_lun_data_source` is now renamed to `netapp-ontap_lun`
- **Rename Data Source:** `netapp-ontap_luns_data_source` is now renamed to `netapp-ontap_luns`
- **Rename Data Source:** `netapp-ontap_snapshot_policy_data_source` is now renamed to `netapp-ontap_snapshot_policy`
- **Rename Data Source:** `netapp-ontap_snapshot_policies_data_source` is now renamed to `netapp-ontap_snapshot_policies`
- **Rename Data Source:** `netapp-ontap_volume_data_source` is now renamed to `netapp-ontap_volume`
- **Rename Data Source:** `netapp-ontap_volumes_data_source` is now renamed to `netapp-ontap_volumes`
- **Rename Data Source:** `netapp-ontap_volume_snapshot_data_source` is now renamed to `netapp-ontap_volume_snapshot`
- **Rename Data Source:** `netapp-ontap_volume_snapshots_data_source` is now renamed to `netapp-ontap_volume_snapshots`

Svm

- **Rename Resource:** `netapp-ontap_svm_peers_resource` is now renamed to `netapp-ontap_svm_peer`
- **Rename Resource:** `netapp-ontap_svm_resource` is now renamed to `netapp-ontap_svm`
- **Rename Data Source:** `netapp-ontap_svm_peer_data_source` is now renamed to `netapp-ontap_svm_peer`
- **Rename Data Source:** `netapp-ontap_svm_peers_data_source` is now renamed to `netapp-ontap_svm_peers`
- **Rename Data Source:** `netapp-ontap_svm_data_source` is now renamed to `netapp-ontap_svm`
- **Rename Data Source:** `netapp-ontap_svms_data_source` is now renamed to `netapp-ontap_svms`

FEATURES:

- **provider**: add `aws_lambda` option. ([#262](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/262))
- **New Data Source:** `netapp-ontap_volume_file` ([#8](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/8))
- **New Data Source:** `netapp-ontap_qos_policy` ([#77](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/77))
- **New Data Source:** `netapp-ontap_qos_policies` ([#77](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/77))
- **New Data Source:** `netapp-ontap_quota_rules` ([#135](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/135))
- **New Data Source:** `netapp-ontap_quota_rule` ([#135](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/135))
- **New Data Source:** `netapp-ontap_security_role` ([#139](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/139))
- **New Data Source:** `netapp-ontap_security_roles` ([#139](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/139))
- **New Data Source:** `netapp-ontap_security_login_message` ([#17](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/17))
- **New Data Source:** `netapp-ontap_security_login_messages` ([#17](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/17))
- **New Data Source:** `netapp-ontap_qtree` ([#83](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/83))
- **New Data Source:** `netapp-ontap_qtrees` ([#83](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/83))
- **New Data Source:** `netapp-ontap_volume_efficiency_policy` ([#81](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/81))
- **New Data Source:** `netapp-ontap_volume_efficiency_policies` ([#81](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/81))
- **New Data Source:** `netapp-ontap_security_certificate` ([#137](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/137))
- **New Data Source:** `netapp-ontap_security_certificates` ([#137](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/137))
- **New Resource:** `netapp-ontap_volume_efficiency_policy` ([#80](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/80))
- **New Resource:** `netapp-ontap_quota_rule` ([#136](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/136))
- **New Resource:** `netapp-ontap_volume_file` ([#5](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/5))
- **New Resource:** `netapp-ontap_security_role` ([#140](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/140))
- **New Resource:** `netapp-ontap_qtree` ([#82](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/82))
- **New Resource:** `netapp-ontap_qos_policy` ([#76](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/76))
- **New Resource:** `netapp-security_login_message` ([#18](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/18))
- **New Resource:** `netapp-ontap_security_certificate` ([#138](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/138))

ENHANCEMENTS:

- **netapp-ontap_lun**: added `size_unit` option. ([#227](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/227))
- **netapp-ontap_security_account**: Add support for import and update ([#243](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/243))
- **netapp-ontap_name_services_dns**: Add `skip_config_validation`([#316](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/316))

## 1.1.4 (2024-09-05)

DOC FIXES:

- **netapp-ontap_storage_flexcache_resource**: Fixed Page display issue ([[#271](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/271)])
- **netapp-ontap_networking_ip_interface_resource**: Include min version for metrics ([[#265](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/265)])
- Fix the documentation: snapmirror and the description of other data source and resource ([[#330](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/330)])

BUG FIXES:

- **netapp-ontap_cluster_data_source**: fix on nodes to show multiple elements ([#264](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/264))
- **netapp-ontap_protocols_nfs_export_policy_resource**: fix id error during the creation ([[#290](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/290)])

## 1.1.3 (2024-08-08)

BUG FIXES:

- **netapp-ontap_protocols_cifs_service_resource**: fixed on attribute checking ([#250](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/250))
- **netapp-ontap_protocols_cifs_share_resource** :`acls` unable to update acls ([#236](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/236))
- **netapp-ontap_protocols_san_igroups_resource**: fixed bug nil pointer dereference ([#247](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/247))

## 1.1.2 (2024-06-03)

ENHANCEMENTS:

- **netapp-ontap_storage_lun_resource**, **netapp-ontap_storage_lun_data_source**, **netapp-ontap_storage_luns_data_source**: added `serial_number` option to get info in state file ([#207](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/207))

BUG FIXES:

- **netapp-ontap_storage_lun_resource**, **netapp-ontap_storage_lun_data_source**, **netapp-ontap_storage_luns_data_source**: fixed `name` and `logical_unit` options as separate inputs for resource and info in state file gets added separately as well ([#215](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/215))
- added guide for changing NetApp Ontap Provider from one minor version to another.
- corrected typos in the CHANGELOG.

BUG FIXES:

- **netapp-ontap_storage_flexcache_resource**: Fixed junction_path bug ([#223](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/223))

## 1.1.1 (2024-05-15)

- added missing resources in changelog.
- corrected typos in the documentation.

## 1.1.0 (2024-05-08)

FEATURES:

- **New Data Source:** `netapp-ontap_protocols_cifs_local_group_data_source` ([#54](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/54))
- **New Data Source:** `netapp-ontap_protocols_cifs_local_groups_data_source` ([#54](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/54))
- **New Data Source:** `netapp-ontap_cluster_peer_data_source` ([#50](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/50))
- **New Data Source:** `netapp-ontap_cluster_peers_data_source` ([#50](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/50))
- **New Data Source:** `netapp-ontap_protocols_cifs_local_user_data_source` ([#55](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/55))
- **New Data Source:** `netapp-ontap_protocols_cifs_local_users_data_source` ([#55](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/55))
- **New Data Source:** `netapp-ontap_security_account_data_source` ([#22](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/22))
- **New Data Source:** `netapp-ontap_security_accounts_data_source` ([#22](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/22))
- **New Data Source:** `netapp-ontap_protocols_cifs_user_group_privilege_data_source` ([#57](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/57))
- **New Data Source:** `netapp-ontap_protocols_cifs_user_group_privileges_data_source` ([#57](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/57))
- **New Data Source:** `netapp-ontap_storage_lun_data_source` ([#12](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/12))
- **New Data Source:** `netapp-ontap_storage_luns_data_source` ([#12](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/12))
- **New Data Source:** `netapp-ontap_protocols_cifs_local_group_member_data_source` ([#122](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/122))
- **New Data Source:** `netapp-ontap_protocols_cifs_local_group_members_data_source` ([#122](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/122))
- **New Data Source:** `netapp-ontap_svm_peer_data_source` ([#52](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/52))
- **New Data Source:** `netapp-ontap_svm_peers_data_source` ([#52](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/52))
- **New Data Source:** `netapp-ontap_protocols_cifs_server_data_source` ([#24](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/24))
- **New Data Source:** `netapp-ontap_protocols_cifs_servers_data_source` ([#24](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/24))
- **New Data Source:** `netapp-ontap_storage_flexcache_data_source` ([#47](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/47))
- **New Data Source:** `netapp-ontap_storage_flexcaches_data_source` ([#47](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/47))
- **New Data Source:** `netapp-ontap_name_services_ldap_data_source` ([#26](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/26))
- **New Data Source:** `netapp-ontap_name_services_ldaps_data_source` ([#26](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/26))
- **New Data Source:** `netapp-ontap_protocols_cifs_share_data_source` ([#28](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/28))
- **New Data Source:** `netapp-ontap_protocols_cifs_shares_data_source` ([#28](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/28))
- **New Data Source:** `netapp-ontap_protocols_san_lun-map_data_source` ([#14](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/14))
- **New Data Source:** `netapp-ontap_protocols_san_lun-maps_data_source` ([#14](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/14))
- **New Resource:** `netapp-ontap_protocols_cifs_local_group_resource` ([#53](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/53))
- **New Resource:** `netapp-ontap_protocols_cifs_local_user_resource` ([#56](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/56))
- **New Resource:** `netapp-ontap_protocols_cifs_user_group_privilege_resource` ([#58](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/58))
- **New Resource:** `netapp-ontap_svm_peers_resource` ([#51](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/51))
- **New Resource:** `netapp-ontap_protocols_cifs_user_group_member_resource` ([#123](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/123))
- **New Resource:** `netapp-ontap_storage_flexcache_resource` ([#46](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/46))
- **New Resource:** `netapp-ontap_protocols_san_lun-maps_resource` ([#13](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/13))
- **New Resource:** `netapp-ontap_name_services_ldap_resource` ([#25](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/25))
- **New Resource:** `netapp-ontap_protocols_cifs_service_resource` ([#23](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/23))
- **New Resource:** `netapp-ontap_protocols_cifs_share_resource` ([#27](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/27))
- **New Resource:** `netapp-ontap_protocols_san_igroup_resource` ([#9](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/9))
- **New Resource:** `netapp-ontap_cluster_resource` ([#15](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/15))
- **New Resource:** `netapp-ontap_cluster_peers_resource` ([#49](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/49))
- **New Resource:** `netapp-ontap_storage_lun_resource` ([#11](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/11))
- **New Resource:** `netapp-ontap_security_account_resource` ([#21](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/21))

ENHANCEMENTS:

- **netapp-ontap_protocols_nfs_export_policy_resource**: Add support for import ([#34](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/34))
- **netapp-ontap_cluster_licensing_license_resource**: Add support for import ([#30](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/30))
- **netapp-ontap_storage_aggregate_resource**: Add support for import ([#39](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/39))
- **netapp-ontap_storage_volume_resource**: Add support for import ([#41](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/41))
- **netapp-ontap_protocols_nfs_service_resource**: Add support for import ([#36](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/36))
- **netapp-ontap_svm_resource**: Add support for import ([#6](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/6))
- **netapp-ontap_storage_volume_snapshot_resource**: Add support for import ([#42](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/42))
- **netapp-ontap_cluster_schedule_resource**: Add support for import ([#31](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/31))
- **netapp-ontap_storage_snapshot_policy_resource**: Add support for import ([#40](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/40))
- **netapp-ontap_snapmirror_resource**: Add support for modify ([#45](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/45))
- **netapp-ontap_snapmirror_resource**: Add support for import ([#37](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/37))
- **netapp-ontap_snapmirror_policy**: Add support for import ([#38](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/38))
- **netapp-ontap_networking_ip_interface_resource**: Add support for import ([#32](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/32))
- **netapp-ontap_protocols_nfs_export_policy_rule_resource**: Add support for import ([#35](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/35))
- **netapp-ontap_networking_ip_route_resource**: Add support for import ([#33](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/33))
- **netapp-ontap_cluster** Add contact, locaton, dns_domains, name_servers, timezone, certificate, ntp_servers, management_interfaces options ([#16](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/16))

BUG FIXES:

- **netapp-ontap_protocols_nfs_service**: Fixed issue with version check failing for minor versions
- netapp-ontap resource and data source documentation update ([#169](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/169))

## 1.0.3 (2023-12-05)

- netapp-ontap_name_services_dns_resource: Fixed missing ID on create ([#99](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/63))

## 1.0.2 (2023-11-17)

- 1.0.1 did not deploy correctly 1.0.2 fixes that.

## 1.0.1 (2023-11-17)

BUG FIXES:

- **netapp-ontap_name_services_dns_resource**: Fixed and Documented Import ([#63](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/63))
- **netapp-ontap_cluster_data_source**, **netapp-ontap_snapmirrors_data_source**, **netapp-ontap_networking_ip_route_resource** and **netapp-ontap_sotrage_volume_resource**: Fix documentation ([#70](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/70))
- **netapp-ontap_name_services_ldap_resource**: Fixed and Document with the version check and workflow ([#163](https://github.com/NetApp/terraform-provider-netapp-ontap/issues/163))

## 1.0.0 (2023-11-06)

FEATURES:

- **New Data Source:** `netapp-ontap_cluster_data_source`
- **New Data Source:** `netapp-ontap_cluster_licensing_license_data_source`
- **New Data Source:** `netapp-ontap_cluster_licensing_licenses_data_source`
- **New Data Source:** `netapp-ontap_cluster_schedule_data_source`
- **New Data Source:** `netapp-ontap_cluster_schedules_data_source`
- **New Data Source:** `netapp-ontap_ip_interface_data_source`
- **New Data Source:** `netapp-ontap_ip_interfaces_data_source`
- **New Data Source:** `netapp-ontap_name_services_dns_data_source`
- **New Data Source:** `netapp-ontap_name_services_dnss_data_source`
- **New Data Source:** `netapp-ontap_networking_ip_route_data_source`
- **New Data Source:** `netapp-ontap_networking_ip_routes_data_source`
- **New Data Source:** `netapp-ontap_protcols_nfs_service_data_source`
- **New Data Source:** `netapp-ontap_protcols_nfs_services_data_source`
- **New Data Source:** `netapp-ontap_protocols_nfs_export_policies_data_source`
- **New Data Source:** `netapp-ontap_protocols_nfs_export_policy_data_source`
- **New Data Source:** `netapp-ontap_protocols_nfs_export_policy_rule_data_source`
- **New Data Source:** `netapp-ontap_snapmirror_policies_data_source`
- **New Data Source:** `netapp-ontap_snapmirror_policy_data_source`
- **New Data Source:** `netapp-ontap_storage_aggregate_data_source`
- **New Data Source:** `netapp-ontap_storage_aggregates_data_source`
- **New Data Source:** `netapp-ontap_storage_snapshot_policies_data_source`
- **New Data Source:** `netapp-ontap_storage_snapshot_policy_data_source`
- **New Data Source:** `netapp-ontap_storage_volume_data_source`
- **New Data Source:** `netapp-ontap_storage_volumes_data_source`
- **New Data Source:** `netapp-ontap_storage_volume_snapshot_data_source`
- **New Data Source:** `netapp-ontap_svm_data_source`
- **New Data Source:** `netapp-ontap_svms_data_source`
- **New Resource:** `netapp-ontap_cluster_licensing_license_resource`
- **New Resource:** `netapp-ontap_cluster_schedule_resource`
- **New Resource:** `netapp-ontap_networking_ip_interface_resource`
- **New Resource:** `netapp-ontap_name_services_dns_resource`
- **New Resource:** `netapp-ontap_networking_ip_route_resource`
- **New Resource:** `netapp-ontap_protocols_nfs_export_policy_resource`
- **New Resource:** `netapp-ontap_protocols_nfs_export_policy_rule_resource`
- **New Resource:** `netapp-ontap_snapmirror_resource`
- **New Resource:** `netapp-ontap_snapmirror_policy_resource`
- **New Resource:** `netapp-ontap_storage_aggregate_resource`
- **New Resource:** `netapp-ontap_storage_snapshot_policy_resource`
- **New Resource:** `netapp-ontap_storage_volume_resource`
- **New Resource:** `netapp-ontap_storage_volume_snapshot_resource`
- **New Resource:** `netapp-ontap_svm_resource`
