// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"terraform-provider-datalineage/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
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
	Credentials types.String `tfsdk:"credentials"`
	AccessToken types.String `tfsdk:"access_token"`
}

func (p *datalineageProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "datalineage"
	resp.Version = p.version
}

func (p *datalineageProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"credentials": schema.StringAttribute{
				Description: "The path to a service account key file in JSON format. Your service account key file is used to complete a two-legged OAuth 2.0 flow to obtain access tokens to authenticate with the GCP API. May also be provided via DATALINEAGE_CREDENTIALS environment variable.",
				Optional:    true,
			},
			"access_token": schema.StringAttribute{
				Description: "A temporary OAuth 2.0 access token obtained from the Google Authorization server, i.e. the Authorization: Bearer token used to authenticate HTTP requests to GCP APIs. This is an alternative to credentials. May also be provided via DATALINEAGE_ACCESS_TOKEN environment variable.",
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
	credentials := os.Getenv("DATALINEAGE_CREDENTIALS")
	accessToken := os.Getenv("DATALINEAGE_ACCESS_TOKEN")

	if !config.Credentials.IsNull() {
		credentials = config.Credentials.ValueString()
	}
	if !config.AccessToken.IsNull() {
		accessToken = config.AccessToken.ValueString()
	}

	if credentials == "" && accessToken == "" {
		resp.Diagnostics.AddError(
			"Missing Datalineage API authentication",
			"The provider requires either `credentials` or `access_token` to be set. "+
				"Set one in the provider configuration, or use `DATALINEAGE_CREDENTIALS` or `DATALINEAGE_ACCESS_TOKEN`. "+
				"If one is already set, ensure it is not empty.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}
	ctx = tflog.SetField(ctx, "datalineage_credentials", credentials)
	tflog.Info(ctx, "Creating Datalineage client")

	c, err := client.NewClient(&credentials, &accessToken)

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
