package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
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

type localHelpersProviderModel struct {
	OciRegistryCredentials types.List `tfsdk:"oci_registry_credentials"`
}

type configuredProviderModel struct {
	OciRegistryCredentials []credentialModel
}

func NewConfiguredModel(credentials []credentialModel) configuredProviderModel {
	return configuredProviderModel{
		OciRegistryCredentials: credentials,
	}
}

func (p *configuredProviderModel) GetCredentialsFor(registry string) *credentialModel {
	for _, creds := range p.OciRegistryCredentials {
		if creds.Registry == registry {
			return &creds
		}
	}
	return nil
}

type credentialModel struct {
	Registry string `tfsdk:"registry"`
	Username string `tfsdk:"username"`
	Password string `tfsdk:"password"`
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
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"oci_registry_credentials": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"registry": schema.StringAttribute{
							Required: true,
						},
						"username": schema.StringAttribute{
							Required: true,
						},
						"password": schema.StringAttribute{
							Required: true,
						},
					},
				},
				Optional: true,
			},
		},
	}
}

// Configure prepares a HashiCups API client for data sources and resources.
func (p *localHelpersProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data localHelpersProviderModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// optional logic for handling null value
	if data.OciRegistryCredentials.IsNull() || data.OciRegistryCredentials.IsUnknown() {
		model := NewConfiguredModel(make([]credentialModel, 0))
		resp.ResourceData = &model
		return
	}

	elements := make([]credentialModel, 0, len(data.OciRegistryCredentials.Elements()))
	diags = data.OciRegistryCredentials.ElementsAs(ctx, &elements, false)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model := NewConfiguredModel(elements)
	resp.ResourceData = &model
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
