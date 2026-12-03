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

const testAccCwConfigTemplateJobsPrerequisitesConfig = `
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

// Deploys a read template (show clock) to build-router-1 and build-router-2 (IOS XR, NSO provider, synced with NSO), which are always
// onboarded; the deploy changes nothing on them, and the test neither creates nor deletes them. The resource has no import.
func TestAccCwConfigTemplateJobs(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_template_jobs.test", "template_name", "cwtest-ct-job-acc"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_template_jobs.test", "trigger", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_template_jobs.test", "deployment_timeout", "300"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_template_jobs.test", "devices.%", "2"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_template_jobs.test", "devices.build-router-1.variables.0.value", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_template_jobs.test", "devices.build-router-2.variables.0.value", "2"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccCwConfigTemplateJobsPrerequisitesConfig + testAccCwConfigTemplateJobsConfig_minimum(),
			Check:  resource.TestCheckResourceAttr("crosswork_config_template_jobs.test", "deployment_timeout", "900"),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccCwConfigTemplateJobsPrerequisitesConfig + testAccCwConfigTemplateJobsConfig("2", "1"),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// A later change deploys only what changed: one changed device value deploys that device alone, a trigger moved from one
// value to another deploys both devices. The main test deploys once, so it cannot show which devices a later change deploys.
func TestAccCwConfigTemplateJobsLifecycle(t *testing.T) {
	const job = "crosswork_config_template_jobs.test"
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwConfigTemplateJobsPrerequisitesConfig + testAccCwConfigTemplateJobsConfig("2", "1"),
		Check:  resource.TestCheckResourceAttr(job, "devices.%", "2"),
	})
	steps = append(steps, resource.TestStep{
		Config: testAccCwConfigTemplateJobsPrerequisitesConfig + testAccCwConfigTemplateJobsConfig("3", "1"),
		Check:  resource.TestCheckResourceAttr(job, "devices.build-router-2.variables.0.value", "3"),
	})
	steps = append(steps, resource.TestStep{
		Config: testAccCwConfigTemplateJobsPrerequisitesConfig + testAccCwConfigTemplateJobsConfig("3", "2"),
		Check:  resource.TestCheckResourceAttr(job, "trigger", "2"),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func testAccCwConfigTemplateJobsConfig_minimum() string {
	return `
resource "crosswork_config_template_jobs" "test" {
  template_name = crosswork_config_templates.test.name
  devices = {
    "build-router-1" = { variables = [{ name = "n", value = "1" }] }
    "build-router-2" = { variables = [{ name = "n", value = "1" }] }
  }
}
`
}

func testAccCwConfigTemplateJobsConfig(value2, trigger string) string {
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
`, trigger, value2)
}
