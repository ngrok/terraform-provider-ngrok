package provider

import (
	"context"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	ngrok "github.com/ngrok/ngrok-api-go/v9"
)

var _ provider.Provider = &ngrokProvider{}

type ngrokProvider struct {
	version string
}

type ngrokProviderModel struct {
	APIKey     types.String `tfsdk:"api_key"`
	APIBaseURL types.String `tfsdk:"api_base_url"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &ngrokProvider{
			version: version,
		}
	}
}

func (p *ngrokProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "ngrok"
	resp.Version = p.version
}

func (p *ngrokProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Interact with the ngrok API.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Description: "The ngrok access token, which starts with ngrok_pat_. Legacy API keys also work, but access tokens are recommended. Can also be set via the NGROK_API_KEY environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
			"api_base_url": schema.StringAttribute{
				Description: "The base URL for the ngrok API. Defaults to https://api.ngrok.com. Can also be set via the NGROK_API_BASE_URL environment variable.",
				Optional:    true,
			},
		},
	}
}

func (p *ngrokProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config ngrokProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := os.Getenv("NGROK_API_KEY")
	if !config.APIKey.IsNull() {
		apiKey = config.APIKey.ValueString()
	}
	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing Access Token",
			"Set api_key in the provider configuration or the NGROK_API_KEY environment variable to an ngrok access token. "+
				"To create one, see https://ngrok.com/docs/iam/access-tokens.",
		)
		return
	}
	if !strings.HasPrefix(apiKey, "ngrok_pat_") {
		resp.Diagnostics.AddWarning(
			"Legacy API Key in Use",
			"The provider is using a legacy ngrok API key. It still works, but we recommend access tokens. To switch:\n\n"+
				"1. Create an access token with the read and write scopes your configuration needs. See https://ngrok.com/docs/iam/access-tokens.\n"+
				"2. Replace the value of api_key in the provider configuration, or of the NGROK_API_KEY environment variable, with the token.\n"+
				"3. Run terraform plan against existing ngrok resources to check read access. A plan can skip API calls.\n"+
				"4. Confirm that the token has the write scopes you need. A plan does not check them.\n"+
				"5. Revoke the old API key once nothing else uses it.",
		)
	}

	var opts []ngrok.ClientConfigOption

	apiBaseURL := os.Getenv("NGROK_API_BASE_URL")
	if !config.APIBaseURL.IsNull() {
		apiBaseURL = config.APIBaseURL.ValueString()
	}
	if apiBaseURL != "" {
		opts = append(opts, ngrok.WithBaseURL(apiBaseURL))
	}

	userAgent := "terraform-provider-ngrok/" + p.version
	opts = append(opts, ngrok.WithUserAgent(userAgent))

	clientConfig := ngrok.NewClientConfig(apiKey, opts...)

	resp.DataSourceData = clientConfig
	resp.ResourceData = clientConfig
}

func (p *ngrokProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAPIKeyResource,
		NewCredentialResource,
		NewReservedDomainResource,
		NewReservedAddrResource,
		NewCloudEndpointResource,
		NewIPPolicyResource,
		NewIPPolicyRuleResource,
		NewIPRestrictionResource,
		NewCertificateAuthorityResource,
		NewTLSCertificateResource,
		NewServiceUserResource,
		NewAgentIngressResource,
		NewEventDestinationResource,
		NewEventSubscriptionResource,
		NewVaultResource,
		NewSecretResource,
		NewSSHCertificateAuthorityResource,
		NewSSHCredentialResource,
	}
}

func (p *ngrokProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAPIKeyDataSource,
		NewCredentialDataSource,
		NewReservedDomainDataSource,
		NewReservedAddrDataSource,
		NewCloudEndpointDataSource,
		NewIPPolicyDataSource,
		NewIPPolicyRuleDataSource,
		NewIPRestrictionDataSource,
		NewCertificateAuthorityDataSource,
		NewTLSCertificateDataSource,
		NewServiceUserDataSource,
		NewAgentIngressDataSource,
		NewEventDestinationDataSource,
		NewEventSubscriptionDataSource,
		NewKubernetesOperatorDataSource,
		NewVaultDataSource,
		NewSecretDataSource,
		NewSSHCertificateAuthorityDataSource,
		NewSSHCredentialDataSource,

		NewTunnelSessionDataSource,
		NewApplicationSessionDataSource,
		NewApplicationUserDataSource,
	}
}
