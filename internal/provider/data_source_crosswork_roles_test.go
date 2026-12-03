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

func TestAccDataSourceCwRoles(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_roles.test", "name", "cwtest-role"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_roles.test", "api_permissions.cw-fault-events-api", "RW"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_roles.test", "api_permissions.inventory_cwinventory", "R"))
	checks = append(checks, resource.TestCheckResourceAttr("data.crosswork_roles.test", "task_permissions.#", "3"))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceCwRolesConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

func testAccDataSourceCwRolesConfig() string {
	return `
resource "crosswork_roles" "test" {
  name = "cwtest-role"
  api_permissions = {
    "cw-fault-events-api"   = "RW"
    "nso-fp-dep-mngr"       = "RWD"
    "inventory_cwinventory" = "R"
  }
  task_permissions = ["id_export_audit_logs_access", "id_view_audit_logs_access", "id_nso_fp_deployment_management"]
}

data "crosswork_roles" "test" {
  id = crosswork_roles.test.id
}
`
}
