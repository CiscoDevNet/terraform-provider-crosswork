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

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ConfigTemplateJobVariable struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

var configTemplateJobVariableType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"name":  types.StringType,
	"value": types.StringType,
}}

type ConfigTemplateJobDevice struct {
	Variables types.List `tfsdk:"variables"`
}

var configTemplateJobDeviceType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"variables": types.ListType{ElemType: configTemplateJobVariableType},
}}

type ConfigTemplateJobs struct {
	Id                 types.String `tfsdk:"id"`
	Instance           types.String `tfsdk:"instance"`
	TemplateName       types.String `tfsdk:"template_name"`
	Version            types.Int64  `tfsdk:"version"`
	BackupBeforeDeploy types.Bool   `tfsdk:"backup_before_deploy"`
	RollbackOnFailure  types.Bool   `tfsdk:"rollback_on_failure"`
	DeploymentTimeout  types.Int64  `tfsdk:"deployment_timeout"`
	Trigger            types.String `tfsdk:"trigger"`
	Devices            types.Map    `tfsdk:"devices"`
}

// The values of each device, by the inventory id of the device.
func ctDeviceValues(ctx context.Context, devices types.Map) (map[string][]ctValue, diag.Diagnostics) {
	var diags diag.Diagnostics
	out := map[string][]ctValue{}
	if devices.IsNull() || devices.IsUnknown() {
		return out, diags
	}
	var items map[string]ConfigTemplateJobDevice
	diags.Append(devices.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return out, diags
	}
	for name, d := range items {
		values := []ctValue{}
		if !d.Variables.IsNull() && !d.Variables.IsUnknown() {
			var vars []ConfigTemplateJobVariable
			diags.Append(d.Variables.ElementsAs(ctx, &vars, false)...)
			for _, v := range vars {
				values = append(values, ctValue{Name: v.Name.ValueString(), Value: v.Value.ValueString()})
			}
		}
		out[name] = values
	}
	return out, diags
}

// The devices of the state that the names pick, taken from the first map that has them.
func ctSubsetDevices(names []string, from ...types.Map) types.Map {
	elems := map[string]attr.Value{}
	for _, name := range names {
		for _, m := range from {
			if m.IsNull() || m.IsUnknown() {
				continue
			}
			if v, ok := m.Elements()[name]; ok {
				elems[name] = v
				break
			}
		}
	}
	return types.MapValueMust(configTemplateJobDeviceType, elems)
}
