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
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	cw "github.com/netascode/go-crosswork"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc
func TestAccCwNetworkDevices(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "name", "cwtest-gen-device"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "host_name", "cwtest-device"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "admin_state", "ROBOT_ADMIN_STATE_UP"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "reachability_check", "REACH_CHECK_ENABLE"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "serial_number", "FOC1234ABCD"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "mac_address", "00:1b:44:11:3a:b7"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "encryption", "aes128-ctr"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "device_type", "NODE_TYPE_ROUTER"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "software_type", "IOS XR"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "syslog_format", "RFC_5424"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "cli_cache_enabled", "false"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "provider_profile", "nso"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "connectivity.0.protocol", "ROBOT_MSVC_TRANS_SSH"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "connectivity.0.ip_address", "192.0.2.231"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "connectivity.0.prefix_length", "24"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "connectivity.0.port", "22"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "connectivity.0.timeout", "60"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "isis_system_id", "0000.0000.0001"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "ospf_router_id", "192.0.2.1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "te_router_id", "192.0.2.2"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "ipv6_router_id", "2001:db8::1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "telemetry_vrf", "default"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "telemetry_source_interface", "Loopback0"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "telemetry_opt_out_of_mdt_config", "false"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "location_building", "Building 1"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "location_street", "Main Street"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "location_city", "Amsterdam"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "location_state", "North Holland"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "location_country", "Netherlands"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "location_region", "EMEA"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "location_zip", "1011"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "location_latitude", "52.37"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "location_longitude", "4.89"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_network_devices.test", "location_altitude", "10"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwNetworkDevicesPrerequisitesConfig + testAccCwNetworkDevicesConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:            "crosswork_network_devices.test",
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
const testAccCwNetworkDevicesPrerequisitesConfig = `
resource "crosswork_tags" "device_test" {
  name     = "cwtest-gen-device-tag"
  category = "cwtest-category"
}

resource "crosswork_credential_profiles" "device_test" {
  profile = "cwtest-gen-device-profile"
  credentials = [
    {
      type      = "ROBOT_USERPASS_SSH"
      user_name = "cwtest"
      password  = "Cwtest-Password-1"
    }
  ]
  snmpv2_read_community_wo          = "public"
  snmpv2_read_community_wo_version  = 1
  snmpv2_write_community_wo         = "private"
  snmpv2_write_community_wo_version = 1
}

`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
func testAccCwNetworkDevicesConfig_minimum() string {
	config := `resource "crosswork_network_devices" "test" {` + "\n"
	config += `	name = "cwtest-gen-device"` + "\n"
	config += `	credential_profile = crosswork_credential_profiles.device_test.id` + "\n"
	config += `	connectivity = [{` + "\n"
	config += `	  protocol = "ROBOT_MSVC_TRANS_SSH"` + "\n"
	config += `	  ip_address = "192.0.2.231"` + "\n"
	config += `	  prefix_length = 24` + "\n"
	config += `	  port = 22` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll
func testAccCwNetworkDevicesConfig_all() string {
	config := `resource "crosswork_network_devices" "test" {` + "\n"
	config += `	name = "cwtest-gen-device"` + "\n"
	config += `	host_name = "cwtest-device"` + "\n"
	config += `	credential_profile = crosswork_credential_profiles.device_test.id` + "\n"
	config += `	admin_state = "ROBOT_ADMIN_STATE_UP"` + "\n"
	config += `	reachability_check = "REACH_CHECK_ENABLE"` + "\n"
	config += `	serial_number = "FOC1234ABCD"` + "\n"
	config += `	mac_address = "00:1b:44:11:3a:b7"` + "\n"
	config += `	encryption = "aes128-ctr"` + "\n"
	config += `	device_type = "NODE_TYPE_ROUTER"` + "\n"
	config += `	software_type = "IOS XR"` + "\n"
	config += `	syslog_format = "RFC_5424"` + "\n"
	config += `	capabilities = ["YANG_CLI"]` + "\n"
	config += `	cli_cache_enabled = false` + "\n"
	config += `	provider_profile = "nso"` + "\n"
	config += `	connectivity = [{` + "\n"
	config += `	  protocol = "ROBOT_MSVC_TRANS_SSH"` + "\n"
	config += `	  ip_address = "192.0.2.231"` + "\n"
	config += `	  prefix_length = 24` + "\n"
	config += `	  port = 22` + "\n"
	config += `	  timeout = 60` + "\n"
	config += `	}]` + "\n"
	config += `	isis_system_id = "0000.0000.0001"` + "\n"
	config += `	ospf_router_id = "192.0.2.1"` + "\n"
	config += `	te_router_id = "192.0.2.2"` + "\n"
	config += `	ipv6_router_id = "2001:db8::1"` + "\n"
	config += `	telemetry_vrf = "default"` + "\n"
	config += `	telemetry_source_interface = "Loopback0"` + "\n"
	config += `	telemetry_opt_out_of_mdt_config = false` + "\n"
	config += `	location_building = "Building 1"` + "\n"
	config += `	location_street = "Main Street"` + "\n"
	config += `	location_city = "Amsterdam"` + "\n"
	config += `	location_state = "North Holland"` + "\n"
	config += `	location_country = "Netherlands"` + "\n"
	config += `	location_region = "EMEA"` + "\n"
	config += `	location_zip = "1011"` + "\n"
	config += `	location_latitude = 52.37` + "\n"
	config += `	location_longitude = 4.89` + "\n"
	config += `	location_altitude = 10` + "\n"
	config += `	tags = [{` + "\n"
	config += `	  name = crosswork_tags.device_test.id` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Written by hand: acceptance tests that the generated test cannot express. The generator keeps everything below the last template section.

// Covers the updates of crosswork_network_devices that the controller refuses while a device is admin up (the update runs
// it as down, change, up) and the ones it accepts.

type fieldsDevice struct {
	name      string
	admin     string
	reach     string
	sshPort   int
	ip        string
	snmp      bool
	caps      string
	extraAttr string
}

func (d fieldsDevice) config() string {
	rows := fmt.Sprintf(`{ protocol = "ROBOT_MSVC_TRANS_SSH", ip_address = %q, prefix_length = 24, port = %d, timeout = 60 }`, d.ip, d.sshPort)
	if d.snmp {
		rows += fmt.Sprintf(`, { protocol = "ROBOT_MSVC_TRANS_SNMP", ip_address = %q, prefix_length = 24, port = 161, timeout = 60 }`, d.ip)
	}
	var b strings.Builder
	b.WriteString(`resource "crosswork_network_devices" "test" {` + "\n")
	b.WriteString(fmt.Sprintf("\tname = %q\n\thost_name = \"cwtest-fields\"\n\tsoftware_type = \"IOS XR\"\n", d.name))
	b.WriteString("\tcredential_profile = crosswork_credential_profiles.device_test.id\n")
	b.WriteString(fmt.Sprintf("\tadmin_state = %q\n\treachability_check = %q\n\tcapabilities = [%s]\n", d.admin, d.reach, d.caps))
	b.WriteString("\tconnectivity = [" + rows + "]\n")
	b.WriteString(d.extraAttr)
	b.WriteString("}\n")
	return b.String()
}

// Fields the controller refuses to change while the device is admin up (the reachability check, the connectivity rows and
// capabilities, the routing ids): the provider takes the device down, changes it and brings it up again.
func TestAccCwNetworkDevicesVariantsAdminState(t *testing.T) {
	const res = "crosswork_network_devices.test"
	const up, down = "ROBOT_ADMIN_STATE_UP", "ROBOT_ADMIN_STATE_DOWN"
	base := fieldsDevice{name: "cwtest-gen-device-fields", admin: up, reach: "REACH_CHECK_ENABLE", sshPort: 22, ip: "192.0.2.233", snmp: true, caps: `"SNMP", "YANG_CLI"`}
	with := func(f func(*fieldsDevice)) string {
		d := base
		f(&d)
		return testAccCwNetworkDevicesPrerequisitesConfig + d.config()
	}
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: with(func(d *fieldsDevice) {}),
		Check:  resource.TestCheckResourceAttr(res, "connectivity.#", "2"),
	})
	steps = append(steps, resource.TestStep{
		// The reachability check is refused while the device is admin up.
		Config: with(func(d *fieldsDevice) { d.reach = "REACH_CHECK_DISABLE" }),
		Check:  resource.TestCheckResourceAttr(res, "reachability_check", "REACH_CHECK_DISABLE"),
	})
	steps = append(steps, resource.TestStep{
		Config: with(func(d *fieldsDevice) { d.reach = "REACH_CHECK_DISABLE"; d.sshPort = 2222; d.ip = "192.0.2.234" }),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "connectivity.0.port", "2222"),
			resource.TestCheckResourceAttr(res, "connectivity.0.ip_address", "192.0.2.234"),
		),
	})
	steps = append(steps, resource.TestStep{
		// A row and a capability removed: the SNMP capability needs an SNMP row.
		Config: with(func(d *fieldsDevice) {
			d.reach = "REACH_CHECK_DISABLE"
			d.sshPort = 2222
			d.ip = "192.0.2.234"
			d.snmp = false
			d.caps = `"YANG_CLI"`
		}),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "connectivity.#", "1"),
			resource.TestCheckResourceAttr(res, "capabilities.#", "1"),
		),
	})
	steps = append(steps, resource.TestStep{
		// The row and the capability back, with routing ids (the TE router id is refused while up) and a location.
		Config: with(func(d *fieldsDevice) {
			d.reach = "REACH_CHECK_DISABLE"
			d.sshPort = 2222
			d.ip = "192.0.2.234"
			d.extraAttr = "\tte_router_id = \"192.0.2.9\"\n\tospf_router_id = \"192.0.2.8\"\n\tlocation_city = \"Amsterdam\"\n\tlocation_latitude = 52.37\n\tlocation_longitude = 4.89\n"
		}),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "connectivity.#", "2"),
			resource.TestCheckResourceAttr(res, "te_router_id", "192.0.2.9"),
			resource.TestCheckResourceAttr(res, "location_city", "Amsterdam"),
		),
	})
	steps = append(steps, resource.TestStep{
		Config: with(func(d *fieldsDevice) { d.reach = "REACH_CHECK_DISABLE"; d.sshPort = 2222; d.ip = "192.0.2.234" }),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckNoResourceAttr(res, "te_router_id"),
			resource.TestCheckNoResourceAttr(res, "location_city"),
		),
	})
	steps = append(steps, resource.TestStep{
		// Admin down together with a port change: the device is taken down and stays down.
		Config: with(func(d *fieldsDevice) {
			d.admin = down
			d.reach = "REACH_CHECK_DISABLE"
			d.sshPort = 2223
			d.ip = "192.0.2.234"
		}),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "admin_state", down),
			resource.TestCheckResourceAttr(res, "connectivity.0.port", "2223"),
		),
	})
	steps = append(steps, resource.TestStep{
		// A refused field while the device is already down is a plain change.
		Config: with(func(d *fieldsDevice) {
			d.admin = down
			d.reach = "REACH_CHECK_ENABLE"
			d.sshPort = 2223
			d.ip = "192.0.2.234"
		}),
		Check: resource.TestCheckResourceAttr(res, "reachability_check", "REACH_CHECK_ENABLE"),
	})
	steps = append(steps, resource.TestStep{
		Config: with(func(d *fieldsDevice) { d.admin = up; d.sshPort = 2223; d.ip = "192.0.2.234" }),
		Check:  resource.TestCheckResourceAttr(res, "admin_state", up),
	})
	steps = append(steps, resource.TestStep{
		Config: with(func(d *fieldsDevice) { d.name = "cwtest-gen-device-fields-2"; d.sshPort = 2223; d.ip = "192.0.2.234" }),
		Check:  resource.TestCheckResourceAttr(res, "id", "cwtest-gen-device-fields-2"),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

const (
	updateDevice = "cwtest-gen-device-update"
	tagFirst     = "cwtest-gen-device-tag"
	tagSecond    = "cwtest-gen-device-tag-2"
)

// Reuses the provider's client so no second session is opened.
func testDeviceClient(t *testing.T) *cw.Client {
	insecure, retries := true, 3
	if v, err := strconv.ParseBool(os.Getenv("CW_INSECURE")); err == nil {
		insecure = v
	}
	if v, err := strconv.Atoi(os.Getenv("CW_RETRIES")); err == nil {
		retries = v
	}
	c, err := registeredClient(os.Getenv("CW_URL"), os.Getenv("CW_USERNAME"), os.Getenv("CW_PASSWORD"), insecure, retries, "test")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func setDeviceTags(t *testing.T, names ...string) func() {
	return func() {
		c := testDeviceClient(t)
		res, err := c.Post(nodesQueryPath, fmt.Sprintf(`{"filter":{"inventory_id":%q}}`, updateDevice), cw.ReadOnly)
		if err != nil || !res.Get("data.0").Exists() {
			t.Fatalf("reading the device: %v", err)
		}
		tags := []string{}
		for _, n := range names {
			tags = append(tags, fmt.Sprintf(`{"name":%q}`, n))
		}
		node, _ := sjson.SetRaw(cleanNode(res.Get("data.0").Raw), "tags", "["+strings.Join(tags, ",")+"]")
		if _, err := c.Put(nodesPath, nodeBody(node)); err != nil {
			t.Fatalf("changing the tags: %v", err)
		}
	}
}

func checkDeviceTag(t *testing.T, name string, want bool) resource.TestCheckFunc {
	return func(*terraform.State) error {
		res, err := testDeviceClient(t).Post(nodesQueryPath, fmt.Sprintf(`{"filter":{"inventory_id":%q}}`, updateDevice), cw.ReadOnly)
		if err != nil {
			return err
		}
		has := false
		for _, n := range gjson.Get(res.Raw, "data.0.tag_names").Array() {
			has = has || n.String() == name
		}
		if has != want {
			return fmt.Errorf("tag %s on the device: got %v, want %v", name, has, want)
		}
		return nil
	}
}

const testAccCwNetworkDevicesUpdateTagsConfig = `
resource "crosswork_tags" "update_second" {
  name     = "cwtest-gen-device-tag-2"
  category = "cwtest-category"
}
`

func testAccCwNetworkDevicesUpdateConfig(hostName, serial, tags, provider string) string {
	config := `resource "crosswork_network_devices" "test" {` + "\n"
	config += `	name = "cwtest-gen-device-update"` + "\n"
	config += fmt.Sprintf(`	host_name = %q`+"\n", hostName)
	config += fmt.Sprintf(`	serial_number = %q`+"\n", serial)
	config += `	credential_profile = crosswork_credential_profiles.device_test.id` + "\n"
	config += `	software_type = "IOS XR"` + "\n"
	config += `	capabilities = ["SNMP", "YANG_CLI"]` + "\n"
	config += `	connectivity = [` + "\n"
	config += `	  { protocol = "ROBOT_MSVC_TRANS_SSH", ip_address = "192.0.2.232", prefix_length = 24, port = 22, timeout = 60 },` + "\n"
	config += `	  { protocol = "ROBOT_MSVC_TRANS_SNMP", ip_address = "192.0.2.232", prefix_length = 24, port = 161, timeout = 60 },` + "\n"
	config += `	]` + "\n"
	if provider != "" {
		config += fmt.Sprintf(`	provider_profile = %q`+"\n", provider)
	}
	if tags != "" {
		config += `	tags = [` + tags + `]` + "\n"
	}
	// Crosswork can move the admin state itself (an embedded data gateway pool brings a new device up); ignoring it keeps the update on an admin up device.
	config += "\n\tlifecycle {\n\t  ignore_changes = [admin_state]\n\t}\n"
	config += `}` + "\n"
	return config
}

// Fields the controller accepts while the device is admin up (one plain update) against fields it refuses (down, change,
// up), and a tag moved between devices, with a change made outside Terraform detected as drift.
func TestAccCwNetworkDevicesVariantsTags(t *testing.T) {
	const res = "crosswork_network_devices.test"
	prereq := testAccCwNetworkDevicesPrerequisitesConfig + testAccCwNetworkDevicesUpdateTagsConfig
	first := `{ name = crosswork_tags.device_test.id }`
	second := `{ name = crosswork_tags.update_second.id }`
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-a", "SN-A", first, "nso"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "host_name", "cwtest-update-a"),
			resource.TestCheckResourceAttr(res, "serial_number", "SN-A"),
			resource.TestCheckResourceAttr(res, "tags.#", "1"),
			resource.TestCheckResourceAttr(res, "provider_profile", "nso"),
		),
	})
	steps = append(steps, resource.TestStep{
		// A field the controller accepts while the device is admin up: one plain PUT.
		Config: prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-a", "SN-B", first, "nso"),
		Check:  resource.TestCheckResourceAttr(res, "serial_number", "SN-B"),
	})
	steps = append(steps, resource.TestStep{
		// A field the controller refuses while the device is admin up: down, change, up.
		Config: prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-b", "SN-B", first, "nso"),
		Check:  resource.TestCheckResourceAttr(res, "host_name", "cwtest-update-b"),
	})
	steps = append(steps, resource.TestStep{
		Config: prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-b", "SN-B", second, "nso"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "tags.#", "1"),
			resource.TestCheckResourceAttrPair(res, "tags.0.name", "crosswork_tags.update_second", "id"),
		),
	})
	steps = append(steps, resource.TestStep{
		PreConfig:          setDeviceTags(t, tagSecond, tagFirst),
		Config:             prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-b", "SN-B", second, "nso"),
		PlanOnly:           true,
		ExpectNonEmptyPlan: true,
	})
	steps = append(steps, resource.TestStep{
		Config: prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-b", "SN-B", second, "nso"),
		Check:  resource.ComposeTestCheckFunc(checkDeviceTag(t, tagSecond, true), checkDeviceTag(t, tagFirst, false)),
	})
	steps = append(steps, resource.TestStep{
		PreConfig:          setDeviceTags(t),
		Config:             prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-b", "SN-B", second, "nso"),
		PlanOnly:           true,
		ExpectNonEmptyPlan: true,
	})
	steps = append(steps, resource.TestStep{
		Config: prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-b", "SN-B", second, "nso"),
		Check:  checkDeviceTag(t, tagSecond, true),
	})
	steps = append(steps, resource.TestStep{
		Config: prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-c", "SN-C", "", ""),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "host_name", "cwtest-update-c"),
			resource.TestCheckResourceAttr(res, "serial_number", "SN-C"),
			resource.TestCheckResourceAttr(res, "tags.#", "0"),
			resource.TestCheckNoResourceAttr(res, "provider_profile"),
		),
	})
	steps = append(steps, resource.TestStep{
		// With tags unset, a tag added on the controller is not a difference ...
		PreConfig: setDeviceTags(t, tagFirst),
		Config:    prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-c", "SN-C", "", ""),
		PlanOnly:  true,
	})
	steps = append(steps, resource.TestStep{
		// ... and an update of another field keeps it.
		Config: prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-c", "SN-D", "", ""),
		Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(res, "serial_number", "SN-D"), checkDeviceTag(t, tagFirst, true)),
	})
	steps = append(steps, resource.TestStep{
		// Remove the added tag so the destroy can delete the test's tags.
		PreConfig: setDeviceTags(t),
		Config:    prereq + testAccCwNetworkDevicesUpdateConfig("cwtest-update-c", "SN-D", "", ""),
		PlanOnly:  true,
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}
