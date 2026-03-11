// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"terraform-provider-datalineage/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &configResource{}
	_ resource.ResourceWithConfigure   = &configResource{}
	_ resource.ResourceWithImportState = &configResource{}
)

func NewConfigResource() resource.Resource {
	return &configResource{}
}

type configResource struct {
	client *client.Client
}

type configResourceModel struct {
	Name      types.String    `tfsdk:"name"`
	Etag      types.String    `tfsdk:"etag"`
	Ingestion *ingestionModel `tfsdk:"ingestion"`
}

func (r *configResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.DatalineageClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = c
}

func (r *configResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config"
}

func (r *configResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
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
				Required:    true,
				Description: " Ingestion rule for Data Lineage ingestion. Defines how Lineage should be ingested for a given resource.",
				Attributes: map[string]schema.Attribute{
					"rules": schema.ListNestedAttribute{
						Required:    true,
						Description: "Ingestion rules for Data Lineage ingestion.",
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"integration_selector": schema.SingleNestedAttribute{
									Required:    true,
									Description: "Integration selector of the rule. The rule is only applied to the Integration selected by the selector.",
									Attributes: map[string]schema.Attribute{
										"integration": schema.StringAttribute{
											Required:    true,
											Description: " Integration to which the rule applies. This field can be used to specify the integration against which the ingestion rule should be applied.",
										},
									},
								},
								"lineage_enablement": schema.SingleNestedAttribute{
									Required:    true,
									Description: "Lineage enablement configuration. Defines configurations for the ingestion of lineage for the resource and its children. If unspecified, the ingestion will be enabled only if it was configured in the resource's parent",
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Required:    true,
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

func (r *configResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan configResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	config := &client.Config{
		Name:      plan.Name.ValueString(),
		Ingestion: &client.Ingestion{},
	}
	if len(plan.Ingestion.Rules) != 0 {
		var rules []*client.Rule

		for _, rule := range plan.Ingestion.Rules {
			rules = append(rules, &client.Rule{
				IntegrationSelector: &client.IntegrationSelector{
					Integration: rule.IntegrationSelector.Integration.ValueString(),
				},
				LineageEnablement: &client.LineageEnablement{
					Enabled: rule.LineageEnablement.Enabled.ValueBool(),
				},
			})
		}
		config.Ingestion.Rules = rules
	}
	created, err := r.client.CreateConfig(*config)

	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating config",
			"Could not create config, unexpected error: "+err.Error(),
		)
		return
	}
	plan.Name = types.StringValue(created.Name)
	plan.Etag = types.StringValue(created.Etag)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *configResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state configResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	config, err := r.client.GetConfig(state.Name.ValueString())

	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading datalineage config",
			"Could not read datalineage config for "+state.Name.ValueString()+": "+err.Error(),
		)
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

func (r *configResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan configResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config := &client.Config{
		Name:      plan.Name.ValueString(),
		Ingestion: &client.Ingestion{},
	}
	if len(plan.Ingestion.Rules) != 0 {
		var rules []*client.Rule

		for _, rule := range plan.Ingestion.Rules {
			rules = append(rules, &client.Rule{
				IntegrationSelector: &client.IntegrationSelector{
					Integration: rule.IntegrationSelector.Integration.ValueString(),
				},
				LineageEnablement: &client.LineageEnablement{
					Enabled: rule.LineageEnablement.Enabled.ValueBool(),
				},
			})
		}
		config.Ingestion.Rules = rules
	}
	updated, err := r.client.UpdateConfig(config.Name, *config)

	if err != nil {
		resp.Diagnostics.AddError(
			"Error updating config",
			"Could not update config, unexpected error: "+err.Error(),
		)
		return
	}
	plan.Etag = types.StringValue(updated.Etag)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *configResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state configResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteConfig(state.Name.ValueString(), state.Etag.ValueString())

	if err != nil {
		resp.Diagnostics.AddError(
			"Error Deleting datalineage config",
			"Could not delete datalineage config, unexpected error: "+err.Error(),
		)
		return
	}
}

func (r *configResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}
