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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	cw "github.com/netascode/go-crosswork"
	"github.com/tidwall/gjson"
)

const (
	ctPath = "/crosswork/config/v1"

	// ctLockKey names the lock that the deployments share: two deployments to one device at the same time fail on
	// the device lock and can leave NSO with a partial copy of the device.
	ctLockKey = "config-templates"
)

// The waits are variables so the tests can shorten them.
var (
	ctJobPostTimeout  = 60 * time.Second
	ctJobPollInterval = 5 * time.Second
	// ctSerialize is a variable so the test of the lock can turn it off.
	ctSerialize = true
)

// A variable of a template, as the controller keeps it.
type ctVar struct {
	Name        string
	DisplayName string
	Description string
	Type        string
	Value       string
	Options     []string
	Mandatory   bool
}

type ctTemplate struct {
	Name         string
	Configlet    string
	Description  string
	Notes        string
	Tags         []string
	Category     string
	DeviceTypes  []string
	Users        []string
	ReadTemplate bool
	Version      int64
	Variables    []ctVar
}

func ctJSON(v any) string { return gcJSON(v) }

// The controller does not apply the default value of a variable at render time, so the value of a variable is also its default.
func (t ctTemplate) body() string {
	vars := make([]any, 0, len(t.Variables))
	for _, v := range t.Variables {
		display := v.DisplayName
		if display == "" {
			display = v.Name
		}
		vars = append(vars, map[string]any{"name": v.Name, "display_name": display, "description": v.Description, "type": v.Type,
			"default_value": v.Value, "is_mandatory": v.Mandatory, "options": nonNil(v.Options)})
	}
	return ctJSON(map[string]any{
		"name": t.Name, "version": t.Version, "notes": t.Notes, "description": t.Description, "is_read": t.ReadTemplate,
		"device_type": nonNil(t.DeviceTypes), "category": t.Category, "transport": "CLI", "tagList": nonNil(t.Tags),
		"accessList": nonNil(t.Users), "configlet": t.Configlet, "variables": vars, "type": "USER_DEFINED_SIMPLE",
	})
}

// A missing name is an empty list with HTTP 200, not a 404.
func ctGetTemplate(c *cw.Client, name string) (gjson.Result, bool, error) {
	res, err := c.Get(ctPath+"/templates/"+url.PathEscape(name), cw.NoLogPayload)
	if err != nil {
		return gjson.Result{}, false, err
	}
	list := res.Get("templates").Array()
	if len(list) == 0 {
		return gjson.Result{}, false, nil
	}
	return list[0], true, nil
}

func ctDeleteTemplate(c *cw.Client, name string) error {
	_, err := c.DeleteBody(ctPath+"/templates", ctJSON(map[string]any{"templateName": []string{name}}), cw.NoLogPayload)
	return err
}

func ctLock() []func(*cw.Req) {
	if !ctSerialize {
		return nil
	}
	return []func(*cw.Req){cw.UseMutexKey(ctLockKey)}
}

// A device of a deploy: the uuid goes to the controller, the inventory id names its row in the result (probe p26: not the host name,
// which can be empty or shared by several devices).
type ctDevice struct {
	Name   string
	UUID   string
	Values []ctValue
}

type ctValue struct {
	Name  string
	Value string
}

type ctDeployParams struct {
	Template string
	Version  int64
	Backup   bool
	Rollback bool
}

// One entry per device with every value, never a GLOBAL entry: the controller applies no default at render time.
func ctDeployBody(p ctDeployParams, devices []ctDevice) string {
	uuids := make([]string, 0, len(devices))
	details := make([]any, 0, len(devices))
	for _, d := range devices {
		uuids = append(uuids, d.UUID)
		vars := make([]any, 0, len(d.Values))
		for _, v := range d.Values {
			vars = append(vars, map[string]any{"name": v.Name, "value": v.Value})
		}
		details = append(details, map[string]any{"version": p.Version, "device_uuid": d.UUID, "variables": vars})
	}
	return ctJSON(map[string]any{
		"template_name": p.Template, "version": p.Version, "device_uuids": map[string]any{"device_uuids": uuids}, "details": details,
		"additional_params": map[string]any{"backup_before_deploy": p.Backup, "rollback_on_failure": p.Rollback},
	})
}

func ctDeploymentPath(id string) string {
	// The id holds colons, which the controller wants encoded.
	return ctPath + "/templates/deploy-template/" + strings.ReplaceAll(url.PathEscape(id), ":", "%3A")
}

func ctFinal(status string) bool {
	return status != "" && status != "IN_PROGRESS" && status != "NOT_STARTED"
}

// The controller never refuses a deploy for a device that is not ready; the job then stays NOT_STARTED for ever.
var errCtNotFinished = errors.New("the job did not finish")

// ctWaitJob polls the deployment until every device has a final status. A row names its device by the inventory id.
func ctWaitJob(c *cw.Client, id string, count int, timeout time.Duration, rows *[]gjson.Result) func(context.Context, cw.Res) error {
	return func(ctx context.Context, _ cw.Res) error {
		deadline := time.Now().Add(timeout)
		for {
			res, err := c.Post(ctDeploymentPath(id)+"/query", "{}", cw.NoLogPayload, cw.NoResultCheck, cw.Context(ctx))
			if err != nil {
				return err
			}
			details := res.Get("details").Array()
			*rows = details
			done := len(details) >= count
			for _, d := range details {
				if !ctFinal(d.Get("status").String()) {
					done = false
				}
			}
			if done {
				return nil
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("%w within %ds", errCtNotFinished, int(timeout.Seconds()))
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(ctJobPollInterval):
			}
		}
	}
}

type ctResult struct {
	JobID string
	// Failed maps a device name to the reason; a device that took the template has no entry.
	Failed map[string]string
}

// The CLI transcript ends with the error of the device.
func ctTail(s string) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "\n", " ")), " ")
	if len(s) > 300 {
		s = "..." + s[len(s)-300:]
	}
	return s
}

// ctRunDeploy sends one deploy with every device and waits for its end, holding the lock of the deployments from the POST until
// the job is final. A job that does not finish in the timeout is deleted on the controller.
func ctRunDeploy(ctx context.Context, c *cw.Client, p ctDeployParams, devices []ctDevice, timeout time.Duration) ctResult {
	r := ctResult{Failed: map[string]string{}}
	failAll := func(format string, a ...any) {
		for _, d := range devices {
			r.Failed[d.Name] = fmt.Sprintf(format, a...)
		}
	}
	// The id of the job is known only after the POST, so the wait gets it through the response of the write.
	var rows []gjson.Result
	wait := func(ctx context.Context, res cw.Res) error {
		r.JobID = res.Get("job_id").String()
		if r.JobID == "" {
			return errors.New("the answer of the deploy has no job id")
		}
		return ctWaitJob(c, r.JobID, len(devices), timeout, &rows)(ctx, res)
	}
	mods := append([]func(*cw.Req){cw.NoLogPayload, cw.NoResultCheck, cw.Timeout(int(ctJobPostTimeout.Seconds())), cw.AfterWrite(wait)}, ctLock()...)
	_, err := c.Post(ctPath+"/templates/deploy-template", ctDeployBody(p, devices), mods...)
	var waitErr *cw.WaitError
	switch {
	case err == nil:
	case errors.As(err, &waitErr) && r.JobID != "" && errors.Is(waitErr, errCtNotFinished):
		_, _ = c.Delete(ctDeploymentPath(r.JobID), cw.NoLogPayload)
		failAll("job %s: %s; the job was deleted on the controller", r.JobID, waitErr)
		return r
	case errors.As(err, &waitErr) && r.JobID != "":
		failAll("job %s: the result could not be read: %s", r.JobID, waitErr)
		return r
	default:
		failAll("the deploy of %q could not be started: %s", p.Template, err)
		return r
	}
	byDevice := map[string]gjson.Result{}
	for _, row := range rows {
		byDevice[row.Get("device_uuid").String()] = row
	}
	for _, d := range devices {
		row, ok := byDevice[d.Name]
		switch {
		case !ok:
			r.Failed[d.Name] = fmt.Sprintf("job %s: the controller returned no result for the device", r.JobID)
		case row.Get("status").String() != "SUCCESS":
			r.Failed[d.Name] = fmt.Sprintf("job %s ended %s: %s", r.JobID, row.Get("status").String(), ctTail(row.Get("result").String()))
		}
	}
	return r
}

func ctValuesKey(values []ctValue) string {
	list := append([]ctValue(nil), values...)
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	keys := make([]string, 0, len(list))
	for _, v := range list {
		b, _ := json.Marshal([]string{v.Name, v.Value})
		keys = append(keys, string(b))
	}
	return strings.Join(keys, "\n")
}

func ctFailureMessage(failed map[string]string) string { return gcFailureMessage(failed) }

func sortStrings(s []string) { sort.Strings(s) }
