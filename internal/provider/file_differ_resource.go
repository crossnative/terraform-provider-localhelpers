package provider

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource = &fileDifferResource{}
)

// NewFileDifferResource is a helper function to simplify the provider implementation.
func NewFileDifferResource() resource.Resource {
	return &fileDifferResource{}
}

// fileDifferResource is the resource implementation.
type fileDifferResource struct {
}

type fileDifferResourceModel struct {
	FilePath          types.String `tfsdk:"file_path"`
	Sha256Current     types.String `tfsdk:"sha256_current"`
	Sha256OnLastApply types.String `tfsdk:"sha256_on_last_apply"`
}

// Metadata returns the resource type name.
func (r *fileDifferResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_file_differ"
}

// Schema defines the schema for the resource.
func (r *fileDifferResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"file_path": schema.StringAttribute{
				Description: "path to the file",
				Required:    true,
			},
			"sha256_current": schema.StringAttribute{
				Description: "Sha256 hash of the file content",
				Required:    true,
			},
			"sha256_on_last_apply": schema.StringAttribute{
				Description: "Sha256 hash of the file content",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Create a new resource.
func (r *fileDifferResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Retrieve values from plan
	var plan fileDifferResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	hash, err := readSha256(plan.FilePath.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Couldn't read hash", err.Error())
		return
	}
	plan.Sha256OnLastApply = types.StringValue(*hash)
	plan.Sha256Current = types.StringValue(*hash)

	// Set state to fully populated data
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Read refreshes the Terraform state with the latest data.
func (r *fileDifferResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	//// Get current state
	//var state fileDifferResourceModel
	//diags := req.State.Get(ctx, &state)
	//resp.Diagnostics.Append(diags...)
	//if resp.Diagnostics.HasError() {
	//	return
	//}
	//
	//hash, err := readSha256(state.FilePath.ValueString())
	//if err != nil {
	//	resp.Diagnostics.AddError("Couldn't read hash", err.Error())
	//	return
	//}
	//state.Sha256Current = types.StringValue(*hash)
	//
	//// Set refreshed state
	//diags = resp.State.Set(ctx, &state)
	//resp.Diagnostics.Append(diags...)
	//if resp.Diagnostics.HasError() {
	//	return
	//}
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *fileDifferResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Retrieve values from plan
	var plan fileDifferResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	hash, err := readSha256(plan.FilePath.ValueString())

	if err != nil {
		resp.Diagnostics.AddError("Couldn't read hash", err.Error())
		return
	}

	plan.Sha256OnLastApply = types.StringValue(*hash)
	plan.Sha256Current = types.StringValue(*hash)

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *fileDifferResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state fileDifferResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func readSha256(filePath string) (*string, error) {
	file, err := os.Open(filePath)

	if err != nil {
		return nil, err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return nil, err
	}
	result := fmt.Sprintf("%x", hash.Sum(nil))
	return &result, nil
}
