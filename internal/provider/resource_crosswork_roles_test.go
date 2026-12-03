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
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCwRoles(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_roles.test", "name", "cwtest-role"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_roles.test", "api_permissions.%", "3"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_roles.test", "api_permissions.cw-fault-events-api", "RW"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_roles.test", "api_permissions.nso-fp-dep-mngr", "RWD"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_roles.test", "api_permissions.inventory_cwinventory", "R"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_roles.test", "task_permissions.#", "3"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{ // read-only grants are stored with POST next to GET; they must still read back as R
			Config: testAccCwRolesConfig_minimum(),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("crosswork_roles.test", "api_permissions.inventory_cwinventory", "R"),
			),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccCwRolesConfig(false),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:      "crosswork_roles.test",
		ImportState:       true,
		ImportStateId:     "cwtest-role",
		ImportStateVerify: true,
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// Grants are widened and then narrowed again: the task goes first, then the API is narrowed, an order the controller
// imposes. The main test only widens (minimum to all), so it never narrows a grant.
func TestAccCwRolesLifecycle(t *testing.T) {
	const res = "crosswork_roles.test"
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwRolesConfig(false),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "api_permissions.inventory_cwinventory", "R"),
			resource.TestCheckResourceAttr(res, "task_permissions.#", "3"),
		),
	})
	steps = append(steps, resource.TestStep{
		Config: testAccCwRolesConfig(true),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "api_permissions.inventory_cwinventory", "RW"),
			resource.TestCheckResourceAttr(res, "task_permissions.#", "4"),
		),
	})
	steps = append(steps, resource.TestStep{
		Config: testAccCwRolesConfig(false),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "api_permissions.inventory_cwinventory", "R"),
			resource.TestCheckResourceAttr(res, "task_permissions.#", "3"),
		),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func testAccCwRolesConfig_minimum() string {
	return `
resource "crosswork_roles" "test" {
  name = "cwtest-role"
  api_permissions = {
    "inventory_cwinventory" = "R"
  }
}
`
}

func testAccCwRolesConfig(more bool) string {
	inventory := "R"
	tasks := `"id_export_audit_logs_access", "id_view_audit_logs_access", "id_nso_fp_deployment_management"`
	if more {
		inventory = "RW"
		tasks += `, "id_provisioning"`
	}
	config := `resource "crosswork_roles" "test" {` + "\n"
	config += `	name = "cwtest-role"` + "\n"
	config += `	api_permissions = {` + "\n"
	config += `		"cw-fault-events-api"   = "RW"` + "\n"
	config += `		"nso-fp-dep-mngr"       = "RWD"` + "\n"
	config += `		"inventory_cwinventory" = "` + inventory + `"` + "\n"
	config += `	}` + "\n"
	config += `	task_permissions = [` + tasks + `]` + "\n"
	config += `}` + "\n"
	return config
}
