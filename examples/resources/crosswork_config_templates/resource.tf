resource "crosswork_config_templates" "example" {
  name         = "cwtest-loopback"
  description  = "Loopback with a description"
  notes        = "Initial version"
  tags         = ["lab"]
  category     = "DEVICE"
  device_types = ["Cisco IOS XRv 9000 Router"]
  version      = 1
  configlet    = file("${path.module}/loopback.vm")
  variables = [
    {
      name         = "loopback_number"
      display_name = "Loopback number"
      description  = "Number of the loopback"
      type         = "integer"
      value        = "99"
      mandatory    = true
    },
    {
      name    = "network_role"
      type    = "dropdown"
      options = ["lab", "core"]
      value   = "lab"
    },
  ]
}
