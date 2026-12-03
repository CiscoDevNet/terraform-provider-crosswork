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
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSource
func TestAccDataSourceCwConfigPreferences(t *testing.T) {
	if os.Getenv("SETTINGS") == "" {
		t.Skip("skipping test, set environment variable SETTINGS")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "timeout", "120"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "max_backup_versions", "12"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "max_backup_retention_days", "14"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "alarm_threshold", "6"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "job_retention_days", "8"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "backup_on_device_add", "false"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "backup_on_config_change", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "hold_off_timer", "120"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "copy_using_ems", "false"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "syslog_and_traps", "false"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_config_preferences.test", "synchronize_with_nso", "true"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceCwConfigPreferencesConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig
func testAccDataSourceCwConfigPreferencesConfig() string {
	config := `resource "crosswork_config_preferences" "test" {` + "\n"
	config += `	timeout = 120` + "\n"
	config += `	max_backup_versions = 12` + "\n"
	config += `	max_backup_retention_days = 14` + "\n"
	config += `	alarm_threshold = 6` + "\n"
	config += `	job_retention_days = 8` + "\n"
	config += `	backup_on_device_add = false` + "\n"
	config += `	backup_on_config_change = true` + "\n"
	config += `	hold_off_timer = 120` + "\n"
	config += `	copy_using_ems = false` + "\n"
	config += `	syslog_and_traps = false` + "\n"
	config += `	synchronize_with_nso = true` + "\n"
	config += `}` + "\n"

	config += `
		data "crosswork_config_preferences" "test" {
			depends_on = [crosswork_config_preferences.test]
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig
