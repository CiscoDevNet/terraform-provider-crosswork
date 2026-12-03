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
	"fmt"
	"net/url"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-crosswork/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	cw "github.com/netascode/go-crosswork"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &ConfigBackupJobsResource{}

func NewConfigBackupJobsResource() resource.Resource {
	return &ConfigBackupJobsResource{}
}

type ConfigBackupJobsResource struct {
	clients               map[string]*cw.Client
	AllowExistingOnCreate bool
	cache                 *ThreadSafeCache
}

func (r *ConfigBackupJobsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config_backup_jobs"
}

func (r *ConfigBackupJobsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource schedules a backup of the configuration of devices.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"instance": schema.StringAttribute{
				MarkdownDescription: "Select an instance of the provider configuration by its name. Leave it unset to use the default instance.",
				Optional:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the backup job. It starts with a letter or digit, may contain letters, digits, `_`, `@`, `.`, `:` and `-`, and is at most 128 characters long").String,
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"start_at_time": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Start of the schedule, in UTC, as `YYYY-MM-DDTHH:MM:SSZ`. It must be in the future when the job is created or updated, as Crosswork refuses a start in the past. Once the start has passed, move it to a future time to change the job").String,
				Required:            true,
			},
			"repeat_every_hours": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Repeat the backup every this many hours. Set exactly one of `repeat_every_hours`, `repeat_every_days`, `repeat_every_week_days` and `repeat_every_months`").AddIntegerRangeDescription(1, 23).String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 23),
				},
			},
			"repeat_every_days": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Repeat the backup every this many days").AddIntegerRangeDescription(1, 31).String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 31),
				},
			},
			"repeat_every_week_days": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Repeat the backup every week on these days, from `MONDAY`, `TUESDAY`, `WEDNESDAY`, `THURSDAY`, `FRIDAY`, `SATURDAY` and `SUNDAY`").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
			"repeat_every_months": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Repeat the backup every this many months").AddIntegerRangeDescription(1, 12).String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 12),
				},
			},
			"devices": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Inventory ids of the devices to back up. Set either `devices` or `device_groups`").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
			"device_groups": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Ids of the device groups to back up. Set either `devices` or `device_groups`").String,
				ElementType:         types.StringType,
				Optional:            true,
			},
		},
	}
}

func (r *ConfigBackupJobsResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.clients = req.ProviderData.(*CwProviderData).Clients
	r.AllowExistingOnCreate = req.ProviderData.(*CwProviderData).AllowExistingOnCreate
	r.cache = req.ProviderData.(*CwProviderData).Cache
}

// clientFor returns the client of the selected instance, bound to ctx. An empty
// instance selects the default client. An unknown instance adds an error to diags.
func (r *ConfigBackupJobsResource) clientFor(ctx context.Context, instance string, diags *diag.Diagnostics) (cw.Client, bool) {
	return clientFor(ctx, r.clients, instance, diags)
}

// End of section. //template:end model

func (r *ConfigBackupJobsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var plan ConfigBackupJobs

	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	c, ok := r.clientFor(ctx, plan.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Name.ValueString()))

	// Manually managed: the devices are looked up by inventory id, and Crosswork answers 202 for a schedule it then drops,
	// so the job is read back and must be there with the recurrence that was sent.
	schedule, err := plan.schedule(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}
	devices, groups, err := plan.targets(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}
	uuids, err := backupDeviceUUIDs(&c, devices)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to look up the devices, got error: %s", err))
		return
	}
	body := backupJobBody(plan.Name.ValueString(), plan.StartAtTime.ValueString(), schedule, uuids, groups)
	res, err := c.Post(backupJobsPath+"schedule-config-backup-job", body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s, %s", err, res.String()))
		return
	}
	plan.Id = types.StringValue(plan.Name.ValueString())
	job, err := waitForBackupJob(&c, plan.Name.ValueString(), backupCreateWait)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}
	if diff := backupScheduleMismatch(job, schedule); diff != "" {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Crosswork stored a different schedule than was sent: %s", diff))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end create

func (r *ConfigBackupJobsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var state ConfigBackupJobs

	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	c, ok := r.clientFor(ctx, state.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Id.String()))

	// Manually managed: a job that does not exist answers 200 with an empty body. Crosswork returns neither the start
	// time of a weekly or monthly job nor the devices or groups, so those stay as configured; the recurrence and the
	// number of devices are what can differ.
	job, found, err := readBackupJob(&c, state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (POST), got error: %s, %s", err, job.String()))
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	state.Name = types.StringValue(state.Id.ValueString())
	state.setBackupSchedule(ctx, job)
	state.setBackupDevices(ctx, job)

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Id.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read

func (r *ConfigBackupJobsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var plan, state ConfigBackupJobs

	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	c, ok := r.clientFor(ctx, plan.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Id.ValueString()))

	// Manually managed: the start time is always sent, as the Crosswork UI does. Without it Crosswork anchors the
	// schedule at the update time, and with a start in the past (a job that has started) it answers 400. A value
	// it does not accept is answered with 204 and the old schedule stays, so the job is read back and compared.
	schedule, err := plan.schedule(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}
	devices, groups, err := plan.targets(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Configuration", err.Error())
		return
	}
	uuids, err := backupDeviceUUIDs(&c, devices)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to look up the devices, got error: %s", err))
		return
	}
	body := backupJobBody(plan.Id.ValueString(), plan.StartAtTime.ValueString(), schedule, uuids, groups)
	res, err := c.Patch(backupJobsPath+"config-backup-job", body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PATCH), got error: %s, %s", err, res.String()))
		return
	}
	job, found, err := readBackupJob(&c, plan.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (POST), got error: %s", err))
		return
	}
	if !found {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("The backup job %s does not exist after the update", plan.Id.ValueString()))
		return
	}
	if diff := backupScheduleMismatch(job, schedule); diff != "" {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Crosswork kept a different schedule than was sent (status %s): %s", job.Get("config_backup_restore_job.job.status").String(), diff))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end update

func (r *ConfigBackupJobsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	applyProviderMeta(r.clients, ctx, req.ProviderMeta)
	var state ConfigBackupJobs

	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	c, ok := r.clientFor(ctx, state.Instance.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Id.ValueString()))

	// Manually managed: a job that is deleted while a backup runs comes back as a completed job, so a running job is
	// waited for, up to the provider timeout (max_timeout).
	if err := deleteBackupJob(&c, state.Id.ValueString(), backupDeleteWait(&c)); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to delete object (DELETE), got error: %s", err))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Id.ValueString()))

	resp.State.RemoveResource(ctx)
}

// End of section. //template:end delete

// Section below is generated&owned by "gen/generator.go". //template:begin import
// End of section. //template:end import

// Section below is generated&owned by "gen/generator.go". //template:begin readcache
func (r *ConfigBackupJobsResource) ReadCache(ctx context.Context, c *cw.Client, req resource.ReadRequest, state ConfigBackupJobs, params string) (cw.Res, error) {
	var err error
	cacheKey := "ConfigBackupJobs::" + state.Instance.ValueString() + "::"

	_, cacheSuffix, found := strings.Cut(params, "?")
	queryPart, err := url.ParseQuery(cacheSuffix)
	if err == nil {
		delete(queryPart, "id")
		newQuery := queryPart.Encode()
		cacheSuffix = "?" + newQuery
		cacheKey += cacheSuffix
	}

	cachedValue, found := r.cache.Get(cacheKey)
	if found {
		tflog.Debug(ctx, fmt.Sprintf("hit cache for %s", cacheKey))
		cwRes, ok := cachedValue.(cw.Res)
		if ok {
			return cwRes, nil
		}
		tflog.Info(ctx, fmt.Sprintf("Invalid cache entry type for %s", cacheKey))
		r.cache.Delete(cacheKey)
	}
	res, err := c.Get(state.getPath() + params)
	singleRes := res
	if err == nil {
		tflog.Debug(ctx, fmt.Sprintf("set cache for %s", cacheKey))
		r.cache.Set(cacheKey, res)
	}
	return singleRes, err
}

// End of section. //template:end readcache
