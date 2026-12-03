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

	"github.com/CiscoDevNet/terraform-provider-crosswork/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	cw "github.com/netascode/go-crosswork"
)

var _ datasource.DataSource = &ConfigTemplateJobsDataSource{}
var _ datasource.DataSourceWithConfigure = &ConfigTemplateJobsDataSource{}

func NewConfigTemplateJobsDataSource() datasource.DataSource {
	return &ConfigTemplateJobsDataSource{}
}

type ConfigTemplateJobsDataSource struct {
	clients map[string]*cw.Client
}

type configTemplateJobDeviceData struct {
	Device types.String `tfsdk:"device"`
	Status types.String `tfsdk:"status"`
	Result types.String `tfsdk:"result"`
}

var configTemplateJobDeviceDataType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"device": types.StringType, "status": types.StringType, "result": types.StringType,
}}

type configTemplateJobsData struct {
	Id        types.String `tfsdk:"id"`
	Instance  types.String `tfsdk:"instance"`
	JobId     types.String `tfsdk:"job_id"`
	Status    types.String `tfsdk:"status"`
	LastRunAt types.String `tfsdk:"last_run_at"`
	Devices   types.List   `tfsdk:"devices"`
}

func (d *ConfigTemplateJobsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config_template_jobs"
}

func (d *ConfigTemplateJobsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	str := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: helpers.NewAttributeDescription(desc).String, Computed: true}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: helpers.NewAttributeDescription("This data source can read the last deployment of a Device Configuration Template.").String,

		Attributes: map[string]schema.Attribute{
			"instance": schema.StringAttribute{
				MarkdownDescription: "Select an instance of the provider configuration by its name. Leave it unset to use the default instance.",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object, the template name",
				Required:            true,
			},
			"job_id":      str("Id of the last deployment job, which holds the template name and the time; empty when the template was never deployed"),
			"status":      str("Result of the last run of the job, for example `SUCCESS`, `PARTIAL` or `RUN_FAILED`"),
			"last_run_at": str("Time of the last run of the job"),
			"devices": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("The result of each device of the job, sorted by device").String,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"device": str("The device, by its inventory id"),
						"status": str("Status of the deploy on the device, for example `SUCCESS` or `FAILED`"),
						"result": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("The transcript of the CLI session or the error of the device; it holds the rendered script, secrets included").String,
							Computed:            true,
							Sensitive:           true,
						},
					},
				},
			},
		},
	}
}

func (d *ConfigTemplateJobsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	d.clients = req.ProviderData.(*CwProviderData).Clients
}

func (d *ConfigTemplateJobsDataSource) clientFor(ctx context.Context, instance string, diags *diag.Diagnostics) (cw.Client, bool) {
	return clientFor(ctx, d.clients, instance, diags)
}

// The name of a job is <template>_DeployJob_<date>_<time>, so the latest job of a template has the highest name. The filter matches by
// prefix, so a template whose name starts with another one's is told apart by the full prefix.
func ctLastJob(c *cw.Client, template string) (ctJobInfo, bool, error) {
	res, err := c.Post(ctPath+"/templates/jobs/deployments/query?page=0&size=1000", ctJSON(map[string]any{"name": template}), cw.NoLogPayload, cw.ReadOnly)
	if err != nil {
		return ctJobInfo{}, false, err
	}
	prefix := template + "_DeployJob_"
	var best ctJobInfo
	found := false
	for _, j := range res.Get("jobs").Array() {
		name := j.Get("name").String()
		if !strings.HasPrefix(name, prefix) || (found && name <= best.Name) {
			continue
		}
		best = ctJobInfo{Name: name, Status: j.Get("last_run_status").String(), LastRunAt: j.Get("last_run_at").String()}
		found = true
	}
	return best, found, nil
}

type ctJobInfo struct{ Name, Status, LastRunAt string }

func (d *ConfigTemplateJobsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config configTemplateJobsData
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

	job, found, err := ctLastJob(&c, name)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (POST), got error: %s", err))
		return
	}
	rows := []configTemplateJobDeviceData{}
	config.JobId, config.Status, config.LastRunAt = types.StringNull(), types.StringNull(), types.StringNull()
	if found {
		config.JobId, config.Status, config.LastRunAt = types.StringValue(job.Name), types.StringValue(job.Status), types.StringValue(job.LastRunAt)
		res, err := c.Post(ctDeploymentPath(job.Name)+"/query", "{}", cw.NoLogPayload, cw.NoResultCheck)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve the result of the job (POST), got error: %s", err))
			return
		}
		for _, r := range res.Get("details").Array() {
			rows = append(rows, configTemplateJobDeviceData{Device: types.StringValue(r.Get("device_uuid").String()),
				Status: types.StringValue(r.Get("status").String()), Result: types.StringValue(r.Get("result").String())})
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].Device.ValueString() < rows[j].Device.ValueString() })
	}
	list, diags := types.ListValueFrom(ctx, configTemplateJobDeviceDataType, rows)
	resp.Diagnostics.Append(diags...)
	config.Devices = list
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", name))
}
