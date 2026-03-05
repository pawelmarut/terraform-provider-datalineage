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
		Description: "Fetches a Datalineage Config by name.",

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The resource name of the config to retrieve.",
			},
			"etag": schema.StringAttribute{
				Computed:    true,
				Description: "Server-generated ETag of the config.",
			},
			"ingestion": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Ingestion configuration.",
				Attributes: map[string]schema.Attribute{
					"rules": schema.ListNestedAttribute{
						Required:    true,
						Description: "List of ingestion rules.",
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"integration_selector": schema.SingleNestedAttribute{
									Required:    true,
									Description: "Selects which integration the rule applies to.",
									Attributes: map[string]schema.Attribute{
										"integration": schema.StringAttribute{
											Required:    true,
											Description: "Name of the integration.",
										},
									},
								},
								"lineage_enablement": schema.SingleNestedAttribute{
									Required:    true,
									Description: "Lineage enablement settings for the rule.",
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Required:    true,
											Description: "Whether lineage is enabled.",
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
