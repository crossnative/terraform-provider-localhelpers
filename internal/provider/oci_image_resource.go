package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/regclient/regclient"
	"github.com/regclient/regclient/config"
	"github.com/regclient/regclient/types/ref"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &ociImageResource{}
	_ resource.ResourceWithImportState = &ociImageResource{}
)

// NewSubscriptionPoolResource is a helper function to simplify the provider implementation.
func NewOciImageResource() resource.Resource {
	return &ociImageResource{}
}

// ociRegistryResource is the resource implementation.
type ociImageResource struct {
}

func (r *ociImageResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	// Retrieve import ID and save to id attribute
	resource.ImportStatePassthroughID(ctx, path.Root("target_reference"), request, response)
}

type subscriptionPoolLeaseResourceModel struct {
	TargetReference types.String `tfsdk:"target_reference"`
	TargetDigest    types.String `tfsdk:"target_digest"`
	TargetUsername  types.String `tfsdk:"target_username"`
	TargetPassword  types.String `tfsdk:"target_password"`
	SourceReference types.String `tfsdk:"source_reference"`
	SourceDigest    types.String `tfsdk:"source_digest"`
	SourceUsername  types.String `tfsdk:"source_username"`
	SourcePassword  types.String `tfsdk:"source_password"`
	PreventOverride types.Bool   `tfsdk:"prevent_override"`
	DeleteOnDestroy types.Bool   `tfsdk:"delete_on_destroy"`
}

// Metadata returns the resource type name.
func (r *ociImageResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_oci_image"
}

// Schema defines the schema for the resource.
func (r *ociImageResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"target_reference": schema.StringAttribute{
				Description: "also referred to as tag",
				Required:    true,
			},
			"target_digest": schema.StringAttribute{
				Description: "manifest digest",
				Computed:    true,
			},
			"target_username": schema.StringAttribute{
				Description: "username of target registry",
				Required:    true,
			},
			"target_password": schema.StringAttribute{
				Description: "password of target registry",
				Required:    true,
				Sensitive:   true,
			},
			"source_reference": schema.StringAttribute{
				Description: "also referred to as tag",
				Required:    true,
			},
			"source_digest": schema.StringAttribute{
				Description: "manifest digest",
				Computed:    true,
			},
			"source_username": schema.StringAttribute{
				Description: "username of source registry",
				Required:    true,
			},
			"source_password": schema.StringAttribute{
				Description: "password of source registry",
				Required:    true,
			},
			"prevent_override": schema.BoolAttribute{
				Optional: true,
			},
			"delete_on_destroy": schema.BoolAttribute{
				Description: "delete the target image on resource destroy",
				Optional:    true,
			},
		},
	}
}

// Create a new resource.
func (r *ociImageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Retrieve values from plan
	var plan subscriptionPoolLeaseResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, sourceRef, targetRef, err := prepClient(plan)
	if err != nil {
		resp.Diagnostics.AddError("Failed to instantiate Registry Client", err.Error())
		return
	}

	sourceManifest, err := client.ManifestGet(context.Background(), *sourceRef)
	if err != nil {
		resp.Diagnostics.AddError("Error during ManifestGet fetch", err.Error())
		return
	}
	plan.SourceDigest = types.StringValue(sourceManifest.GetDescriptor().Digest.String())

	targetManifest, err := client.ManifestGet(context.Background(), *targetRef)
	if err == nil && plan.preventOverride() {
		resp.Diagnostics.AddWarning("Preventing override", "Target reference already exists.")
		plan.TargetDigest = types.StringValue(targetManifest.GetDescriptor().Digest.String())

		diags = resp.State.Set(ctx, plan)
		resp.Diagnostics.Append(diags...)
		return
	}
	err = client.ImageCopy(context.Background(), *sourceRef, *targetRef)
	if err != nil {
		resp.Diagnostics.AddError("Error during Image copy", err.Error())
		return
	}
	plan.TargetDigest = types.StringValue(sourceManifest.GetDescriptor().Digest.String())

	// Set state to fully populated data
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

// Read refreshes the Terraform state with the latest data.
func (r *ociImageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Get current state
	var state subscriptionPoolLeaseResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, sourceRef, targetRef, err := prepClient(state)
	if err != nil {
		resp.Diagnostics.AddError("Failed to instantiate Registry Client", err.Error())
		return
	}

	sourceManifest, err := client.ManifestGet(context.Background(), *sourceRef)
	if err != nil {
		resp.Diagnostics.AddError("Error during Manifest fetch", err.Error())
		return
	}
	state.SourceDigest = types.StringValue(sourceManifest.GetDescriptor().Digest.String())

	targetManifest, err := client.ManifestGet(context.Background(), *targetRef)
	if err != nil {
		resp.Diagnostics.AddError("Error during Manifest fetch", err.Error())
		return
	}
	state.TargetDigest = types.StringValue(targetManifest.GetDescriptor().Digest.String())

	// Set refreshed state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *ociImageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Retrieve values from plan
	var plan subscriptionPoolLeaseResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	client, sourceRef, targetRef, err := prepClient(plan)
	if err != nil {
		resp.Diagnostics.AddError("Failed to instantiate Registry Client", err.Error())
		return
	}

	if plan.preventOverride() && plan.SourceDigest.ValueString() != plan.TargetDigest.ValueString() {
		resp.Diagnostics.AddWarning("Preventing override", "Target already exists with different Digest.")
		return
	}

	sourceManifest, err := client.ManifestGet(context.Background(), *sourceRef)
	if err != nil {
		resp.Diagnostics.AddError("Error during Manifest fetch", err.Error())
		return
	}
	plan.SourceDigest = types.StringValue(sourceManifest.GetDescriptor().Digest.String())

	err = client.ImageCopy(context.Background(), *sourceRef, *targetRef)
	if err != nil {
		resp.Diagnostics.AddError("Error during Image copy", err.Error())
		return
	}
	plan.TargetDigest = plan.SourceDigest

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *ociImageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state subscriptionPoolLeaseResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !state.deleteOnDestroy() {
		return
	}

	client, _, targetRef, err := prepClient(state)
	if err != nil {
		resp.Diagnostics.AddError("Failed to instantiate Registry Client", err.Error())
		return
	}

	err = client.TagDelete(context.Background(), *targetRef)
	if err != nil {
		resp.Diagnostics.AddError("Error during Tag delete", err.Error())
		return
	}
}

func prepClient(plan subscriptionPoolLeaseResourceModel) (*regclient.RegClient, *ref.Ref, *ref.Ref, error) {
	sourceRef, err := ref.New(plan.SourceReference.ValueString())
	if err != nil {
		return nil, nil, nil, err
	}
	sourceReg := config.Host{
		Name: sourceRef.Registry,
		User: plan.SourceUsername.ValueString(),
		Pass: plan.SourcePassword.ValueString(),
	}

	targetRef, err := ref.New(plan.TargetReference.ValueString())
	if err != nil {
		return nil, nil, nil, err
	}
	targetReg := config.Host{
		Name: targetRef.Registry,
		User: plan.TargetUsername.ValueString(),
		Pass: plan.TargetPassword.ValueString(),
	}
	client := regclient.New(regclient.WithConfigHost(sourceReg, targetReg))
	return client, &sourceRef, &targetRef, nil
}

func (plan *subscriptionPoolLeaseResourceModel) preventOverride() bool {
	if plan.PreventOverride.IsNull() || plan.PreventOverride.IsUnknown() {
		return false
	}
	return plan.PreventOverride.ValueBool()
}

func (plan *subscriptionPoolLeaseResourceModel) deleteOnDestroy() bool {
	if plan.DeleteOnDestroy.IsNull() || plan.DeleteOnDestroy.IsUnknown() {
		return false
	}
	return plan.DeleteOnDestroy.ValueBool()
}
