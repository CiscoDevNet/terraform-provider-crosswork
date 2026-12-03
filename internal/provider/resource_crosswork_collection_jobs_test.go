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
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testAccCwCollectionJobsPrerequisitesConfig = `
resource "crosswork_data_gateway_destinations" "collection_test" {
  name               = "cwtest-gen-collection-destination"
  data_source        = "data-gateway"
  server_type        = "kafka"
  encoding           = "gpbkv"
  compression_method = "snappy"
  max_message_size   = 100000000
  buffer_memory      = 52428800
  batch_size         = 1048576
  linger_time        = 2000
  request_timeout    = 30
  connections = [
    {
      address       = "192.0.2.40"
      prefix_length = 24
      port          = 9192
    }
  ]
}

resource "crosswork_tags" "collection_test" {
  name     = "cwtest-gen-collection-tag"
  category = "cwtest-category"
}
`

func testAccCwCollectionJobsConfig(command string, cadence int, topic string) string {
	return fmt.Sprintf(`
resource "crosswork_collection_jobs" "cli" {
  application_id = "cwtest-gen-app"
  context_id     = "cwtest-gen-cli"
  collector_type = "CLI"
  devices        = ["build-router-1", "build-router-2"]
  destination    = crosswork_data_gateway_destinations.collection_test.name
  cli_sensors = [
    {
      command = %q
      cadence = %d
      topic   = %q
    }
  ]
}

resource "crosswork_collection_jobs" "snmp" {
  application_id = "cwtest-gen-app"
  context_id     = "cwtest-gen-snmp"
  collector_type = "SNMP"
  device_tag     = crosswork_tags.collection_test.name
  destination    = crosswork_data_gateway_destinations.collection_test.name
  snmp_sensors = [
    {
      oid       = "1.3.6.1.2.1.1.5"
      operation = "WALK"
      cadence   = 60
      topic     = "cwtest-topic"
    }
  ]
}
`, command, cadence, topic)
}

// There is no minimum step: Crosswork rejects a job without a sensor, so the first step is already the smallest valid job.
func TestAccCwCollectionJobs(t *testing.T) {
	const cli, snmp = "crosswork_collection_jobs.cli", "crosswork_collection_jobs.snmp"
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr(cli, "id", "cwtest-gen-app,cwtest-gen-cli"))
	checks = append(checks, resource.TestCheckResourceAttr(cli, "devices.#", "2"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr(cli, "devices.*", "build-router-1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr(cli, "devices.*", "build-router-2"))
	checks = append(checks, resource.TestCheckResourceAttr(cli, "destination", "cwtest-gen-collection-destination"))
	checks = append(checks, resource.TestCheckResourceAttr(cli, "cli_sensors.0.command", "show version"))
	checks = append(checks, resource.TestCheckResourceAttr(cli, "cli_sensors.0.cadence", "60"))
	checks = append(checks, resource.TestCheckResourceAttr(cli, "cli_sensors.0.topic", "cwtest-topic"))
	checks = append(checks, resource.TestCheckResourceAttr(snmp, "device_tag", "cwtest-gen-collection-tag"))
	checks = append(checks, resource.TestCheckResourceAttr(snmp, "snmp_sensors.0.oid", "1.3.6.1.2.1.1.5"))
	checks = append(checks, resource.TestCheckResourceAttr(snmp, "snmp_sensors.0.operation", "WALK"))
	checks = append(checks, resource.TestCheckResourceAttr(snmp, "snmp_sensors.0.cadence", "60"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwCollectionJobsPrerequisitesConfig + testAccCwCollectionJobsConfig("show version", 60, "cwtest-topic"),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:      cli,
		ImportState:       true,
		ImportStateId:     "cwtest-gen-app,cwtest-gen-cli",
		ImportStateVerify: true,
	})
	steps = append(steps, resource.TestStep{
		ResourceName:      snmp,
		ImportState:       true,
		ImportStateId:     "cwtest-gen-app,cwtest-gen-snmp",
		ImportStateVerify: true,
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// The command, cadence and topic of the sensor of the CLI job are replaced in place. The main test has no minimum step to
// update from: it creates the job once and never changes it.
func TestAccCwCollectionJobsLifecycle(t *testing.T) {
	const cli = "crosswork_collection_jobs.cli"
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwCollectionJobsPrerequisitesConfig + testAccCwCollectionJobsConfig("show version", 60, "cwtest-topic"),
		Check:  resource.TestCheckResourceAttr(cli, "cli_sensors.0.command", "show version"),
	})
	steps = append(steps, resource.TestStep{
		Config: testAccCwCollectionJobsPrerequisitesConfig + testAccCwCollectionJobsConfig("show clock", 120, "cwtest-topic-2"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(cli, "cli_sensors.0.command", "show clock"),
			resource.TestCheckResourceAttr(cli, "cli_sensors.0.cadence", "120"),
			resource.TestCheckResourceAttr(cli, "cli_sensors.0.topic", "cwtest-topic-2"),
		),
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}
