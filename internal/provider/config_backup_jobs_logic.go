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
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/types"
	cw "github.com/netascode/go-crosswork"
	"github.com/tidwall/sjson"
)

// The Crosswork backup job API. A read is a POST with an empty object; a job that does not exist answers 200 and an
// empty body, so every read checks the name of the job it got.
const backupJobsPath = "/crosswork/config/v1/"

var (
	// Crosswork shows a job at once, but a busy controller may take longer. A job that is not there after this long was
	// dropped: the controller answers 202 for values it then ignores.
	backupCreateWait = 60 * time.Second
	// Between two reads while waiting for a job to appear or to stop running.
	backupPollInterval = time.Second
)

// backupSchedule is the recurrence of a job: exactly one of the four kinds.
type backupSchedule struct {
	kind     string // hourly, daily, weekly or monthly
	interval int64  // hours, days or months
	days     []string
}

// schedule returns the recurrence of the plan. The datamodel checks the same rule; here it is the shape of the body.
func (m ConfigBackupJobs) schedule(ctx context.Context) (backupSchedule, error) {
	var found []backupSchedule
	if !m.RepeatEveryHours.IsNull() {
		found = append(found, backupSchedule{kind: "hourly", interval: m.RepeatEveryHours.ValueInt64()})
	}
	if !m.RepeatEveryDays.IsNull() {
		found = append(found, backupSchedule{kind: "daily", interval: m.RepeatEveryDays.ValueInt64()})
	}
	if !m.RepeatEveryMonths.IsNull() {
		found = append(found, backupSchedule{kind: "monthly", interval: m.RepeatEveryMonths.ValueInt64()})
	}
	if !m.RepeatEveryWeekDays.IsNull() {
		var days []string
		m.RepeatEveryWeekDays.ElementsAs(ctx, &days, false)
		sort.Strings(days)
		found = append(found, backupSchedule{kind: "weekly", days: days})
	}
	if len(found) != 1 {
		return backupSchedule{}, fmt.Errorf("set exactly one of repeat_every_hours, repeat_every_days, repeat_every_week_days and repeat_every_months")
	}
	if found[0].kind == "weekly" && len(found[0].days) == 0 {
		return backupSchedule{}, fmt.Errorf("repeat_every_week_days needs at least one day")
	}
	return found[0], nil
}

// targets returns the device inventory ids or the group ids of the plan; the other is empty.
func (m ConfigBackupJobs) targets(ctx context.Context) (devices, groups []string, err error) {
	if !m.Devices.IsNull() {
		m.Devices.ElementsAs(ctx, &devices, false)
	}
	if !m.DeviceGroups.IsNull() {
		m.DeviceGroups.ElementsAs(ctx, &groups, false)
	}
	if (len(devices) == 0) == (len(groups) == 0) {
		return nil, nil, fmt.Errorf("set either devices or device_groups, with at least one entry")
	}
	sort.Strings(devices)
	sort.Strings(groups)
	return devices, groups, nil
}

// backupJobBody is the body of a create or an update. The start time is always sent, as the Crosswork UI does:
// without one Crosswork anchors the schedule at the update time, and it refuses a start time in the past.
func backupJobBody(name, start string, s backupSchedule, uuids, groups []string) string {
	body, _ := sjson.Set("", "name", name)
	body, _ = sjson.Set(body, "trigger", "SCHEDULED_JOB")
	body, _ = sjson.Set(body, "schedule", map[string]any{})
	if start != "" {
		body, _ = sjson.Set(body, "schedule.start_at_time", start)
	}
	switch s.kind {
	case "hourly":
		body, _ = sjson.Set(body, "schedule.hourly.every_n_hour", s.interval)
	case "daily":
		body, _ = sjson.Set(body, "schedule.daily.every_n_day", s.interval)
	case "monthly":
		body, _ = sjson.Set(body, "schedule.monthly.every_n_month", s.interval)
	case "weekly":
		body, _ = sjson.Set(body, "schedule.weekly.days_of_week", s.days)
	}
	if len(groups) > 0 {
		body, _ = sjson.Set(body, "device_groups.device_groups", groups)
	} else {
		body, _ = sjson.Set(body, "device_uuids.device_uuids", uuids)
	}
	return body
}

// backupDeviceUUIDs looks up the controller ids of the devices; the job takes those, not the inventory ids.
func backupDeviceUUIDs(c *cw.Client, names []string) ([]string, error) {
	if len(names) == 0 {
		return nil, nil
	}
	found, err := deviceUUIDs(c, names)
	if err != nil {
		return nil, err
	}
	var uuids []string
	for _, n := range names {
		uuids = append(uuids, found[n])
	}
	return uuids, nil
}

// readBackupJob reads one job. The bool is false for a job that does not exist (an empty answer).
func readBackupJob(c *cw.Client, name string) (cw.Res, bool, error) {
	res, err := c.Post(backupJobsPath+"config-backup-job/"+url.PathEscape(name), "{}", cw.ReadOnly)
	if err != nil {
		return res, false, err
	}
	return res, res.Get("config_backup_restore_job.job.name").String() == name, nil
}

// waitForBackupJob waits until the job is readable. Crosswork answers 202 and creates nothing for a value it does not
// accept (an interval too large, a day of the week it does not know), so a job that never shows up is an error.
func waitForBackupJob(c *cw.Client, name string, wait time.Duration) (cw.Res, error) {
	deadline := time.Now().Add(wait)
	for {
		res, found, err := readBackupJob(c, name)
		if err != nil {
			return res, err
		}
		if found {
			return res, nil
		}
		if time.Now().After(deadline) {
			return res, fmt.Errorf("Crosswork accepted the request but no job %s exists after %s; it drops a schedule with a value it does not accept, such as an interval above the limit of its unit", name, wait)
		}
		time.Sleep(backupPollInterval)
	}
}

// backupScheduleMismatch compares the recurrence Crosswork stores with the one that was sent and returns what differs,
// or an empty string. The start time is not compared: a weekly or monthly job returns its creation time. A refused
// update value is answered with 204 and leaves the old schedule, so this is the only place it shows.
func backupScheduleMismatch(job cw.Res, want backupSchedule) string {
	got := backupStoredSchedule(job)
	if got.kind != want.kind {
		return fmt.Sprintf("the job has the recurrence %q, expected %q", got.kind, want.kind)
	}
	if want.kind == "weekly" {
		if strings.Join(got.days, ",") != strings.Join(want.days, ",") {
			return fmt.Sprintf("the job runs on %v, expected %v", got.days, want.days)
		}
		return ""
	}
	if got.interval != want.interval {
		return fmt.Sprintf("the job repeats every %d, expected %d", got.interval, want.interval)
	}
	return ""
}

// backupStoredSchedule is the recurrence of a job as Crosswork returns it; kind is empty when there is none (a job that
// has completed has an empty schedule).
func backupStoredSchedule(job cw.Res) backupSchedule {
	s := job.Get("config_backup_restore_job.job.schedule")
	switch {
	case s.Get("hourly").Exists():
		return backupSchedule{kind: "hourly", interval: s.Get("hourly.every_n_hour").Int()}
	case s.Get("daily").Exists():
		return backupSchedule{kind: "daily", interval: s.Get("daily.every_n_day").Int()}
	case s.Get("monthly").Exists():
		return backupSchedule{kind: "monthly", interval: s.Get("monthly.every_n_month").Int()}
	case s.Get("weekly").Exists():
		var days []string
		for _, d := range s.Get("weekly.days_of_week").Array() {
			if d.String() != "" {
				days = append(days, strings.ToUpper(d.String()))
			}
		}
		sort.Strings(days)
		return backupSchedule{kind: "weekly", days: days}
	}
	return backupSchedule{}
}

// setBackupSchedule writes the stored recurrence into the model, so that a change made in Crosswork shows in the plan.
func (m *ConfigBackupJobs) setBackupSchedule(ctx context.Context, job cw.Res) {
	got := backupStoredSchedule(job)
	m.RepeatEveryHours, m.RepeatEveryDays, m.RepeatEveryMonths = types.Int64Null(), types.Int64Null(), types.Int64Null()
	m.RepeatEveryWeekDays = types.SetNull(types.StringType)
	switch got.kind {
	case "hourly":
		m.RepeatEveryHours = types.Int64Value(got.interval)
	case "daily":
		m.RepeatEveryDays = types.Int64Value(got.interval)
	case "monthly":
		m.RepeatEveryMonths = types.Int64Value(got.interval)
	case "weekly":
		m.RepeatEveryWeekDays, _ = types.SetValueFrom(ctx, types.StringType, got.days)
	}
}

// The count of devices is the number of ids stored with the job, not the number of devices that exist, so a device that
// is deleted from Crosswork does not change it. A device list whose count differs was edited in Crosswork: the list is
// emptied in the state so that the plan puts the configured one back. A group has no fixed count and is not compared.
func (m *ConfigBackupJobs) setBackupDevices(ctx context.Context, job cw.Res) {
	if m.Devices.IsNull() {
		return
	}
	if job.Get("config_backup_restore_job.device_count").Int() != int64(len(m.Devices.Elements())) {
		m.Devices, _ = types.SetValueFrom(ctx, types.StringType, []string{})
	}
}

// waitWhileBackupRunning waits until the job is no longer running. A job that is deleted while a backup runs comes back
// as a completed job with the same name once the run ends, and that job blocks the next create.
func waitWhileBackupRunning(c *cw.Client, name string, wait time.Duration) (cw.Res, bool, error) {
	deadline := time.Now().Add(wait)
	for {
		res, found, err := readBackupJob(c, name)
		if err != nil || !found {
			return res, found, err
		}
		if res.Get("config_backup_restore_job.job.status").String() != "RUNNING" {
			return res, true, nil
		}
		if time.Now().After(deadline) {
			return res, true, fmt.Errorf("the backup job %s is still running after %s; delete it again when the run has ended", name, wait)
		}
		time.Sleep(backupPollInterval)
	}
}

// deleteBackupJob deletes a job that is not running and checks that it is gone.
func deleteBackupJob(c *cw.Client, name string, wait time.Duration) error {
	if _, _, err := waitWhileBackupRunning(c, name, wait); err != nil {
		return err
	}
	if res, err := c.Delete(backupJobsPath + "config-backup-restore-job/" + url.PathEscape(name)); err != nil {
		return fmt.Errorf("%w, %s", err, res.String())
	}
	_, found, err := readBackupJob(c, name)
	if err != nil {
		return err
	}
	if found {
		return fmt.Errorf("the backup job %s still exists after the delete", name)
	}
	return nil
}

// backupDeleteWait is the longest wait for a running job: the provider timeout (max_timeout).
func backupDeleteWait(c *cw.Client) time.Duration {
	return time.Duration(c.DefaultMaxAsyncWaitTime) * time.Second
}
