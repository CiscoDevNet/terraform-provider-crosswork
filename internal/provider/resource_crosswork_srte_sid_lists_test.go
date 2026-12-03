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

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc
func TestAccCwSRTESIDLists(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_srte_sid_lists.test", "name", "cwtest-sid-list"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_srte_sid_lists.test", "sids.0.index", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_srte_sid_lists.test", "sids.0.label", "16001"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwSRTESIDListsConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
func testAccCwSRTESIDListsConfig_minimum() string {
	config := `resource "crosswork_srte_sid_lists" "test" {` + "\n"
	config += `	name = "cwtest-sid-list"` + "\n"
	config += `	sids = [{` + "\n"
	config += `	  index = 1` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll
func testAccCwSRTESIDListsConfig_all() string {
	config := `resource "crosswork_srte_sid_lists" "test" {` + "\n"
	config += `	name = "cwtest-sid-list"` + "\n"
	config += `	sids = [{` + "\n"
	config += `	  index = 1` + "\n"
	config += `	  label = 16001` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Written by hand: acceptance tests that the generated test cannot express. The generator keeps everything below the last template section.

// The entries change in place (a label, an added entry, an IPv4 entry, a removed entry) and a new name replaces the list, which
// NSO accepts at once because a SID list has no plan and no zombie state. A SID list is only NSO configuration until a policy
// uses it, so no device is involved.

// A SID changes, is added and is replaced by an address in place, and a new name replaces the list. The main test sets the
// list once.
func TestAccCwSRTESIDListsLifecycle(t *testing.T) {
	const res = "crosswork_srte_sid_lists.test"
	config := func(name, sids string) string {
		return `resource "crosswork_srte_sid_lists" "test" {
  name = "` + name + `"
  sids = [` + sids + `]
}
`
	}
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{Config: config("cwtest-sid-life", `{ index = 1, label = 16001 }, { index = 2, label = 16002 }`), Check: resource.TestCheckResourceAttr(res, "sids.#", "2")})
	steps = append(steps, resource.TestStep{Config: config("cwtest-sid-life", `{ index = 1, label = 16001 }, { index = 2, label = 16009 }`), Check: resource.TestCheckResourceAttr(res, "sids.1.label", "16009")})
	steps = append(steps, resource.TestStep{Config: config("cwtest-sid-life", `{ index = 1, label = 16001 }, { index = 2, label = 16009 }, { index = 3, address = "192.0.2.10" }`), Check: resource.TestCheckResourceAttr(res, "sids.2.address", "192.0.2.10")})
	steps = append(steps, resource.TestStep{Config: config("cwtest-sid-life", `{ index = 1, label = 16001 }, { index = 2, address = "192.0.2.10" }`), Check: resource.TestCheckResourceAttr(res, "sids.#", "2")})
	steps = append(steps, resource.TestStep{Config: config("cwtest-sid-life-b", `{ index = 1, label = 16001 }, { index = 2, address = "192.0.2.10" }`), Check: resource.TestCheckResourceAttr(res, "name", "cwtest-sid-life-b")})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}
