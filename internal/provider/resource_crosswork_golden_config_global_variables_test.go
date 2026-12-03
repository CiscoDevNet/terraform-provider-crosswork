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
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCwGoldenConfigGlobalVariables(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_golden_config_global_variables.test", "name", "cwtest_gc_var"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_golden_config_global_variables.test", "type", "STRING"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_golden_config_global_variables.test", "value", "cisco"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccCwGoldenConfigGlobalVariablesConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccCwGoldenConfigGlobalVariablesConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:            "crosswork_golden_config_global_variables.test",
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{},
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func testAccCwGoldenConfigGlobalVariablesConfig_minimum() string {
	config := `resource "crosswork_golden_config_global_variables" "test" {` + "\n"
	config += `	name = "cwtest_gc_var"` + "\n"
	config += `	value = "cisco"` + "\n"
	config += `}` + "\n"
	return config
}

func testAccCwGoldenConfigGlobalVariablesConfig_all() string {
	config := `resource "crosswork_golden_config_global_variables" "test" {` + "\n"
	config += `	name = "cwtest_gc_var"` + "\n"
	config += `	type = "STRING"` + "\n"
	config += `	value = "cisco"` + "\n"
	config += `}` + "\n"
	return config
}
