// Copyright © 2026 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc
func TestAccCwConfigBackupJobs(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_backup_jobs.test", "name", "cwtest-backup"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_backup_jobs.test", "start_at_time", "2030-01-01T10:00:00Z"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_backup_jobs.test", "repeat_every_hours", "4"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwConfigBackupJobsPrerequisitesConfig + testAccCwConfigBackupJobsConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
const testAccCwConfigBackupJobsPrerequisitesConfig = `
resource "crosswork_credential_profiles" "backup_test" {
  profile = "cwtest-gen-backup-profile"
  credentials = [
    {
      type      = "ROBOT_USERPASS_SSH"
      user_name = "cwtest"
      password  = "Cwtest-Password-1"
    }
  ]
}

resource "crosswork_network_devices" "backup_test" {
  name               = "cwtest-gen-backup-device"
  host_name          = "cwtest-gen-backup-device"
  credential_profile = crosswork_credential_profiles.backup_test.id
  software_type      = "IOS XR"
  capabilities       = ["YANG_CLI"]
  connectivity = [{
    protocol      = "ROBOT_MSVC_TRANS_SSH"
    ip_address    = "192.0.2.245"
    prefix_length = 24
    port          = 22
  }]

  # Crosswork can move the admin state itself: an embedded data gateway pool attaches a new device and brings it up
  lifecycle {
    ignore_changes = [admin_state]
  }
}

`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
func testAccCwConfigBackupJobsConfig_minimum() string {
	config := `resource "crosswork_config_backup_jobs" "test" {` + "\n"
	config += `	name = "cwtest-backup"` + "\n"
	config += `	start_at_time = "2030-01-01T10:00:00Z"` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll
func testAccCwConfigBackupJobsConfig_all() string {
	config := `resource "crosswork_config_backup_jobs" "test" {` + "\n"
	config += `	name = "cwtest-backup"` + "\n"
	config += `	start_at_time = "2030-01-01T10:00:00Z"` + "\n"
	config += `	repeat_every_hours = 4` + "\n"
	config += `	devices = [crosswork_network_devices.backup_test.id]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll
