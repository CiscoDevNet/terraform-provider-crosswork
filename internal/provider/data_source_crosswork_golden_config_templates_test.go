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

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDataSourceCwGoldenConfigTemplates(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_golden_config_templates.test", "name", "cwtest-isis"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_golden_config_templates.test", "config", "isis {{ isis_password }}"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_golden_config_templates.test", "vendor", "Cisco Systems"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_golden_config_templates.test", "software_type", "IOS XR"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_golden_config_templates.test", "description", "NTP servers"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_golden_config_templates.test", "variables.0.name", "ntp_server"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_golden_config_templates.test", "variables.0.value", "10.1.1.2"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceCwGoldenConfigTemplatesConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

func testAccDataSourceCwGoldenConfigTemplatesConfig() string {
	config := `resource "crosswork_golden_config_templates" "test" {` + "\n"
	config += `	name = "cwtest-isis"` + "\n"
	config += `	config = "isis {{ isis_password }}"` + "\n"
	config += `	vendor = "Cisco Systems"` + "\n"
	config += `	software_type = "IOS XR"` + "\n"
	config += `	product_series = ["Cisco XRv 9000 Series Virtual Routers"]` + "\n"
	config += `	description = "NTP servers"` + "\n"
	config += `	variables = [{` + "\n"
	config += `		name = "ntp_server"` + "\n"
	config += `		type = "STRING"` + "\n"
	config += `		value = "10.1.1.2"` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "crosswork_golden_config_templates" "test" {
			id = crosswork_golden_config_templates.test.id
		}
	`
	return config
}
