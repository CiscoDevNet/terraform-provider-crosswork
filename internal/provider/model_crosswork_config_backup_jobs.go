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
	"context"

	"github.com/CiscoDevNet/terraform-provider-crosswork/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types
type ConfigBackupJobs struct {
	Instance            types.String `tfsdk:"instance"`
	Id                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	StartAtTime         types.String `tfsdk:"start_at_time"`
	RepeatEveryHours    types.Int64  `tfsdk:"repeat_every_hours"`
	RepeatEveryDays     types.Int64  `tfsdk:"repeat_every_days"`
	RepeatEveryWeekDays types.Set    `tfsdk:"repeat_every_week_days"`
	RepeatEveryMonths   types.Int64  `tfsdk:"repeat_every_months"`
	Devices             types.Set    `tfsdk:"devices"`
	DeviceGroups        types.Set    `tfsdk:"device_groups"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath
func (data ConfigBackupJobs) getPath() string {
	return "/crosswork/config/v1/schedule-config-backup-job"
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin getFallbackPath

// End of section. //template:end getFallbackPath

// Section below is generated&owned by "gen/generator.go". //template:begin getPathDelete

// End of section. //template:end getPathDelete

// Section below is generated&owned by "gen/generator.go". //template:begin getPathGet

// End of section. //template:end getPathGet

// Section below is generated&owned by "gen/generator.go". //template:begin getPathPost

// End of section. //template:end getPathPost

// Section below is generated&owned by "gen/generator.go". //template:begin getPathPut

// End of section. //template:end getPathPut

// Section below is generated&owned by "gen/generator.go". //template:begin getPathPlan

// End of section. //template:end getPathPlan

// Section below is generated&owned by "gen/generator.go". //template:begin readGet

// End of section. //template:end readGet

// Section below is generated&owned by "gen/generator.go". //template:begin getPathIdQuery

// End of section. //template:end getPathIdQuery

// Section below is generated&owned by "gen/generator.go". //template:begin toBody
func (data ConfigBackupJobs) toBody(ctx context.Context, state ConfigBackupJobs) string {
	body := ""
	put := false
	if state.Id.ValueString() != "" {
		put = true
	}
	_ = put
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	if !data.StartAtTime.IsNull() {
		body, _ = sjson.Set(body, "start_at_time", data.StartAtTime.ValueString())
	}
	if !data.RepeatEveryHours.IsNull() {
		body, _ = sjson.Set(body, "repeat_every_hours", data.RepeatEveryHours.ValueInt64())
	}
	if !data.RepeatEveryDays.IsNull() {
		body, _ = sjson.Set(body, "repeat_every_days", data.RepeatEveryDays.ValueInt64())
	}
	if !data.RepeatEveryWeekDays.IsNull() {
		var values []string
		data.RepeatEveryWeekDays.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "repeat_every_week_days", values)
	}
	if !data.RepeatEveryMonths.IsNull() {
		body, _ = sjson.Set(body, "repeat_every_months", data.RepeatEveryMonths.ValueInt64())
	}
	if !data.Devices.IsNull() {
		var values []string
		data.Devices.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "devices", values)
	}
	if !data.DeviceGroups.IsNull() {
		var values []string
		data.DeviceGroups.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "device_groups", values)
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody
func (data *ConfigBackupJobs) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("start_at_time"); value.Exists() {
		data.StartAtTime = types.StringValue(value.String())
	} else {
		data.StartAtTime = types.StringNull()
	}
	if value := res.Get("repeat_every_hours"); value.Exists() {
		data.RepeatEveryHours = types.Int64Value(value.Int())
	} else {
		data.RepeatEveryHours = types.Int64Null()
	}
	if value := res.Get("repeat_every_days"); value.Exists() {
		data.RepeatEveryDays = types.Int64Value(value.Int())
	} else {
		data.RepeatEveryDays = types.Int64Null()
	}
	if value := res.Get("repeat_every_week_days"); value.Exists() && len(value.Array()) > 0 {
		data.RepeatEveryWeekDays = helpers.GetStringSet(value.Array())
	} else {
		data.RepeatEveryWeekDays = types.SetNull(types.StringType)
	}
	if value := res.Get("repeat_every_months"); value.Exists() {
		data.RepeatEveryMonths = types.Int64Value(value.Int())
	} else {
		data.RepeatEveryMonths = types.Int64Null()
	}
	if value := res.Get("devices"); value.Exists() && len(value.Array()) > 0 {
		data.Devices = helpers.GetStringSet(value.Array())
	} else {
		data.Devices = types.SetNull(types.StringType)
	}
	if value := res.Get("device_groups"); value.Exists() && len(value.Array()) > 0 {
		data.DeviceGroups = helpers.GetStringSet(value.Array())
	} else {
		data.DeviceGroups = types.SetNull(types.StringType)
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin updateFromBody
func (data *ConfigBackupJobs) updateFromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("start_at_time"); value.Exists() && !data.StartAtTime.IsNull() {
		data.StartAtTime = types.StringValue(value.String())
	} else {
		data.StartAtTime = types.StringNull()
	}
	if value := res.Get("repeat_every_hours"); value.Exists() && !data.RepeatEveryHours.IsNull() {
		data.RepeatEveryHours = types.Int64Value(value.Int())
	} else {
		data.RepeatEveryHours = types.Int64Null()
	}
	if value := res.Get("repeat_every_days"); value.Exists() && !data.RepeatEveryDays.IsNull() {
		data.RepeatEveryDays = types.Int64Value(value.Int())
	} else {
		data.RepeatEveryDays = types.Int64Null()
	}
	if value := res.Get("repeat_every_week_days"); value.Exists() && !data.RepeatEveryWeekDays.IsNull() {
		data.RepeatEveryWeekDays = helpers.GetStringSet(value.Array())
	} else {
		data.RepeatEveryWeekDays = types.SetNull(types.StringType)
	}
	if value := res.Get("repeat_every_months"); value.Exists() && !data.RepeatEveryMonths.IsNull() {
		data.RepeatEveryMonths = types.Int64Value(value.Int())
	} else {
		data.RepeatEveryMonths = types.Int64Null()
	}
	if value := res.Get("devices"); value.Exists() && !data.Devices.IsNull() {
		data.Devices = helpers.GetStringSet(value.Array())
	} else {
		data.Devices = types.SetNull(types.StringType)
	}
	if value := res.Get("device_groups"); value.Exists() && !data.DeviceGroups.IsNull() {
		data.DeviceGroups = helpers.GetStringSet(value.Array())
	} else {
		data.DeviceGroups = types.SetNull(types.StringType)
	}
}

// End of section. //template:end updateFromBody

// Section below is generated&owned by "gen/generator.go". //template:begin isNull
func (data *ConfigBackupJobs) isNull(ctx context.Context, res gjson.Result) bool {
	if !data.StartAtTime.IsNull() {
		return false
	}
	if !data.RepeatEveryHours.IsNull() {
		return false
	}
	if !data.RepeatEveryDays.IsNull() {
		return false
	}
	if !data.RepeatEveryWeekDays.IsNull() {
		return false
	}
	if !data.RepeatEveryMonths.IsNull() {
		return false
	}
	if !data.Devices.IsNull() {
		return false
	}
	if !data.DeviceGroups.IsNull() {
		return false
	}
	return true
}

// End of section. //template:end isNull
