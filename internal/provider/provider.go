// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"terraform-provider-datalineage/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ provider.Provider = &datalineageProvider{}
)

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &datalineageProvider{
			version: version,
		}
	}
}

type datalineageProvider struct {
	version string
}

type datalineageProviderModel struct {
	Host  types.String `tfsdk:"host"`
	Token types.String `tfsdk:"token"`
}

func (p *datalineageProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "datalineage"
	resp.Version = p.version
}

func (p *datalineageProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				Description: "URI for Datalineage API. May also be provided via DATALINEAGE_HOST environment variable.",
				Optional:    true,
			},
			"token": schema.StringAttribute{
				Description: "Access token for Datalineage API. May also be provided via DATALINEAGE_TOKEN environment variable.",
				Optional:    true,
			},
		},
	}
}

func (p *datalineageProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring Datalineage client")
	var config datalineageProviderModel

	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}
	host := os.Getenv("DATALINEAGE_HOST")
	token := os.Getenv("DATALINEAGE_TOKEN")

	if !config.Host.IsNull() {
		host = config.Host.ValueString()
	}
	if !config.Token.IsNull() {
		token = config.Token.ValueString()
	}

	if host == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("host"),
			"Missing Datalineage API Host",
			"The provider cannot create the Datalineage API client as there is a missing or empty value for the Datalineage API host. "+
				"Set the host value in the configuration or use the DATALINEAGE_HOST environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}
	if token == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Missing Datalineage API Token",
			"The provider cannot create the Datalineage API client as there is a missing or empty value for the Datalineage API token. "+
				"Set the token value in the configuration or use the DATALINEAGE_HOST environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}
	ctx = tflog.SetField(ctx, "datalineage_host", host)
	tflog.Info(ctx, "Creating Datalineage client")

	c, err := client.NewClient(&host, &token)

	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Datalineage API Client",
			"An unexpected error occurred when creating the Datalineage API client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"Datalineage Client Error: "+err.Error(),
		)
		return
	}
	resp.DataSourceData = c
	resp.ResourceData = c

	tflog.Info(ctx, "Configured Datalineage client", map[string]any{"success": true})
}

func (p *datalineageProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewConfigDataSource,
	}
}

func (p *datalineageProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewConfigResource,
	}
}
