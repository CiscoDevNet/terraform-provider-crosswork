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

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types
type ConfigPreferences struct {
	Instance               types.String `tfsdk:"instance"`
	Id                     types.String `tfsdk:"id"`
	Timeout                types.Int64  `tfsdk:"timeout"`
	MaxBackupVersions      types.Int64  `tfsdk:"max_backup_versions"`
	MaxBackupRetentionDays types.Int64  `tfsdk:"max_backup_retention_days"`
	AlarmThreshold         types.Int64  `tfsdk:"alarm_threshold"`
	JobRetentionDays       types.Int64  `tfsdk:"job_retention_days"`
	BackupOnDeviceAdd      types.Bool   `tfsdk:"backup_on_device_add"`
	BackupOnConfigChange   types.Bool   `tfsdk:"backup_on_config_change"`
	HoldOffTimer           types.Int64  `tfsdk:"hold_off_timer"`
	CopyUsingEms           types.Bool   `tfsdk:"copy_using_ems"`
	SyslogAndTraps         types.Bool   `tfsdk:"syslog_and_traps"`
	SynchronizeWithNso     types.Bool   `tfsdk:"synchronize_with_nso"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath
func (data ConfigPreferences) getPath() string {
	return "/crosswork/config/v1/device-config-preferences/config-settings"
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin getFallbackPath

// End of section. //template:end getFallbackPath

// Section below is generated&owned by "gen/generator.go". //template:begin getPathDelete

func (data ConfigPreferences) getPathDelete() string {
	return "/crosswork/config/v1/device-config-preferences/reset-config-settings"
}

// End of section. //template:end getPathDelete

// Section below is generated&owned by "gen/generator.go". //template:begin getPathGet

func (data ConfigPreferences) getPathGet() string {
	return "/crosswork/config/v1/device-config-preferences/config-settings"
}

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
func (data ConfigPreferences) toBody(ctx context.Context, state ConfigPreferences) string {
	body := ""
	put := false
	if state.Id.ValueString() != "" {
		put = true
	}
	_ = put
	if !data.Timeout.IsNull() {
		body, _ = sjson.Set(body, "timeout", data.Timeout.ValueInt64())
	}
	if !data.MaxBackupVersions.IsNull() {
		body, _ = sjson.Set(body, "max_backups_to_retain", data.MaxBackupVersions.ValueInt64())
	}
	if !data.MaxBackupRetentionDays.IsNull() {
		body, _ = sjson.Set(body, "max_days_to_retain_backups", data.MaxBackupRetentionDays.ValueInt64())
	}
	if !data.AlarmThreshold.IsNull() {
		body, _ = sjson.Set(body, "alarm_threshold", data.AlarmThreshold.ValueInt64())
	}
	if !data.JobRetentionDays.IsNull() {
		body, _ = sjson.Set(body, "max_days_to_retain_jobs", data.JobRetentionDays.ValueInt64())
	}
	if !data.BackupOnDeviceAdd.IsNull() {
		body, _ = sjson.Set(body, "backup_config_on_device_add", data.BackupOnDeviceAdd.ValueBool())
	}
	if !data.BackupOnConfigChange.IsNull() {
		body, _ = sjson.Set(body, "backup_config_on_config_change", data.BackupOnConfigChange.ValueBool())
	}
	if !data.HoldOffTimer.IsNull() {
		body, _ = sjson.Set(body, "hold_off_timer", data.HoldOffTimer.ValueInt64())
	}
	if !data.CopyUsingEms.IsNull() {
		body, _ = sjson.Set(body, "initiate_backup_config_from_ems", data.CopyUsingEms.ValueBool())
	}
	if !data.SyslogAndTraps.IsNull() {
		body, _ = sjson.Set(body, "enable_syslog_traps_on_device", data.SyslogAndTraps.ValueBool())
	}
	if !data.SynchronizeWithNso.IsNull() {
		body, _ = sjson.Set(body, "is_nso_configured", data.SynchronizeWithNso.ValueBool())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody
func (data *ConfigPreferences) fromBody(ctx context.Context, res gjson.Result) {
	data.Id = types.StringValue("config_preferences")
	if value := res.Get("timeout"); value.Exists() {
		data.Timeout = types.Int64Value(value.Int())
	} else {
		data.Timeout = types.Int64Value(60)
	}
	if value := res.Get("max_backups_to_retain"); value.Exists() {
		data.MaxBackupVersions = types.Int64Value(value.Int())
	} else {
		data.MaxBackupVersions = types.Int64Value(10)
	}
	if value := res.Get("max_days_to_retain_backups"); value.Exists() {
		data.MaxBackupRetentionDays = types.Int64Value(value.Int())
	} else {
		data.MaxBackupRetentionDays = types.Int64Value(7)
	}
	if value := res.Get("alarm_threshold"); value.Exists() {
		data.AlarmThreshold = types.Int64Value(value.Int())
	} else {
		data.AlarmThreshold = types.Int64Value(5)
	}
	if value := res.Get("max_days_to_retain_jobs"); value.Exists() {
		data.JobRetentionDays = types.Int64Value(value.Int())
	} else {
		data.JobRetentionDays = types.Int64Value(7)
	}
	if value := res.Get("backup_config_on_device_add"); value.Exists() {
		data.BackupOnDeviceAdd = types.BoolValue(value.Bool())
	} else {
		data.BackupOnDeviceAdd = types.BoolValue(true)
	}
	if value := res.Get("backup_config_on_config_change"); value.Exists() {
		data.BackupOnConfigChange = types.BoolValue(value.Bool())
	} else {
		data.BackupOnConfigChange = types.BoolValue(false)
	}
	if value := res.Get("hold_off_timer"); value.Exists() {
		data.HoldOffTimer = types.Int64Value(value.Int())
	} else {
		data.HoldOffTimer = types.Int64Value(60)
	}
	if value := res.Get("initiate_backup_config_from_ems"); value.Exists() {
		data.CopyUsingEms = types.BoolValue(value.Bool())
	} else {
		data.CopyUsingEms = types.BoolValue(true)
	}
	if value := res.Get("enable_syslog_traps_on_device"); value.Exists() {
		data.SyslogAndTraps = types.BoolValue(value.Bool())
	} else {
		data.SyslogAndTraps = types.BoolValue(true)
	}
	if value := res.Get("is_nso_configured"); value.Exists() {
		data.SynchronizeWithNso = types.BoolValue(value.Bool())
	} else {
		data.SynchronizeWithNso = types.BoolValue(true)
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin updateFromBody
func (data *ConfigPreferences) updateFromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("timeout"); value.Exists() && !data.Timeout.IsNull() {
		data.Timeout = types.Int64Value(value.Int())
	} else if data.Timeout.ValueInt64() != 60 {
		data.Timeout = types.Int64Null()
	}
	if value := res.Get("max_backups_to_retain"); value.Exists() && !data.MaxBackupVersions.IsNull() {
		data.MaxBackupVersions = types.Int64Value(value.Int())
	} else if data.MaxBackupVersions.ValueInt64() != 10 {
		data.MaxBackupVersions = types.Int64Null()
	}
	if value := res.Get("max_days_to_retain_backups"); value.Exists() && !data.MaxBackupRetentionDays.IsNull() {
		data.MaxBackupRetentionDays = types.Int64Value(value.Int())
	} else if data.MaxBackupRetentionDays.ValueInt64() != 7 {
		data.MaxBackupRetentionDays = types.Int64Null()
	}
	if value := res.Get("alarm_threshold"); value.Exists() && !data.AlarmThreshold.IsNull() {
		data.AlarmThreshold = types.Int64Value(value.Int())
	} else if data.AlarmThreshold.ValueInt64() != 5 {
		data.AlarmThreshold = types.Int64Null()
	}
	if value := res.Get("max_days_to_retain_jobs"); value.Exists() && !data.JobRetentionDays.IsNull() {
		data.JobRetentionDays = types.Int64Value(value.Int())
	} else if data.JobRetentionDays.ValueInt64() != 7 {
		data.JobRetentionDays = types.Int64Null()
	}
	if value := res.Get("backup_config_on_device_add"); value.Exists() && !data.BackupOnDeviceAdd.IsNull() {
		data.BackupOnDeviceAdd = types.BoolValue(value.Bool())
	} else if data.BackupOnDeviceAdd.ValueBool() != true {
		data.BackupOnDeviceAdd = types.BoolNull()
	}
	if value := res.Get("backup_config_on_config_change"); value.Exists() && !data.BackupOnConfigChange.IsNull() {
		data.BackupOnConfigChange = types.BoolValue(value.Bool())
	} else if data.BackupOnConfigChange.ValueBool() != false {
		data.BackupOnConfigChange = types.BoolNull()
	}
	if value := res.Get("hold_off_timer"); value.Exists() && !data.HoldOffTimer.IsNull() {
		data.HoldOffTimer = types.Int64Value(value.Int())
	} else if data.HoldOffTimer.ValueInt64() != 60 {
		data.HoldOffTimer = types.Int64Null()
	}
	if value := res.Get("initiate_backup_config_from_ems"); value.Exists() && !data.CopyUsingEms.IsNull() {
		data.CopyUsingEms = types.BoolValue(value.Bool())
	} else if data.CopyUsingEms.ValueBool() != true {
		data.CopyUsingEms = types.BoolNull()
	}
	if value := res.Get("enable_syslog_traps_on_device"); value.Exists() && !data.SyslogAndTraps.IsNull() {
		data.SyslogAndTraps = types.BoolValue(value.Bool())
	} else if data.SyslogAndTraps.ValueBool() != true {
		data.SyslogAndTraps = types.BoolNull()
	}
	if value := res.Get("is_nso_configured"); value.Exists() && !data.SynchronizeWithNso.IsNull() {
		data.SynchronizeWithNso = types.BoolValue(value.Bool())
	} else if data.SynchronizeWithNso.ValueBool() != true {
		data.SynchronizeWithNso = types.BoolNull()
	}
}

// End of section. //template:end updateFromBody

// Section below is generated&owned by "gen/generator.go". //template:begin isNull
func (data *ConfigPreferences) isNull(ctx context.Context, res gjson.Result) bool {
	if !data.Timeout.IsNull() {
		return false
	}
	if !data.MaxBackupVersions.IsNull() {
		return false
	}
	if !data.MaxBackupRetentionDays.IsNull() {
		return false
	}
	if !data.AlarmThreshold.IsNull() {
		return false
	}
	if !data.JobRetentionDays.IsNull() {
		return false
	}
	if !data.BackupOnDeviceAdd.IsNull() {
		return false
	}
	if !data.BackupOnConfigChange.IsNull() {
		return false
	}
	if !data.HoldOffTimer.IsNull() {
		return false
	}
	if !data.CopyUsingEms.IsNull() {
		return false
	}
	if !data.SyslogAndTraps.IsNull() {
		return false
	}
	if !data.SynchronizeWithNso.IsNull() {
		return false
	}
	return true
}

// End of section. //template:end isNull
