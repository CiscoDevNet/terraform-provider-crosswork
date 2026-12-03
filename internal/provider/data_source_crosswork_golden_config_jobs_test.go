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

// Applies a template to build-router-1 and build-router-2, as the resource test does.
func TestAccDataSourceCwGoldenConfigJobs(t *testing.T) {
	const ds, one = "data.crosswork_golden_config_jobs.test", "data.crosswork_golden_config_jobs.one"
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr(ds, "id", "cwtest-gc-acc"))
	checks = append(checks, resource.TestCheckResourceAttrPair(ds, "template_id", "crosswork_golden_config_templates.test", "template_id"))
	checks = append(checks, resource.TestCheckResourceAttr(ds, "devices.#", "2"))
	checks = append(checks, resource.TestCheckTypeSetElemNestedAttrs(ds, "devices.*", map[string]string{"device_name": "build-router-1"}))
	checks = append(checks, resource.TestCheckTypeSetElemNestedAttrs(ds, "devices.*", map[string]string{"device_name": "build-router-2"}))
	checks = append(checks, resource.TestCheckResourceAttrSet(ds, "devices.0.device_uuid"))
	checks = append(checks, resource.TestCheckResourceAttrSet(ds, "devices.0.application_name"))
	checks = append(checks, resource.TestCheckResourceAttrSet(ds, "devices.0.conformant"))
	// the optional `device` narrows the list to one device
	checks = append(checks, resource.TestCheckResourceAttr(one, "devices.#", "1"))
	checks = append(checks, resource.TestCheckResourceAttr(one, "devices.0.device_name", "build-router-1"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceCwGoldenConfigJobsPrerequisitesConfig + testAccDataSourceCwGoldenConfigJobsConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

const testAccDataSourceCwGoldenConfigJobsPrerequisitesConfig = `
resource "crosswork_golden_config_global_variables" "test" {
  name  = "cwtest_gc_desc"
  value = "global-value"
}

resource "crosswork_golden_config_templates" "test" {
  name           = "cwtest-gc-acc"
  vendor         = "Cisco Systems"
  software_type  = "IOS XR"
  product_series = ["Cisco XRv 9000 Series Virtual Routers"]
  tags           = ["cwtest"]
  config         = "interface Loopback99\n description {{ cwtest_gc_desc }}\n"
  depends_on     = [crosswork_golden_config_global_variables.test]
}
`

func testAccDataSourceCwGoldenConfigJobsConfig() string {
	return `
resource "crosswork_golden_config_jobs" "test" {
  template_name      = crosswork_golden_config_templates.test.name
  template_config_id = crosswork_golden_config_templates.test.config_id
  vendor             = "Cisco Systems"
  product_series     = "Cisco XRv 9000 Series Virtual Routers"
  mop                = "Default Golden Config - Cisco"
  tags               = ["cwtest"]
  trigger            = "1"
  devices = {
    "build-router-1" = {}
    "build-router-2" = {}
  }
}

data "crosswork_golden_config_jobs" "test" {
  id         = crosswork_golden_config_templates.test.name
  depends_on = [crosswork_golden_config_jobs.test]
}

data "crosswork_golden_config_jobs" "one" {
  id         = crosswork_golden_config_templates.test.name
  device     = "build-router-1"
  depends_on = [crosswork_golden_config_jobs.test]
}
`
}
