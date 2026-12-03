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
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDataSourceCwConfigTemplates(t *testing.T) {
	const ds = "data.crosswork_config_templates.test"
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr(ds, "name", "cwtest-ct-acc"))
	checks = append(checks, resource.TestCheckResourceAttr(ds, "read_template", "true"))
	checks = append(checks, resource.TestCheckResourceAttr(ds, "variables.#", "2"))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceCwConfigTemplatesConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

func testAccDataSourceCwConfigTemplatesConfig() string {
	return `
resource "crosswork_config_templates" "test" {
  name          = "cwtest-ct-acc"
  description   = "Acceptance test"
  tags          = ["cwtest"]
  device_types  = ["Cisco IOS XRv 9000 Router"]
  read_template = true
  version       = 1
  notes         = "first"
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

data "crosswork_config_templates" "test" {
  id = crosswork_config_templates.test.name
}
`
}
