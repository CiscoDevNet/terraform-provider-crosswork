resource "crosswork_config_backup_jobs" "example" {
  name               = "cwtest-backup"
  start_at_time      = "2030-01-01T10:00:00Z"
  repeat_every_hours = 4
  devices            = ["cwtest-device"]
}
