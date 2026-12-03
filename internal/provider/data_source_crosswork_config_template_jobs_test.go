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
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Deploys a read template (show clock) to build-router-1 and build-router-2, as the resource test does.
func TestAccDataSourceCwConfigTemplateJobs(t *testing.T) {
	const ds = "data.crosswork_config_template_jobs.test"
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr(ds, "status", "SUCCESS"))
	checks = append(checks, resource.TestCheckResourceAttr(ds, "devices.#", "2"))
	checks = append(checks, resource.TestCheckResourceAttr(ds, "devices.0.status", "SUCCESS"))
	checks = append(checks, resource.TestMatchResourceAttr(ds, "job_id", regexp.MustCompile(`^cwtest-ct-job-acc_DeployJob_`)))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceCwConfigTemplateJobsPrerequisitesConfig + testAccDataSourceCwConfigTemplateJobsConfig("2", "1"),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// The data source lists the devices of the last job only: one changed value deploys one device, a trigger moved from one
// value to another deploys both. The main test reads the first job, which holds both devices, so it cannot show a later job
// that holds one.
func TestAccDataSourceCwConfigTemplateJobsLifecycle(t *testing.T) {
	const ds = "data.crosswork_config_template_jobs.test"
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccDataSourceCwConfigTemplateJobsPrerequisitesConfig + testAccDataSourceCwConfigTemplateJobsConfig("2", "1"),
		Check:  resource.TestCheckResourceAttr(ds, "devices.#", "2"),
	})
	steps = append(steps, resource.TestStep{
		Config: testAccDataSourceCwConfigTemplateJobsPrerequisitesConfig + testAccDataSourceCwConfigTemplateJobsConfig("3", "1"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(ds, "devices.#", "1"),
			resource.TestCheckResourceAttr(ds, "devices.0.device", "build-router-2"),
		),
	})
	steps = append(steps, resource.TestStep{
		Config: testAccDataSourceCwConfigTemplateJobsPrerequisitesConfig + testAccDataSourceCwConfigTemplateJobsConfig("3", "2"),
		Check:  resource.TestCheckResourceAttr(ds, "devices.#", "2"),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

const testAccDataSourceCwConfigTemplateJobsPrerequisitesConfig = `
resource "crosswork_config_templates" "test" {
  name          = "cwtest-ct-job-acc"
  tags          = ["cwtest"]
  read_template = true
  configlet     = "show clock\n"
  variables = [
    { name = "n", type = "integer", value = "1" },
  ]
}
`

func testAccDataSourceCwConfigTemplateJobsConfig(value2, trigger string) string {
	return fmt.Sprintf(`
resource "crosswork_config_template_jobs" "test" {
  template_name      = crosswork_config_templates.test.name
  trigger            = %q
  deployment_timeout = 300
  devices = {
    "build-router-1" = { variables = [{ name = "n", value = "1" }] }
    "build-router-2" = { variables = [{ name = "n", value = %q }] }
  }
}

data "crosswork_config_template_jobs" "test" {
  id         = crosswork_config_templates.test.name
  depends_on = [crosswork_config_template_jobs.test]
}
`, trigger, value2)
}
