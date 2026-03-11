// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"terraform-provider-datalineage/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &configDataSource{}
	_ datasource.DataSourceWithConfigure = &configDataSource{}
)

func NewConfigDataSource() datasource.DataSource {
	return &configDataSource{}
}

type configDataSource struct {
	client *client.Client
}

type configDataSourceModel struct {
	Name      types.String    `tfsdk:"name"`
	Etag      types.String    `tfsdk:"etag"`
	Ingestion *ingestionModel `tfsdk:"ingestion"`
}

type ingestionModel struct {
	Rules []ruleModel `tfsdk:"rules"`
}

type ruleModel struct {
	IntegrationSelector *integrationSelectorModel `tfsdk:"integration_selector"`
	LineageEnablement   *lineageEnablementModel   `tfsdk:"lineage_enablement"`
}

type integrationSelectorModel struct {
	Integration types.String `tfsdk:"integration"`
}

type lineageEnablementModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

func (d *configDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.DatalineageClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	d.client = c
}

func (d *configDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config"
}

func (d *configDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A datalineage config for a given resource.",

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Identifier. The resource name of the config. Format: organizations/{organization_id}/locations/global/config, folders/{folder_id}/locations/global/config, projects/{projectId}/locations/global/config, projects/{project_number}/locations/global/config",
			},
			"etag": schema.StringAttribute{
				Computed:    true,
				Description: "Etag is used for optimistic concurrency control as a way to help prevent simultaneous updates of a config from overwriting each other. It is required that systems make use of the etag in the read-modify-write cycle to perform config updates in order to avoid race conditions: An etag is returned in the response to config.get, and systems are expected to put that etag in the request to config.patch to ensure that their change will be applied to the same version of the config. If an etag is not provided in the call to config.patch, then the existing config, if any, will be overwritten",
			},
			"ingestion": schema.SingleNestedAttribute{
				Computed:    true,
				Description: " Ingestion rule for Data Lineage ingestion. Defines how Lineage should be ingested for a given resource.",
				Attributes: map[string]schema.Attribute{
					"rules": schema.ListNestedAttribute{
						Computed:    true,
						Description: "Ingestion rules for Data Lineage ingestion.",
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"integration_selector": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Integration selector of the rule. The rule is only applied to the Integration selected by the selector.",
									Attributes: map[string]schema.Attribute{
										"integration": schema.StringAttribute{
											Computed:    true,
											Description: " Integration to which the rule applies. This field can be used to specify the integration against which the ingestion rule should be applied.",
										},
									},
								},
								"lineage_enablement": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Lineage enablement configuration. Defines configurations for the ingestion of lineage for the resource and its children. If unspecified, the ingestion will be enabled only if it was configured in the resource's parent",
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Computed:    true,
											Description: "Whether lineage is enabled. If true, ingestion of lineage should be enabled. If false, it should be disabled. If unspecified, the system default value is used.",
										},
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

func (d *configDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state configDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	config, err := d.client.GetConfig(state.Name.ValueString())

	if err != nil {
		resp.Diagnostics.AddError("Error reading datalineage Config", err.Error())
		return
	}
	state.Etag = types.StringValue(config.Etag)

	if config.Ingestion != nil {
		rules := make([]ruleModel, 0, len(config.Ingestion.Rules))

		for _, r := range config.Ingestion.Rules {
			rm := ruleModel{}
			if r.IntegrationSelector != nil {
				rm.IntegrationSelector = &integrationSelectorModel{
					Integration: types.StringValue(r.IntegrationSelector.Integration),
				}
			}
			if r.LineageEnablement != nil {
				rm.LineageEnablement = &lineageEnablementModel{
					Enabled: types.BoolValue(r.LineageEnablement.Enabled),
				}
			}
			rules = append(rules, rm)
		}
		state.Ingestion = &ingestionModel{Rules: rules}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
