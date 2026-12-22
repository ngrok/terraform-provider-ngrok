package provider

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"ngrok": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	if v := os.Getenv("NGROK_API_KEY"); v == "" {
		t.Fatal("NGROK_API_KEY must be set for acceptance tests")
	}
}

func TestConfigureCredential(t *testing.T) {
	const pat, legacy = "ngrok_pat_test", "legacy_test_key"

	tests := map[string]struct {
		block        any
		env          string
		wantWarnings int
		wantErrors   int
	}{
		"access token in block":                 {block: pat},
		"access token in env":                   {env: pat},
		"legacy key in block":                   {block: legacy, wantWarnings: 1},
		"legacy key in env":                     {env: legacy, wantWarnings: 1},
		"access token in block over legacy env": {block: pat, env: legacy},
		"missing":                               {wantErrors: 1},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Setenv("NGROK_API_KEY", tt.env)
			ctx := context.Background()
			p := New("test")()

			var schemaResp provider.SchemaResponse
			p.Schema(ctx, provider.SchemaRequest{}, &schemaResp)
			req := provider.ConfigureRequest{Config: tfsdk.Config{
				Schema: schemaResp.Schema,
				Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), map[string]tftypes.Value{
					"api_key":      tftypes.NewValue(tftypes.String, tt.block),
					"api_base_url": tftypes.NewValue(tftypes.String, nil),
				}),
			}}
			var resp provider.ConfigureResponse
			p.Configure(ctx, req, &resp)

			if got := resp.Diagnostics.WarningsCount(); got != tt.wantWarnings {
				t.Errorf("got %d warnings, want %d: %v", got, tt.wantWarnings, resp.Diagnostics)
			}
			if got := resp.Diagnostics.ErrorsCount(); got != tt.wantErrors {
				t.Errorf("got %d errors, want %d: %v", got, tt.wantErrors, resp.Diagnostics)
			}
			if configured := resp.ResourceData != nil && resp.DataSourceData != nil; configured != (tt.wantErrors == 0) {
				t.Errorf("client configured = %t with %d expected errors", configured, tt.wantErrors)
			}
			for _, d := range resp.Diagnostics {
				if strings.Contains(d.Summary()+d.Detail(), legacy) {
					t.Error("diagnostic contains the credential")
				}
			}
		})
	}
}
