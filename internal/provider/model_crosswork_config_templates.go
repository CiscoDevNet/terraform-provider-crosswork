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
	"github.com/tidwall/gjson"
)

type ConfigTemplateVariable struct {
	Name        types.String `tfsdk:"name"`
	DisplayName types.String `tfsdk:"display_name"`
	Description types.String `tfsdk:"description"`
	Type        types.String `tfsdk:"type"`
	Value       types.String `tfsdk:"value"`
	Options     types.List   `tfsdk:"options"`
	Mandatory   types.Bool   `tfsdk:"mandatory"`
}

var configTemplateVariableType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"name":         types.StringType,
	"display_name": types.StringType,
	"description":  types.StringType,
	"type":         types.StringType,
	"value":        types.StringType,
	"options":      types.ListType{ElemType: types.StringType},
	"mandatory":    types.BoolType,
}}

type ConfigTemplates struct {
	Id           types.String `tfsdk:"id"`
	Instance     types.String `tfsdk:"instance"`
	Name         types.String `tfsdk:"name"`
	Configlet    types.String `tfsdk:"configlet"`
	Description  types.String `tfsdk:"description"`
	Notes        types.String `tfsdk:"notes"`
	Tags         types.Set    `tfsdk:"tags"`
	Category     types.String `tfsdk:"category"`
	DeviceTypes  types.Set    `tfsdk:"device_types"`
	Users        types.Set    `tfsdk:"users"`
	ReadTemplate types.Bool   `tfsdk:"read_template"`
	Version      types.Int64  `tfsdk:"version"`
	Variables    types.List   `tfsdk:"variables"`
}

func ctStringList(ctx context.Context, list types.List) ([]string, diag.Diagnostics) {
	var out []string
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}
	d := list.ElementsAs(ctx, &out, false)
	return out, d
}

func (m ConfigTemplates) content(ctx context.Context) (ctTemplate, diag.Diagnostics) {
	var diags diag.Diagnostics
	tags, d := stringsOf(ctx, m.Tags)
	diags.Append(d...)
	types_, d := stringsOf(ctx, m.DeviceTypes)
	diags.Append(d...)
	users, d := stringsOf(ctx, m.Users)
	diags.Append(d...)
	var items []ConfigTemplateVariable
	if !m.Variables.IsNull() && !m.Variables.IsUnknown() {
		diags.Append(m.Variables.ElementsAs(ctx, &items, false)...)
	}
	vars := make([]ctVar, 0, len(items))
	for _, it := range items {
		opts, d := ctStringList(ctx, it.Options)
		diags.Append(d...)
		vars = append(vars, ctVar{Name: it.Name.ValueString(), DisplayName: it.DisplayName.ValueString(), Description: it.Description.ValueString(),
			Type: it.Type.ValueString(), Value: it.Value.ValueString(), Options: opts, Mandatory: it.Mandatory.ValueBool()})
	}
	return ctTemplate{Name: m.Name.ValueString(), Configlet: m.Configlet.ValueString(), Description: m.Description.ValueString(),
		Notes: m.Notes.ValueString(), Tags: tags, Category: m.Category.ValueString(), DeviceTypes: types_, Users: users,
		ReadTemplate: m.ReadTemplate.ValueBool(), Version: m.Version.ValueInt64(), Variables: vars}, diags
}

// An empty text or list is kept null when the model has it null, so an unset attribute causes no difference.
func ctOptionalString(cur types.String, api string) types.String {
	if api == "" && cur.IsNull() {
		return types.StringNull()
	}
	return types.StringValue(api)
}

func ctOptionalSet(ctx context.Context, cur types.Set, api []string, diags *diag.Diagnostics) types.Set {
	if len(api) == 0 && cur.IsNull() {
		return types.SetNull(types.StringType)
	}
	set, d := stringSet(ctx, api)
	diags.Append(d...)
	return set
}

// The controller returns the variables in an order of its own, so they are put back in the order of the model, matched by name;
// a variable the model does not know follows, by name.
func (m *ConfigTemplates) fromAPI(ctx context.Context, r gjson.Result) diag.Diagnostics {
	var diags diag.Diagnostics
	m.Name = types.StringValue(r.Get("name").String())
	m.Id = m.Name
	m.Configlet = types.StringValue(r.Get("configlet").String())
	m.Description = ctOptionalString(m.Description, r.Get("description").String())
	m.Notes = ctOptionalString(m.Notes, r.Get("notes").String())
	m.Category = types.StringValue(r.Get("category").String())
	m.ReadTemplate = types.BoolValue(r.Get("is_read").Bool())
	m.Version = types.Int64Value(r.Get("version").Int())
	m.Tags = ctOptionalSet(ctx, m.Tags, gcStrings(r.Get("tagList")), &diags)
	m.DeviceTypes = ctOptionalSet(ctx, m.DeviceTypes, gcStrings(r.Get("device_type")), &diags)
	m.Users = ctOptionalSet(ctx, m.Users, gcStrings(r.Get("accessList")), &diags)

	api := map[string]gjson.Result{}
	var apiNames []string
	for _, v := range r.Get("variables").Array() {
		api[v.Get("name").String()] = v
		apiNames = append(apiNames, v.Get("name").String())
	}
	var current []ConfigTemplateVariable
	if !m.Variables.IsNull() && !m.Variables.IsUnknown() {
		diags.Append(m.Variables.ElementsAs(ctx, &current, false)...)
	}
	var out []ConfigTemplateVariable
	used := map[string]bool{}
	for _, cur := range current {
		v, ok := api[cur.Name.ValueString()]
		if !ok {
			continue
		}
		used[cur.Name.ValueString()] = true
		out = append(out, ctVariableFromAPI(ctx, cur, v, &diags))
	}
	sortStrings(apiNames)
	for _, name := range apiNames {
		if used[name] {
			continue
		}
		out = append(out, ctVariableFromAPI(ctx, ConfigTemplateVariable{Options: types.ListNull(types.StringType),
			DisplayName: types.StringNull(), Description: types.StringNull()}, api[name], &diags))
	}
	if len(out) == 0 {
		m.Variables = types.ListNull(configTemplateVariableType)
		return diags
	}
	list, d := types.ListValueFrom(ctx, configTemplateVariableType, out)
	diags.Append(d...)
	m.Variables = list
	return diags
}

func ctVariableFromAPI(ctx context.Context, cur ConfigTemplateVariable, v gjson.Result, diags *diag.Diagnostics) ConfigTemplateVariable {
	name := v.Get("name").String()
	out := ConfigTemplateVariable{Name: types.StringValue(name), Type: types.StringValue(v.Get("type").String()),
		Value: types.StringValue(v.Get("default_value").String()), Mandatory: types.BoolValue(v.Get("is_mandatory").Bool())}
	// The controller (and the UI) show the name when no display name is set.
	display := v.Get("display_name").String()
	if display == name && cur.DisplayName.IsNull() {
		out.DisplayName = types.StringNull()
	} else {
		out.DisplayName = types.StringValue(display)
	}
	out.Description = ctOptionalString(cur.Description, v.Get("description").String())
	opts := gcStrings(v.Get("options"))
	if len(opts) == 0 && cur.Options.IsNull() {
		out.Options = types.ListNull(types.StringType)
	} else {
		list, d := types.ListValueFrom(ctx, types.StringType, nonNil(opts))
		diags.Append(d...)
		out.Options = list
	}
	return out
}
