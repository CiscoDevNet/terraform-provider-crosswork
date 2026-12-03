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
	"regexp"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-crosswork/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	cw "github.com/netascode/go-crosswork"
)

var _ resource.Resource = &ConfigTemplatesResource{}
var _ resource.ResourceWithImportState = &ConfigTemplatesResource{}

func NewConfigTemplatesResource() resource.Resource {
	return &ConfigTemplatesResource{}
}

type ConfigTemplatesResource struct {
	clients map[string]*cw.Client
}

var ctTemplateName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,149}$`)

var ctVariableTypes = []string{"string", "integer", "ipv4Address", "dropdown", "radioButton", "checkbox", "textArea"}

func (r *ConfigTemplatesResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config_templates"
}

func ctVariableAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{
			MarkdownDescription: helpers.NewAttributeDescription("Variable name, as used in the script").String,
			Required:            true,
			Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
		},
		"display_name": schema.StringAttribute{
			MarkdownDescription: helpers.NewAttributeDescription("Name shown in the Crosswork UI; the name of the variable when it is not set").String,
			Optional:            true,
		},
		"description": schema.StringAttribute{
			MarkdownDescription: helpers.NewAttributeDescription("Description of the variable").String,
			Optional:            true,
		},
		"type": schema.StringAttribute{
			MarkdownDescription: helpers.NewAttributeDescription("Type of the variable").AddStringEnumDescription(ctVariableTypes...).String,
			Required:            true,
			Validators:          []validator.String{stringvalidator.OneOf(ctVariableTypes...)},
		},
		"value": schema.StringAttribute{
			MarkdownDescription: helpers.NewAttributeDescription("The value of the variable, always as text; `true` or `false` for a checkbox").String,
			Required:            true,
		},
		"options": schema.ListAttribute{
			MarkdownDescription: helpers.NewAttributeDescription("The choices of a dropdown or radio button").String,
			ElementType:         types.StringType,
			Optional:            true,
		},
		"mandatory": schema.BoolAttribute{
			MarkdownDescription: helpers.NewAttributeDescription("The variable must have a value when the template is deployed").AddDefaultValueDescription("false").String,
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
	}
}

func (r *ConfigTemplatesResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: helpers.NewAttributeDescription("This resource can manage a Device Configuration Template.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"instance": schema.StringAttribute{
				MarkdownDescription: "Select an instance of the provider configuration by its name. Leave it unset to use the default instance.",
				Optional:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Template name, 1 to 149 letters, digits, underscores and hyphens").String,
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{stringvalidator.RegexMatches(ctTemplateName, "must be 1 to 149 letters, digits, underscores and hyphens")},
			},
			"configlet": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("The script, written in Velocity (VTL) with `${variable}` references").String,
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Description").String,
				Optional:            true,
			},
			"notes": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Note of the version").String,
				Optional:            true,
			},
			"tags": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Labels of the template").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
			"category": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Category of the template").AddStringEnumDescription("DEVICE", "INTERFACE", "MODULE").AddDefaultValueDescription("DEVICE").String,
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("DEVICE"),
				Validators:          []validator.String{stringvalidator.OneOf("DEVICE", "INTERFACE", "MODULE")},
			},
			"device_types": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Device types the template is meant for").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
			"users": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Users that may deploy the template").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
			"read_template": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Make a read template, which is meant for show commands").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"version": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Version of the template. A higher version adds a version and keeps the older one, the same version is overwritten, and a lower version is refused").AddDefaultValueDescription("1").String,
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(1),
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"variables": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variables of the script").String,
				Optional:            true,
				Validators:          []validator.List{listvalidator.SizeAtLeast(1)},
				NestedObject:        schema.NestedAttributeObject{Attributes: ctVariableAttributes()},
			},
		},
	}
}

func (r *ConfigTemplatesResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clients = req.ProviderData.(*CwProviderData).Clients
}

func (r *ConfigTemplatesResource) clientFor(ctx context.Context, instance string, diags *diag.Diagnostics) (cw.Client, bool) {
	return clientFor(ctx, r.clients, instance, diags)
}

func (r *ConfigTemplatesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var plan ConfigTemplates
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, ok := r.clientFor(ctx, plan.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}
	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Name.ValueString()))

	t, d := plan.content(ctx)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	// The answer is 204 without an id: the name is the id.
	if _, err := c.Post(ctPath+"/templates", t.body(), cw.NoLogPayload); err != nil {
		if strings.Contains(err.Error(), "already present") {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("A template named %q exists already (POST): import it with terraform import, got error: %s", t.Name, err))
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s", err))
		return
	}
	plan.Id = plan.Name
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Name.ValueString()))
}

func (r *ConfigTemplatesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var state ConfigTemplates
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, ok := r.clientFor(ctx, state.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}
	name := state.Id.ValueString()
	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", name))

	res, found, err := ctGetTemplate(&c, name)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s", err))
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(state.fromAPI(ctx, res)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", name))
}

func (r *ConfigTemplatesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var plan ConfigTemplates
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, ok := r.clientFor(ctx, plan.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}
	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Id.ValueString()))

	t, d := plan.content(ctx)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	// A higher version adds a version, the same version is overwritten, a lower one is a 400 that the controller explains.
	if _, err := c.Put(ctPath+"/templates", t.body(), cw.NoLogPayload); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PUT), got error: %s", err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))
}

func (r *ConfigTemplatesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var state ConfigTemplates
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, ok := r.clientFor(ctx, state.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}
	name := state.Id.ValueString()
	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", name))

	// The delete removes the deployment records of the template and leaves the configuration on the devices. A name that is
	// already gone is a 500, so a failure is judged by reading the template again.
	if err := ctDeleteTemplate(&c, name); err != nil {
		if _, found, rerr := ctGetTemplate(&c, name); rerr != nil || found {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to delete object (DELETE), got error: %s", err))
			return
		}
	}
	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", name))
}

func (r *ConfigTemplatesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, ",")
	if len(idParts) != 1 || idParts[0] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: <name>. Got: %q", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), idParts[0])...)
}
