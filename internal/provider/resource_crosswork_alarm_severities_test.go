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
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc
func TestAccCwAlarmSeverities(t *testing.T) {
	if os.Getenv("SETTINGS") == "" {
		t.Skip("skipping test, set environment variable SETTINGS")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_alarm_severities.test", "severities.0.name", "L2-ELMI-4-AIPC"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_alarm_severities.test", "severities.0.severity", "minor"))
	checks = append(checks, resource.TestCheckResourceAttr("crosswork_alarm_severities.test", "severities.0.auto_clear_minutes", "1440"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccCwAlarmSeveritiesConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:            "crosswork_alarm_severities.test",
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"severities"},
		ImportStateId:           "alarm_severities",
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
func testAccCwAlarmSeveritiesConfig_minimum() string {
	config := `resource "crosswork_alarm_severities" "test" {` + "\n"
	config += `	severities = [{` + "\n"
	config += `	  name = "L2-ELMI-4-AIPC"` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll
func testAccCwAlarmSeveritiesConfig_all() string {
	config := `resource "crosswork_alarm_severities" "test" {` + "\n"
	config += `	severities = [{` + "\n"
	config += `	  name = "L2-ELMI-4-AIPC"` + "\n"
	config += `	  severity = "minor"` + "\n"
	config += `	  auto_clear_minutes = 1440` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Written by hand: acceptance tests that the generated test cannot express. The generator keeps everything below the last template section.

// Changes against a cluster: a row of every kind is taken through a change, a drop and an import, and every row is written back to the value it
// had before the test (the destroy of the resource leaves the values, and a revert does not bring back the built-in 1440).

var alarmLifecycleNames = []string{
	"AUTO-AMPLI-MISMATCH",          // plain
	"AUTO-LASER-SHUT",              // plain, both fields
	"DWDM-5-G709ALARM description", // a name that is not its event type and has a space
	"L2-ELMI-4-AIPC",               // carries the built-in 1440
}

func alarmLabClient(t *testing.T) *cw.Client {
	t.Helper()
	c, err := registeredClient(os.Getenv("CW_URL"), os.Getenv("CW_USERNAME"), os.Getenv("CW_PASSWORD"), os.Getenv("CW_INSECURE") == "true", 3, "test")
	if err != nil {
		t.Fatalf("login: %s", err)
	}
	return c
}

func alarmLabRows(t *testing.T, c *cw.Client) map[string]gjson.Result {
	t.Helper()
	res, err := c.Get(alarmSeveritiesReadPath)
	if err != nil {
		t.Fatalf("read the alarm types: %s, %s", err, res.String())
	}
	return alarmSeverityIndex(res)
}

// alarmRestore writes the rows back to the snapshot: the severity by `scc` and the auto clear by `aac`, or by a revert for a type that
// had none.
func alarmRestore(t *testing.T, c *cw.Client, snapshot map[string]gjson.Result) {
	for _, name := range alarmLifecycleNames {
		row, found := snapshot[name]
		if !found {
			continue
		}
		write := func(path, body string) {
			if res, err := c.Post(path, body, cw.UseMutex); err != nil {
				t.Errorf("restore %q: %s, %s", name, err, res.String())
			}
		}
		write(alarmSeveritiesPath, alarmWrite{sourceType: "scc", sourceValue: strings.ToLower(row.Get("severity").String()), names: []string{name}}.body())
		if row.Get("revert").Exists() {
			write(alarmSeveritiesPath, alarmWrite{sourceType: "aac", sourceValue: row.Get("revert").String(), names: []string{name}}.body())
		} else {
			write(alarmSeveritiesPath+"/revert", fmt.Sprintf(`{"eventTypes":[%q]}`, name))
		}
	}
}

func alarmLabCheck(t *testing.T, lab func() *cw.Client, name, severity string, minutes int64) resource.TestCheckFunc {
	return func(*terraform.State) error {
		row, found := alarmLabRows(t, lab())[name]
		if !found {
			return fmt.Errorf("%q is not on the cluster", name)
		}
		if severity != "" && row.Get("severity").String() != severity {
			return fmt.Errorf("%q has the severity %s, want %s", name, row.Get("severity").String(), severity)
		}
		if minutes != 0 && row.Get("revert").String() != strconv.FormatInt(minutes, 10) {
			return fmt.Errorf("%q has the auto clear %q, want %d", name, row.Get("revert").String(), minutes)
		}
		return nil
	}
}

// Rows are changed, dropped and written back against a snapshot of the cluster, which the test restores when it ends. The
// main test cannot do this: a dropped row must return to its built-in value, which only a second configuration shows.
func TestAccCwAlarmSeveritiesLifecycle(t *testing.T) {
	if os.Getenv("SETTINGS") == "" {
		t.Skip("skipping test, set environment variable SETTINGS")
	}
	// The cluster is read and restored in PreCheck, which runs only when TF_ACC is set, so a skipped run never reaches it.
	var c *cw.Client
	lab := func() *cw.Client { return c }
	preCheck := func() {
		testAccPreCheck(t)
		c = alarmLabClient(t)
		snapshot := alarmLabRows(t, c)
		for _, name := range alarmLifecycleNames {
			if _, found := snapshot[name]; !found {
				t.Skipf("the cluster has no alarm type %q", name)
			}
		}
		t.Cleanup(func() { alarmRestore(t, c, snapshot) })
	}

	const res = "crosswork_alarm_severities.test"
	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: alarmConfig(`    { name = "AUTO-AMPLI-MISMATCH", severity = "minor" },
    { name = "AUTO-LASER-SHUT", severity = "major", auto_clear_minutes = 120 },
    { name = "DWDM-5-G709ALARM description", auto_clear_minutes = 60 },
    { name = "L2-ELMI-4-AIPC", auto_clear_minutes = 300 }`),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "severities.#", "4"),
			alarmLabCheck(t, lab, "AUTO-AMPLI-MISMATCH", "Minor", 0),
			alarmLabCheck(t, lab, "AUTO-LASER-SHUT", "Major", 120),
			alarmLabCheck(t, lab, "DWDM-5-G709ALARM description", "", 60),
			alarmLabCheck(t, lab, "L2-ELMI-4-AIPC", "", 300),
		),
	})
	steps = append(steps, resource.TestStep{
		// a change, a dropped row and the built-in value written back
		Config: alarmConfig(`    { name = "AUTO-AMPLI-MISMATCH", severity = "warning" },
    { name = "L2-ELMI-4-AIPC", auto_clear_minutes = 1440 }`),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(res, "severities.#", "2"),
			alarmLabCheck(t, lab, "AUTO-AMPLI-MISMATCH", "Warning", 0),
			alarmLabCheck(t, lab, "L2-ELMI-4-AIPC", "", 1440),
			alarmLabCheck(t, lab, "AUTO-LASER-SHUT", "Major", 120),
		),
	})
	steps = append(steps, resource.TestStep{
		ResourceName:            res,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"severities"},
		ImportStateId:           "alarm_severities",
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 preCheck,
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func alarmConfig(rows string) string {
	return `
resource "crosswork_alarm_severities" "test" {
  severities = [
` + rows + `
  ]
}
`
}
