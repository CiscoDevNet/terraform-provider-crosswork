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
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Needs the same cluster as the resource test: Crosswork Data Gateway and the onboarded devices build-router-1 and build-router-2.
func TestAccDataSourceCwCollectionJobs(t *testing.T) {
	const ds = "data.crosswork_collection_jobs.cli"
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr(ds, "collector_type", "CLI"))
	checks = append(checks, resource.TestCheckResourceAttr(ds, "devices.#", "2"))
	checks = append(checks, resource.TestCheckResourceAttr(ds, "cli_sensors.0.command", "show version"))
	checks = append(checks, resource.TestCheckResourceAttrSet(ds, "status"))
	checks = append(checks, resource.TestCheckResourceAttrSet(ds, "phase"))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceCwCollectionJobsPrerequisitesConfig + testAccDataSourceCwCollectionJobsConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

const testAccDataSourceCwCollectionJobsPrerequisitesConfig = `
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
`

func testAccDataSourceCwCollectionJobsConfig() string {
	return `
resource "crosswork_collection_jobs" "cli" {
  application_id = "cwtest-gen-app"
  context_id     = "cwtest-gen-cli"
  collector_type = "CLI"
  devices        = ["build-router-1", "build-router-2"]
  destination    = crosswork_data_gateway_destinations.collection_test.name
  cli_sensors = [
    {
      command = "show version"
      cadence = 60
      topic   = "cwtest-topic"
    }
  ]
}

data "crosswork_collection_jobs" "cli" {
  application_id = crosswork_collection_jobs.cli.application_id
  context_id     = crosswork_collection_jobs.cli.context_id
}
`
}
