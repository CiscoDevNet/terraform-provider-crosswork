resource "crosswork_config_template_jobs" "example" {
  template_name = crosswork_config_templates.example.name
  version       = crosswork_config_templates.example.version
  trigger       = sha256(crosswork_config_templates.example.configlet)
  devices = {
    "build-router-1" = {
      variables = [
        { name = "loopback_number", value = "99" },
        { name = "network_role", value = "lab" },
      ]
    }
    "build-router-2" = {
      variables = [
        { name = "loopback_number", value = "100" },
        { name = "network_role", value = "core" },
      ]
    }
  }
}
