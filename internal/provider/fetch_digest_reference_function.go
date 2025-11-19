package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/regclient/regclient"
	"github.com/regclient/regclient/config"
	"github.com/regclient/regclient/types/ref"
)

// Ensure the implementation satisfies the desired interfaces.
var _ function.Function = &FetchDigestRefFunction{}

type FetchDigestRefFunction struct{}

func NewDigestFetchFunction() function.Function {
	return &FetchDigestRefFunction{}
}

func (f *FetchDigestRefFunction) Metadata(ctx context.Context, req function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "fetch_digest_reference"
}

func (f *FetchDigestRefFunction) Definition(ctx context.Context, req function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:     "Fetch digest reference",
		Description: "Turns a given reference into an explicit digest reference",
		Parameters: []function.Parameter{
			function.StringParameter{
				Name:                "reference",
				MarkdownDescription: "The 'Tag' of the Image. E.g. `docker.io/nginx:1.18.0`",
			},
			function.StringParameter{
				Name:           "username",
				AllowNullValue: true,
			},
			function.StringParameter{
				Name:           "password",
				AllowNullValue: true,
			},
		},
		Return: function.StringReturn{},
	}
}

func (f *FetchDigestRefFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	var sourceRefString string
	var username *string
	var password *string

	resp.Error = function.ConcatFuncErrors(resp.Error, req.Arguments.Get(ctx, &sourceRefString, &username, &password))

	sourceRef, err := ref.New(sourceRefString)
	if err != nil {
		resp.Error = function.ConcatFuncErrors(resp.Error, function.NewFuncError("Error parsing input reference: "+err.Error()))
		return
	}

	sourceReg := config.Host{
		Name: sourceRef.Registry,
		User: *username,
		Pass: *password,
	}
	client := regclient.New(regclient.WithConfigHost(sourceReg))

	sourceManifest, err := client.ManifestGet(context.Background(), sourceRef)
	if err != nil {
		resp.Error = function.ConcatFuncErrors(resp.Error, function.NewFuncError("Error fetching manifest: "+err.Error()))
		return
	}

	var result string = sourceRef.SetDigest(sourceManifest.GetDescriptor().Digest.String()).Reference

	// Set the result
	resp.Error = function.ConcatFuncErrors(resp.Error, resp.Result.Set(ctx, result))
}
