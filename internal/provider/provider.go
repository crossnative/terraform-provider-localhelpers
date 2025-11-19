package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ provider.Provider              = &localHelpersProvider{}
	_ provider.ProviderWithFunctions = &localHelpersProvider{}
)

// New is a helper function to simplify provider server and testing implementation.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &localHelpersProvider{
			version: version,
		}
	}
}

// localHelpersProvider is the provider implementation.
type localHelpersProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

func (p *localHelpersProvider) Functions(ctx context.Context) []func() function.Function {
	return []func() function.Function{
		NewDigestFetchFunction,
	}
}

// Metadata returns the provider type name.
func (p *localHelpersProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "localhelpers"
	resp.Version = p.version
}

// Schema defines the provider-level schema for configuration data.
func (p *localHelpersProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{}
}

// Configure prepares a HashiCups API client for data sources and resources.
func (p *localHelpersProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
}

// DataSources defines the data sources implemented in the provider.
func (p *localHelpersProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}

// Resources defines the resources implemented in the provider.
func (p *localHelpersProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewFileDifferResource,
		NewOciImageResource,
	}
}
