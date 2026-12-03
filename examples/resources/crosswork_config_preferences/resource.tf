resource "crosswork_config_preferences" "example" {
  timeout                   = 120
  max_backup_versions       = 12
  max_backup_retention_days = 14
  alarm_threshold           = 6
  job_retention_days        = 8
  backup_on_device_add      = false
  backup_on_config_change   = true
  hold_off_timer            = 120
  copy_using_ems            = false
  syslog_and_traps          = false
  synchronize_with_nso      = true
}
