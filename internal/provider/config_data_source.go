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
	client *client.DatalineageClient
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
	c, ok := req.ProviderData.(*client.DatalineageClient)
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
				Computed:    true,
				Description: "Ingestion configuration.",
				Attributes: map[string]schema.Attribute{
					"rules": schema.ListNestedAttribute{
						Computed:    true,
						Description: "List of ingestion rules.",
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"integration_selector": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Selects which integration the rule applies to.",
									Attributes: map[string]schema.Attribute{
										"integration": schema.StringAttribute{
											Computed:    true,
											Description: "Name of the integration.",
										},
									},
								},
								"lineage_enablement": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Lineage enablement settings for the rule.",
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Computed:    true,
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

func (d *configDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state configDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	config, err := d.client.Get(ctx, state.Name.ValueString())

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
