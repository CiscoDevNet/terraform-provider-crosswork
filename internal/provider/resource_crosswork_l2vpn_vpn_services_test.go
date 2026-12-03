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
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc
func TestAccCwL2VPNVPNServices(t *testing.T) {
	if os.Getenv("L2VPN") == "" {
		t.Skip("skipping test, set environment variable L2VPN")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_id", "cwtest-l2"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_type", "ietf-vpn-common:vpws-evpn"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "evi_id", "3961"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "evi_source", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "evi_target", "2"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "service_assurance_profile_name", "Gold_L2VPN_ConfigProfile system"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "service_assurance_rule_name", "Rule-L2VPN-NM system"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "service_assurance_monitoring_state", "enable"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "service_assurance_preservation", "remove"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.multi_home_ethernet_segment_identifier", "00.11.22.33.44.55.66.77.88"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.sr_policy", "cwtest-policy"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.sr_policy_fallback", "disable"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.id", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.description", "cwtest access"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.interface_id", "GigabitEthernet0/0/0/9"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.encapsulation_type", "ietf-vpn-common:dot1q"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.cvlan_id", "3961"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.mtu", "1500"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.oam_md_name", "EVC3961"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.oam_md_level", "4"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.oam_maid", "3961"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.oam_mep_id", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.oam_message_period", "1s"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.oam_id_type", "number"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.oam_y1731_profiles.0.schedule_interval", "5"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_l2vpn_vpn_services.test", "vpn_nodes.0.vpn_network_accesses.0.oam_y1731_profiles.0.schedule_duration", "5"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwL2VPNVPNServicesPrerequisitesConfig + testAccCwL2VPNVPNServicesConfig_all(),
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
const testAccCwL2VPNVPNServicesPrerequisitesConfig = `
data "crosswork_network_devices" "vpn_test" {
  id = "build-router-1"
}

resource "crosswork_l2vpn_y1731_profiles" "vpn_test" {
  name = "cwtest-y1731"
  type = "delay"
}

`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
func testAccCwL2VPNVPNServicesConfig_minimum() string {
	config := `resource "crosswork_l2vpn_vpn_services" "test" {` + "\n"
	config += `	vpn_id = "cwtest-l2"` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll
func testAccCwL2VPNVPNServicesConfig_all() string {
	config := `resource "crosswork_l2vpn_vpn_services" "test" {` + "\n"
	config += `	vpn_id = "cwtest-l2"` + "\n"
	config += `	vpn_type = "ietf-vpn-common:vpws-evpn"` + "\n"
	config += `	evi_id = 3961` + "\n"
	config += `	evi_source = 1` + "\n"
	config += `	evi_target = 2` + "\n"
	config += `	service_assurance_profile_name = "Gold_L2VPN_ConfigProfile system"` + "\n"
	config += `	service_assurance_rule_name = "Rule-L2VPN-NM system"` + "\n"
	config += `	service_assurance_monitoring_state = "enable"` + "\n"
	config += `	service_assurance_preservation = "remove"` + "\n"
	config += `	vpn_nodes = [{` + "\n"
	config += `	  vpn_node_id = data.crosswork_network_devices.vpn_test.id` + "\n"
	config += `	  multi_home_ethernet_segment_identifier = "00.11.22.33.44.55.66.77.88"` + "\n"
	config += `	  sr_policy = "cwtest-policy"` + "\n"
	config += `	  sr_policy_fallback = "disable"` + "\n"
	config += `	  vpn_network_accesses = [{` + "\n"
	config += `		id = "1"` + "\n"
	config += `		description = "cwtest access"` + "\n"
	config += `		interface_id = "GigabitEthernet0/0/0/9"` + "\n"
	config += `		encapsulation_type = "ietf-vpn-common:dot1q"` + "\n"
	config += `		cvlan_id = 3961` + "\n"
	config += `		mtu = 1500` + "\n"
	config += `		oam_md_name = "EVC3961"` + "\n"
	config += `		oam_md_level = 4` + "\n"
	config += `		oam_maid = "3961"` + "\n"
	config += `		oam_mep_id = 1` + "\n"
	config += `		oam_message_period = "1s"` + "\n"
	config += `		oam_id_type = "number"` + "\n"
	config += `      oam_y1731_profiles = [{` + "\n"
	config += `			name = crosswork_l2vpn_y1731_profiles.vpn_test.name` + "\n"
	config += `			schedule_interval = 5` + "\n"
	config += `			schedule_duration = "5"` + "\n"
	config += `		}]` + "\n"
	config += `	}]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Written by hand: acceptance tests that the generated test cannot express. The generator keeps everything below the last template section.

// NSO refuses an L2VPN (EVPN VPWS) service without its two nodes, so the generated tests of the service are skipped (set L2VPN
// to run them) and the life cycle runs here: the plain service on build-router-1 and build-router-2, which are always onboarded,
// an Ethernet OAM service (set L2VPN_OAM; the XRv9k refuses Y.1731, so it needs the two 8201s BC01-INV-8201-02 and
// BC02-INV-8201-04), and a service whose EVI numbers come from the pools of the L2VPN id pools.

const l2Res = "crosswork_l2vpn_vpn_services.test"

func l2Devices(a, b string) string {
	return fmt.Sprintf(`
data "crosswork_network_devices" "a" {
  id = "%s"
}

data "crosswork_network_devices" "b" {
  id = "%s"
}
`, a, b)
}

func l2Service(evi string, access func(node string) string, depends string) string {
	return fmt.Sprintf(`
resource "crosswork_l2vpn_vpn_services" "test" {
  vpn_id   = "cwtest-l2-life"
  vpn_type = "ietf-vpn-common:vpws-evpn"
%s
  vpn_nodes = [
    {
      vpn_node_id = data.crosswork_network_devices.a.id
      vpn_network_accesses = [{
%s
      }]
    },
    {
      vpn_node_id = data.crosswork_network_devices.b.id
      vpn_network_accesses = [{
%s
      }]
    }
  ]
%s
}
`, evi, access("a"), access("b"), depends)
}

func l2Plain(iface string, vlan int, extra string) func(string) string {
	return func(string) string {
		return fmt.Sprintf(`        id                  = "1"
        interface_id        = "%s"
        encapsulation_type  = "ietf-vpn-common:dot1q"
        cvlan_id            = %d
%s`, iface, vlan, extra)
	}
}

// A change of the EVI number, the VLAN, the MTU and a tag operation is one update in place, and an untagged access is a plan
// check the main test does not make.
func TestAccCwL2VPNVPNServicesLifecycle(t *testing.T) {
	devices := l2Devices("build-router-1", "build-router-2")
	evi := "  evi_id     = 3961\n  evi_source = 1\n  evi_target = 2\n"
	created := devices + l2Service(evi, l2Plain("GigabitEthernet0/0/0/9", 3961, "        description = \"cwtest\"\n        mtu = 1500\n"), "")
	// an EVI number, the VLAN, the MTU and a tag operation change: one PUT of the whole service
	changed := devices + l2Service("  evi_id     = 3962\n  evi_source = 3\n  evi_target = 4\n",
		l2Plain("GigabitEthernet0/0/0/9", 3962, "        mtu = 1400\n        tag_operation_translate = \"1-to-1\"\n        tag_operation_tag = 200\n"), "")
	untagged := devices + l2Service("  evi_id     = 3962\n  evi_source = 3\n  evi_target = 4\n", func(string) string {
		return "        id                 = \"1\"\n        interface_id       = \"GigabitEthernet0/0/0/9\"\n        encapsulation_type = \"ietf-vpn-common:untagged-int\"\n"
	}, "")
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{Config: created, Check: resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(l2Res, "vpn_nodes.#", "2"),
		resource.TestCheckResourceAttr(l2Res, "evi_id", "3961"),
		resource.TestCheckResourceAttr(l2Res, "vpn_nodes.0.vpn_network_accesses.0.cvlan_id", "3961"),
	)})
	steps = append(steps, resource.TestStep{Config: changed, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(l2Res, plancheck.ResourceActionUpdate)}},
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(l2Res, "evi_id", "3962"),
			resource.TestCheckResourceAttr(l2Res, "vpn_nodes.0.vpn_network_accesses.0.tag_operation_tag", "200"),
			resource.TestCheckResourceAttr(l2Res, "vpn_nodes.0.vpn_network_accesses.0.mtu", "1400"),
		)})
	steps = append(steps, resource.TestStep{Config: untagged, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(l2Res, plancheck.ResourceActionUpdate)}},
		Check: resource.TestCheckResourceAttr(l2Res, "vpn_nodes.0.vpn_network_accesses.0.encapsulation_type", "ietf-vpn-common:untagged-int")})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// A service with Ethernet OAM: the MD name and the Y.1731 profiles, a changed MEP id in place and OAM removed again. It
// needs `L2VPN_OAM`, the OAM service family.
func TestAccCwL2VPNVPNServicesVariantsOAM(t *testing.T) {
	if os.Getenv("L2VPN_OAM") == "" {
		t.Skip("skipping test, set environment variable L2VPN_OAM (needs the devices BC01-INV-8201-02 and BC02-INV-8201-04)")
	}
	profiles := `
resource "crosswork_l2vpn_y1731_profiles" "delay" {
  name                       = "cwtest-l2-delay"
  type                       = "delay"
  schedule_interval          = 5
  schedule_duration          = "5"
  probe_message_count        = 10
  probe_message_period       = 100
  probe_measurement_interval = "60"
  probe_frame_size           = 1000
  probe_priority             = 5
  delay_statistics           = [{ type = "jitter-two-way" }, { type = "delay-two-way" }]
  bucket_size                = 1
  bucket_archive             = 20
}

resource "crosswork_l2vpn_y1731_profiles" "loss" {
  name                       = "cwtest-l2-loss"
  type                       = "synthetic-loss"
  loss_statistics            = [{ type = "loss-sd" }, { type = "loss-ds" }]
  schedule_interval          = 1
  schedule_duration          = "1"
  probe_message_count        = 10
  probe_message_period       = 100
  probe_measurement_interval = "60"
  probe_frame_size           = 1000
  probe_priority             = 5
  bucket_size                = 1
  bucket_archive             = 20
}
`
	oam := func(md string, mep int, period string) func(node string) string {
		return func(node string) string {
			m := mep
			if node == "b" {
				m = mep + 1
			}
			return fmt.Sprintf(`        id                 = "1"
        interface_id       = "HundredGigE0/0/0/31"
        encapsulation_type = "ietf-vpn-common:dot1q"
        cvlan_id           = 3963
        oam_md_name        = "%s"
        oam_md_level       = 4
        oam_maid           = "3963"
        oam_mep_id         = %d
        oam_message_period = "%s"
        oam_id_type        = "number"
        oam_y1731_profiles = [
          { name = crosswork_l2vpn_y1731_profiles.delay.name, schedule_interval = 5, schedule_duration = "5" },
          { name = crosswork_l2vpn_y1731_profiles.loss.name },
        ]
`, md, m, period)
		}
	}
	devices := l2Devices("BC01-INV-8201-02", "BC02-INV-8201-04")
	evi := "  evi_id     = 3963\n  evi_source = 1\n  evi_target = 2\n"
	created := profiles + devices + l2Service(evi, oam("EVC3963", 1, "1s"), "")
	changed := profiles + devices + l2Service(evi, oam("EVC3964", 11, "10s"), "")
	noOAM := profiles + devices + l2Service(evi, l2Plain("HundredGigE0/0/0/31", 3963, ""), "")
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{Config: created, Check: resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(l2Res, "vpn_nodes.0.vpn_network_accesses.0.oam_md_name", "EVC3963"),
		resource.TestCheckResourceAttr(l2Res, "vpn_nodes.0.vpn_network_accesses.0.oam_y1731_profiles.#", "2"),
	)})
	steps = append(steps, resource.TestStep{Config: changed, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(l2Res, plancheck.ResourceActionUpdate)}},
		Check: resource.TestCheckResourceAttr(l2Res, "vpn_nodes.0.vpn_network_accesses.0.oam_mep_id", "11")})
	steps = append(steps, resource.TestStep{Config: noOAM, Check: resource.TestCheckNoResourceAttr(l2Res, "vpn_nodes.0.vpn_network_accesses.0.oam_md_name")})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// The service takes its EVI from a resource pool (`auto_evi_id`, `auto_evi_source`, `auto_evi_target`) instead of a number,
// a shape the main test does not use.
func TestAccCwL2VPNVPNServicesVariantsAutoEVI(t *testing.T) {
	pools := `
resource "crosswork_resource_pools" "evi" {
  name        = "cwtest-l2-life-evi"
  range_start = 3200
  range_end   = 3299
}

resource "crosswork_resource_pools" "st" {
  name        = "cwtest-l2-life-st"
  range_start = 5200
  range_end   = 5299
}

resource "crosswork_l2vpn_id_pools" "test" {
  evi_id_pool            = crosswork_resource_pools.evi.name
  evi_source_target_pool = crosswork_resource_pools.st.name
}
`
	auto := "  auto_evi_id     = true\n  auto_evi_source = true\n  auto_evi_target = true\n"
	config := pools + l2Devices("build-router-1", "build-router-2") + l2Service(auto,
		l2Plain("GigabitEthernet0/0/0/9", 3964, ""), "  depends_on = [crosswork_l2vpn_id_pools.test]")
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr(l2Res, "auto_evi_id", "true"))
	checks = append(checks, resource.TestCheckResourceAttr(l2Res, "auto_evi_source", "true"))
	checks = append(checks, resource.TestCheckResourceAttr(l2Res, "auto_evi_target", "true"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{Config: config, Check: resource.ComposeTestCheckFunc(checks...)})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}
