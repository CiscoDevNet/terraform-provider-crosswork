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
	"fmt"

	"github.com/CiscoDevNet/terraform-provider-crosswork/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	cw "github.com/netascode/go-crosswork"
)

var _ datasource.DataSource = &ConfigTemplatesDataSource{}
var _ datasource.DataSourceWithConfigure = &ConfigTemplatesDataSource{}

func NewConfigTemplatesDataSource() datasource.DataSource {
	return &ConfigTemplatesDataSource{}
}

type ConfigTemplatesDataSource struct {
	clients map[string]*cw.Client
}

type configTemplatesData struct {
	ConfigTemplates
	LastDeployedStatus types.String `tfsdk:"last_deployed_status"`
}

func (d *ConfigTemplatesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config_templates"
}

func (d *ConfigTemplatesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	str := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: helpers.NewAttributeDescription(desc).String, Computed: true}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: helpers.NewAttributeDescription("This data source can read a Device Configuration Template.").String,

		Attributes: map[string]schema.Attribute{
			"instance": schema.StringAttribute{
				MarkdownDescription: "Select an instance of the provider configuration by its name. Leave it unset to use the default instance.",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object, the template name",
				Required:            true,
			},
			"name":         str("Template name"),
			"configlet":    str("The script"),
			"description":  str("Description"),
			"notes":        str("Note of the latest version"),
			"category":     str("Category of the template"),
			"tags":         schema.SetAttribute{MarkdownDescription: helpers.NewAttributeDescription("Labels of the template").String, ElementType: types.StringType, Computed: true},
			"device_types": schema.SetAttribute{MarkdownDescription: helpers.NewAttributeDescription("Device types the template is meant for").String, ElementType: types.StringType, Computed: true},
			"users":        schema.SetAttribute{MarkdownDescription: helpers.NewAttributeDescription("Users that may deploy the template").String, ElementType: types.StringType, Computed: true},
			"read_template": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Whether the template is a read template").String, Computed: true},
			"version": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("The latest version of the template").String, Computed: true},
			"last_deployed_status": str("Status of the last deployment of the template, for example `SUCCESS`, `FAILED`, `PARTIAL` or `NOT_DEPLOYED`"),
			"variables": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variables of the latest version, in the order the controller returns them").String,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":         str("Variable name"),
						"display_name": str("Name shown in the Crosswork UI"),
						"description":  str("Description of the variable"),
						"type":         str("Type of the variable"),
						"value":        str("The value of the variable"),
						"options":      schema.ListAttribute{MarkdownDescription: helpers.NewAttributeDescription("The choices of a dropdown or radio button").String, ElementType: types.StringType, Computed: true},
						"mandatory":    schema.BoolAttribute{MarkdownDescription: helpers.NewAttributeDescription("Whether the variable must have a value").String, Computed: true},
					},
				},
			},
		},
	}
}

func (d *ConfigTemplatesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	d.clients = req.ProviderData.(*CwProviderData).Clients
}

func (d *ConfigTemplatesDataSource) clientFor(ctx context.Context, instance string, diags *diag.Diagnostics) (cw.Client, bool) {
	return clientFor(ctx, d.clients, instance, diags)
}

func (d *ConfigTemplatesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config configTemplatesData
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, ok := d.clientFor(ctx, config.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}
	name := config.Id.ValueString()
	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", name))

	res, found, err := ctGetTemplate(&c, name)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s", err))
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", fmt.Sprintf("The template %q does not exist", name))
		return
	}
	// Nothing in the model yet: an empty text or list comes back as is.
	m := ConfigTemplates{Instance: config.Instance, Variables: types.ListNull(configTemplateVariableType),
		Tags: types.SetNull(types.StringType), DeviceTypes: types.SetNull(types.StringType), Users: types.SetNull(types.StringType),
		Description: types.StringValue(""), Notes: types.StringValue("")}
	resp.Diagnostics.Append(m.fromAPI(ctx, res)...)
	config.ConfigTemplates = m
	config.LastDeployedStatus = types.StringValue(res.Get("last_deployed_status").String())
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", name))
}
