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
	"sort"
	"strings"
	"time"

	"github.com/CiscoDevNet/terraform-provider-crosswork/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	cw "github.com/netascode/go-crosswork"
)

var _ resource.Resource = &ConfigTemplateJobsResource{}

func NewConfigTemplateJobsResource() resource.Resource {
	return &ConfigTemplateJobsResource{}
}

type ConfigTemplateJobsResource struct {
	clients     map[string]*cw.Client
	deviceReady nsoDeviceConfig
}

func (r *ConfigTemplateJobsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config_template_jobs"
}

func (r *ConfigTemplateJobsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: helpers.NewAttributeDescription("This resource deploys a Device Configuration Template to devices.").String,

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
			"template_name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the template to deploy").String,
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"version": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Version of the template").AddDefaultValueDescription("1").String,
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(1),
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"backup_before_deploy": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Back up the configuration of the device before the deploy").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"rollback_on_failure": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Roll back the configuration of the device when the deploy fails").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"deployment_timeout": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Seconds to wait for the job to finish, counted from when the job starts; it only limits how long Terraform waits and is not part of the Crosswork configuration").AddIntegerRangeDescription(10, 86400).AddDefaultValueDescription("900").String,
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(900),
				Validators:          []validator.Int64{int64validator.Between(10, 86400)},
			},
			"trigger": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("A value, such as a hash of the script and its template-level values, that deploys the template again to all devices when it changes.").String,
				Optional:            true,
			},
			"devices": schema.MapNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("The devices the template is deployed to, by inventory id, each with the full set of values to send").String,
				Required:            true,
				Validators:          []validator.Map{mapvalidator.SizeAtLeast(1)},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"variables": schema.ListNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("The value of every variable of the template for this device").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Required:            true,
										Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
									},
									"value": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("The value, as text").String,
										Required:            true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (r *ConfigTemplateJobsResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clients = req.ProviderData.(*CwProviderData).Clients
	r.deviceReady = req.ProviderData.(*CwProviderData).DeviceReady
}

func (r *ConfigTemplateJobsResource) clientFor(ctx context.Context, instance string, diags *diag.Diagnostics) (cw.Client, bool) {
	return clientFor(ctx, r.clients, instance, diags)
}

type ctOutcome struct {
	state    ConfigTemplateJobs
	failures map[string]string // device name to the reason, for the devices that did not take the template
	jobID    string
}

func (o ctOutcome) failed() bool { return len(o.failures) > 0 }

func (o ctOutcome) message() string {
	return fmt.Sprintf("%d device(s) did not take the template:\n%s", len(o.failures), ctFailureMessage(o.failures))
}

// The devices that are new, or whose values changed, are deployed; when the trigger changed, the devices that did not change are
// deployed again. One deploy carries every device, each with its own values. A device that left the map is only forgotten. The state it
// returns holds the devices that are in place: all of them when nothing failed, otherwise those that succeeded plus those that were
// deployed before.
func (r *ConfigTemplateJobsResource) apply(ctx context.Context, c *cw.Client, plan ConfigTemplateJobs, old *ConfigTemplateJobs) (ctOutcome, diag.Diagnostics) {
	var diags diag.Diagnostics
	out := ctOutcome{state: plan, failures: map[string]string{}}

	planVals, d := ctDeviceValues(ctx, plan.Devices)
	diags.Append(d...)
	oldVals := map[string][]ctValue{}
	if old != nil {
		ov, d := ctDeviceValues(ctx, old.Devices)
		diags.Append(d...)
		oldVals = ov
	}
	if diags.HasError() {
		return out, diags
	}

	var changed, unchanged []string
	for name, vals := range planVals {
		if prev, ok := oldVals[name]; ok && ctValuesKey(prev) == ctValuesKey(vals) {
			unchanged = append(unchanged, name)
		} else {
			changed = append(changed, name)
		}
	}
	sort.Strings(changed)
	sort.Strings(unchanged)
	triggerChanged := old != nil && !plan.Trigger.Equal(old.Trigger)
	timeout := time.Duration(plan.DeploymentTimeout.ValueInt64()) * time.Second

	touched := append([]string(nil), changed...)
	if triggerChanged {
		touched = append(touched, unchanged...)
	}
	sort.Strings(touched)

	if len(touched) > 0 {
		// The controller never refuses a deploy for a device that is not ready: the job would wait for ever. So the provider settings decide,
		// with a reachable and admin up device at least, unless the mode is none (a job cannot run without the uuid of the device, so the
		// device must still be in the inventory).
		cfg := r.deviceReady
		switch cfg.Mode {
		case nsoModeNone:
			cfg.Mode, cfg.Timeout = nsoModePresent, 0
		case nsoModeSynced, "":
			cfg.Mode = nsoModeFull
			if r.deviceReady.Mode == "" {
				cfg.Timeout = nsoDefaultTimeout
			}
		}
		devices := nsoDeviceSet{}
		for _, name := range touched {
			devices[name] = struct{}{}
		}
		nodes, notReady, err := waitNSODevices(ctx, c, plan.Instance.ValueString(), cfg, devices)
		if err != nil {
			diags.AddError("Client Error", fmt.Sprintf("Failed to read the inventory (POST), got error: %s", err))
			return out, diags
		}
		for _, line := range notReady {
			name := strings.SplitN(line, ":", 2)[0]
			out.failures[name] = "not ready: " + strings.TrimPrefix(line, name+": ")
		}
		var deploy []ctDevice
		for _, name := range touched {
			if _, bad := out.failures[name]; bad {
				continue
			}
			n := nodes[name]
			deploy = append(deploy, ctDevice{Name: name, UUID: n.UUID, Values: planVals[name]})
		}
		if len(deploy) > 0 {
			res := ctRunDeploy(ctx, c, ctDeployParams{Template: plan.TemplateName.ValueString(), Version: plan.Version.ValueInt64(),
				Backup: plan.BackupBeforeDeploy.ValueBool(), Rollback: plan.RollbackOnFailure.ValueBool()}, deploy, timeout)
			out.jobID = res.JobID
			for dev, why := range res.Failed {
				out.failures[dev] = why
			}
		}
	}

	var fromPlan, fromOld []string
	for name := range planVals {
		if _, bad := out.failures[name]; !bad {
			fromPlan = append(fromPlan, name)
		} else if _, was := oldVals[name]; was {
			fromOld = append(fromOld, name)
		}
	}
	sort.Strings(fromPlan)
	sort.Strings(fromOld)
	merged := ctSubsetDevices(fromPlan, plan.Devices)
	if len(fromOld) > 0 && old != nil {
		all := merged.Elements()
		for k, v := range ctSubsetDevices(fromOld, old.Devices).Elements() {
			all[k] = v
		}
		merged = types.MapValueMust(configTemplateJobDeviceType, all)
	}
	out.state.Devices = merged
	// A device that was not deployed again still lacks the new trigger: keep the old one, so the next plan shows the change again.
	if triggerChanged && out.failed() && old != nil {
		out.state.Trigger = old.Trigger
	}
	return out, diags
}

func (r *ConfigTemplateJobsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var plan ConfigTemplateJobs
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, ok := r.clientFor(ctx, plan.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}
	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.TemplateName.ValueString()))

	out, diags := r.apply(ctx, &c, plan, nil)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if out.failed() {
		// No state is saved: a resource saved with an error is tainted, and the next apply would destroy it. With no state the next apply
		// deploys again, which is safe because a deploy merges.
		resp.Diagnostics.AddError("Config template deploy failed",
			out.message()+"\nNo state was saved; the devices that took the template keep it, and the next apply deploys again to all devices.")
		return
	}
	out.state.Id = out.state.TemplateName
	resp.Diagnostics.Append(resp.State.Set(ctx, &out.state)...)
	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.TemplateName.ValueString()))
}

// A deploy cannot be read back: Crosswork purges the deployment records and deletes them with the template, so the state is the record.
func (r *ConfigTemplateJobsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var state ConfigTemplateJobs
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ConfigTemplateJobsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var plan, state ConfigTemplateJobs
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, ok := r.clientFor(ctx, plan.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}
	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Id.ValueString()))

	out, diags := r.apply(ctx, &c, plan, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	out.state.Id = state.Id
	// An update that fails still saves what is in place: an update is never tainted, and the next apply retries only the devices that failed.
	resp.Diagnostics.Append(resp.State.Set(ctx, &out.state)...)
	if out.failed() {
		resp.Diagnostics.AddError("Config template deploy failed", out.message())
		return
	}
	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))
}

// A deploy has no undo, so there is nothing to remove from the devices, and the deployment records go with the template.
func (r *ConfigTemplateJobsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var state ConfigTemplateJobs
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Id.ValueString()))
}
