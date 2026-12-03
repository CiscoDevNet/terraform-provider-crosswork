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
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	cw "github.com/netascode/go-crosswork"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc
func TestAccCwAssignDevicesToDataGateway(t *testing.T) {
	if os.Getenv("CLUSTER") == "" {
		t.Skip("skipping test, set environment variable CLUSTER")
	}
	var checks []resource.TestCheckFunc

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwAssignDevicesToDataGatewayPrerequisitesConfig + testAccCwAssignDevicesToDataGatewayConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:            "crosswork_assign_devices_to_data_gateway.test",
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

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
const testAccCwAssignDevicesToDataGatewayPrerequisitesConfig = `
data "crosswork_data_gateway_instances" "assign_test" {}

resource "crosswork_data_gateway_pools" "assign_test" {
  name          = "cwtest-gen-assign-pool"
  virtual_ips   = ["172.16.34.198"]
  prefix_length = 24
  instances = [[for instance in data.crosswork_data_gateway_instances.assign_test.items : instance.id if instance.name == sort([for i in data.crosswork_data_gateway_instances.assign_test.items : i.name])[0]][0]]
}

data "crosswork_network_devices" "assign_test" {
  id = "build-router-1"
}

`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
func testAccCwAssignDevicesToDataGatewayConfig_minimum() string {
	config := `resource "crosswork_assign_devices_to_data_gateway" "test" {` + "\n"
	config += `	data_gateway_id = crosswork_data_gateway_pools.assign_test.data_gateway_ids[0]` + "\n"
	config += `	devices = [data.crosswork_network_devices.assign_test.id]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll
func testAccCwAssignDevicesToDataGatewayConfig_all() string {
	config := `resource "crosswork_assign_devices_to_data_gateway" "test" {` + "\n"
	config += `	data_gateway_id = crosswork_data_gateway_pools.assign_test.data_gateway_ids[0]` + "\n"
	config += `	devices = [data.crosswork_network_devices.assign_test.id]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Written by hand: acceptance tests that the generated test cannot express. The generator keeps everything below the last template section.

// Uses real devices because a throwaway device is copied into NSO by Crosswork and comes back after the delete.
// Needs a Crosswork with no pool, a free Data Gateway instance (the `CLUSTER` tag) and two onboarded devices that are not
// attached to a data gateway. Attaching a device brings it admin up; the destroy detaches it and takes it admin down.

const (
	cdgDeviceA = "build-router-1"
	cdgDeviceB = "build-router-2"
)

const cdgMembersPrerequisites = `
data "crosswork_data_gateway_instances" "members" {}

resource "crosswork_data_gateway_pools" "members" {
  name          = "cwtest-gen-attach-members"
  virtual_ips   = ["172.16.34.198"]
  prefix_length = 24
  instances = [[for instance in data.crosswork_data_gateway_instances.members.items : instance.id if instance.name == sort([for i in data.crosswork_data_gateway_instances.members.items : i.name])[0]][0]]
}
`

func cdgConfig(devices ...string) string {
	quoted := make([]string, len(devices))
	for i, d := range devices {
		quoted[i] = fmt.Sprintf("%q", d)
	}
	return cdgMembersPrerequisites + `
resource "crosswork_assign_devices_to_data_gateway" "test" {
  data_gateway_id = crosswork_data_gateway_pools.members.data_gateway_ids[0]
  devices         = [` + strings.Join(quoted, ", ") + `]
}
`
}

// skipWithoutCdgDevices reads the cluster, so it runs in PreCheck, which only runs when TF_ACC is set.
func skipWithoutCdgDevices(t *testing.T) {
	c := testDeviceClient(t)
	found, err := lookupDevices(c, []string{cdgDeviceA, cdgDeviceB})
	if err != nil {
		t.Skipf("the cluster has no %s and %s: %v", cdgDeviceA, cdgDeviceB, err)
	}
	for _, d := range found {
		if d.Gateway != "" {
			t.Skipf("%s is attached to a data gateway already", d.Name)
		}
	}
}

func cdgMembers(want ...string) resource.TestCheckFunc {
	sort.Strings(want)
	return func(s *terraform.State) error {
		pool := s.RootModule().Resources["crosswork_data_gateway_pools.members"]
		if pool == nil {
			return fmt.Errorf("the pool is not in the state")
		}
		members, err := attachedDevices(testDeviceClientNoT(), pool.Primary.Attributes["data_gateway_ids.0"])
		if err != nil {
			return err
		}
		var got []string
		for n := range members {
			got = append(got, n)
		}
		sort.Strings(got)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			return fmt.Errorf("the data gateway holds %v, want %v", got, want)
		}
		return nil
	}
}

// Members are added and removed. The main test only assigns the set once.
func TestAccCwAssignDevicesToDataGatewayMembers(t *testing.T) {
	if os.Getenv("CLUSTER") == "" {
		t.Skip("skipping test, set environment variable CLUSTER")
	}
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: cdgConfig(cdgDeviceA),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("crosswork_assign_devices_to_data_gateway.test", "devices.#", "1"),
			cdgMembers(cdgDeviceA),
		),
	})
	steps = append(steps, resource.TestStep{
		Config: cdgConfig(cdgDeviceA, cdgDeviceB),
		Check:  cdgMembers(cdgDeviceA, cdgDeviceB),
	})
	steps = append(steps, resource.TestStep{
		Config: cdgConfig(cdgDeviceB),
		Check:  cdgMembers(cdgDeviceB),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t); skipWithoutCdgDevices(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// testDeviceClientNoT is testDeviceClient for a check function, which has no *testing.T.
func testDeviceClientNoT() *cw.Client {
	c, err := registeredClient(os.Getenv("CW_URL"), os.Getenv("CW_USERNAME"), os.Getenv("CW_PASSWORD"), true, 3, "test")
	if err != nil {
		panic(err)
	}
	return c
}
