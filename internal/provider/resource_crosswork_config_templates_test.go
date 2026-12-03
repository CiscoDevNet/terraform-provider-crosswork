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

// The template is a read template (show commands), so applying it changes nothing on a device.
func TestAccCwConfigTemplates(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_templates.test", "name", "cwtest-ct-acc"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_templates.test", "category", "DEVICE"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_templates.test", "version", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_templates.test", "variables.#", "2"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_templates.test", "variables.0.display_name", "Number"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_config_templates.test", "variables.1.options.0", "lab"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccCwConfigTemplatesConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccCwConfigTemplatesConfig(1, "first"),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:            "crosswork_config_templates.test",
		ImportState:             true,
		ImportStateId:           "cwtest-ct-acc",
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"variables"},
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// A higher version adds a version of the template, and the same plan shows no difference afterwards. The main test stays on
// version 1.
func TestAccCwConfigTemplatesLifecycle(t *testing.T) {
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwConfigTemplatesConfig(1, "first"),
		Check:  resource.TestCheckResourceAttr("crosswork_config_templates.test", "version", "1"),
	})
	steps = append(steps, resource.TestStep{
		Config: testAccCwConfigTemplatesConfig(2, "second"),
		Check:  resource.TestCheckResourceAttr("crosswork_config_templates.test", "version", "2"),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func testAccCwConfigTemplatesConfig_minimum() string {
	return `
resource "crosswork_config_templates" "test" {
  name      = "cwtest-ct-acc"
  configlet = "show clock\n"
}
`
}

func testAccCwConfigTemplatesConfig(version int, notes string) string {
	return fmt.Sprintf(`
resource "crosswork_config_templates" "test" {
  name          = "cwtest-ct-acc"
  description   = "Acceptance test"
  tags          = ["cwtest"]
  device_types  = ["Cisco IOS XRv 9000 Router"]
  read_template = true
  version       = %d
  notes         = %q
  configlet     = "show clock\n"
  variables = [
    {
      name         = "n"
      display_name = "Number"
      description  = "A number"
      type         = "integer"
      value        = "99"
      mandatory    = true
    },
    {
      name    = "d"
      type    = "dropdown"
      options = ["lab", "core"]
      value   = "lab"
    },
  ]
}
`, version, notes)
}
