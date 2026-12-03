// Copyright © 2026 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	https://mozilla.org/MPL/2.0/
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
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testAccCwGoldenConfigJobsPrerequisitesConfig = `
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

// Applies a template to build-router-1 and build-router-2 (IOS XR, NSO provider, synced with NSO), which are always onboarded;
// the test neither creates nor deletes them. The resource has no import.
func TestAccCwGoldenConfigJobs(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_golden_config_jobs.test", "template_name", "cwtest-gc-acc"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_golden_config_jobs.test", "vendor", "Cisco Systems"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_golden_config_jobs.test", "product_series", "Cisco XRv 9000 Series Virtual Routers"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_golden_config_jobs.test", "mop", "Default Golden Config - Cisco"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_golden_config_jobs.test", "trigger", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_golden_config_jobs.test", "devices.%", "2"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccCwGoldenConfigJobsPrerequisitesConfig + testAccCwGoldenConfigJobsConfig_minimum(),
			Check:  resource.TestCheckResourceAttr("crosswork_golden_config_jobs.test", "deployment_timeout", "900"),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccCwGoldenConfigJobsPrerequisitesConfig + testAccCwGoldenConfigJobsConfig("{}", "1"),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// A device variable is set and removed again, and a trigger moved from one value to another runs the job again. The main
// test applies the job once with no device variable and never moves the trigger between two values.
func TestAccCwGoldenConfigJobsLifecycle(t *testing.T) {
	const job = "crosswork_golden_config_jobs.test"
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwGoldenConfigJobsPrerequisitesConfig + testAccCwGoldenConfigJobsConfig("{}", "1"),
		Check:  resource.TestCheckResourceAttr(job, "devices.%", "2"),
	})
	steps = append(steps, resource.TestStep{
		Config: testAccCwGoldenConfigJobsPrerequisitesConfig + testAccCwGoldenConfigJobsConfig(`{ variables = [{ name = "cwtest_gc_desc", value = "device-value" }] }`, "2"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(job, "trigger", "2"),
			resource.TestCheckResourceAttr(job, "devices.build-router-2.variables.0.value", "device-value"),
		),
	})
	steps = append(steps, resource.TestStep{
		Config: testAccCwGoldenConfigJobsPrerequisitesConfig + testAccCwGoldenConfigJobsConfig("{}", "2"),
		Check:  resource.TestCheckResourceAttr(job, "devices.build-router-2.variables.#", "0"),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func testAccCwGoldenConfigJobsConfig_minimum() string {
	return `
resource "crosswork_golden_config_jobs" "test" {
  template_name      = crosswork_golden_config_templates.test.name
  template_config_id = crosswork_golden_config_templates.test.config_id
  vendor             = "Cisco Systems"
  product_series     = "Cisco XRv 9000 Series Virtual Routers"
  mop                = "Default Golden Config - Cisco"
  devices = {
    "build-router-1" = {}
    "build-router-2" = {}
  }
}
`
}

func testAccCwGoldenConfigJobsConfig(device2 string, trigger string) string {
	return fmt.Sprintf(`
resource "crosswork_golden_config_jobs" "test" {
  template_name      = crosswork_golden_config_templates.test.name
  template_config_id = crosswork_golden_config_templates.test.config_id
  vendor             = "Cisco Systems"
  product_series     = "Cisco XRv 9000 Series Virtual Routers"
  mop                = "Default Golden Config - Cisco"
  tags               = ["cwtest"]
  trigger            = %q
  devices = {
    "build-router-1" = {}
    "build-router-2" = %s
  }
}
`, trigger, device2)
}
