// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple"
	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                = &phasedReleaseResource{}
	_ resource.ResourceWithConfigure   = &phasedReleaseResource{}
	_ resource.ResourceWithImportState = &phasedReleaseResource{}
)

func NewPhasedReleaseResource() resource.Resource {
	return &phasedReleaseResource{}
}

type phasedReleaseResource struct {
	client *apple.Client
}

// Metadata returns the resource type name.
func (r *phasedReleaseResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_app_store_version_phased_release"
}

// Schema defines the schema for the resource.
func (r *phasedReleaseResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Releases an App Store version gradually: over seven days to users with automatic " +
			"updates turned on, rather than to all of them at once. Anyone can still download the new " +
			"version from the App Store throughout.\n\n" +
			"The resource's presence is the setting. It is created before the version goes live, and " +
			"Apple then moves its `state` on its own: `INACTIVE` until the version is released, `ACTIVE` " +
			"during the rollout, `COMPLETE` after day 7. The state is therefore read-only here, so that " +
			"Apple moving it on is never a diff. To pause, resume or finish a rollout early, use " +
			"`apple release phased pause`, `resume` or `complete`.\n\n" +
			"A version that already has a phased release, turned on in App Store Connect, is adopted " +
			"rather than refused.\n\n" +
			"~> **Destroying this resource turns phased release off only before the rollout starts.** " +
			"While the state is `INACTIVE` the record is deleted, so the version releases to everyone " +
			"at once. Once it has started, `terraform destroy` drops it from state and warns, and the " +
			"rollout carries on; end it with `apple release phased complete`.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique Apple-generated identifier for the phased release.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"app_store_version_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the `apple_app_store_version` to release gradually. Cannot be " +
					"changed.",
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"state": schema.StringAttribute{
				MarkdownDescription: "Apple's state for the rollout: `INACTIVE` (the version is not live yet), " +
					"`ACTIVE`, `PAUSED` or `COMPLETE`.",
				Computed: true,
			},
			"start_date": schema.StringAttribute{
				MarkdownDescription: "When the rollout started, as Apple reports it. Null before the version " +
					"is live.",
				Computed: true,
			},
			"current_day_number": schema.Int64Attribute{
				MarkdownDescription: "Which day of the seven-day rollout it is.",
				Computed:            true,
			},
			"total_pause_duration": schema.Int64Attribute{
				MarkdownDescription: "How many days the rollout has spent paused. A rollout can be paused for " +
					"at most 30 days in total.",
				Computed: true,
			},
		},
	}
}

// Create adopts the version's phased release or creates one.
func (r *phasedReleaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "Creating phased release resource")

	var plan phasedReleaseModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	versionID := plan.AppStoreVersionID.ValueString()
	ctx = tflog.SetField(ctx, "app_store_version_id", versionID)

	phased, err := r.client.GetAppStoreVersionPhasedRelease(versionID)
	switch {
	case err == nil:
		tflog.Info(ctx, "Adopting the version's existing phased release", map[string]interface{}{"id": phased.ID})
	case isNotFound(err):
		phased, err = r.client.CreateAppStoreVersionPhasedRelease(versionID, models.PhasedReleaseStateInactive, nil)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Creating Phased Release",
				fmt.Sprintf("Could not turn on phased release for version '%s': %s\n\n"+
					"Phased release is set before a version goes live. A version already released "+
					"cannot be given one.", versionID, err.Error()),
			)
			return
		}
	default:
		resp.Diagnostics.AddError(
			"Error Reading Phased Release",
			fmt.Sprintf("Could not check whether version '%s' already has a phased release: %s", versionID, err.Error()),
		)
		return
	}

	applyPhasedRelease(&plan, phased)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Read refreshes the Terraform state with the latest data.
func (r *phasedReleaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Debug(ctx, "Reading phased release resource")

	var state phasedReleaseModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	versionID := state.AppStoreVersionID.ValueString()
	phased, err := r.client.GetAppStoreVersionPhasedRelease(versionID)
	if err != nil {
		if isNotFound(err) {
			tflog.Info(ctx, "Phased release not found, removing from state", map[string]interface{}{"app_store_version_id": versionID})
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Error Reading Phased Release",
			fmt.Sprintf("Could not read the phased release of version '%s': %s", versionID, err.Error()),
		)
		return
	}

	applyPhasedRelease(&state, phased)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is never reached: the only configurable attribute forces
// replacement, and everything else is computed.
func (r *phasedReleaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError(
		"Phased Release Cannot Be Updated",
		"Every configurable attribute of a phased release forces replacement, so an update should never be "+
			"planned. Please report this issue to the provider developers.",
	)
}

// Delete turns phased release off while the rollout has not started, and
// otherwise drops state and warns.
//
// Deleting a running rollout's record would be the wrong side effect of
// removing a resource: what it means to Apple is not documented, and the
// commands that end a rollout on purpose are in the CLI.
func (r *phasedReleaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state phasedReleaseModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	versionID := state.AppStoreVersionID.ValueString()
	ctx = tflog.SetField(ctx, "app_store_version_id", versionID)

	phased, err := r.client.GetAppStoreVersionPhasedRelease(versionID)
	if err != nil {
		if isNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			"Error Reading Phased Release",
			fmt.Sprintf("Could not read the phased release of version '%s' before deleting it: %s", versionID, err.Error()),
		)
		return
	}

	current := ""
	if phased.Attributes.PhasedReleaseState != nil {
		current = *phased.Attributes.PhasedReleaseState
	}
	if current != models.PhasedReleaseStateInactive {
		resp.Diagnostics.AddWarning(
			"Phased Release Not Deleted",
			fmt.Sprintf("The phased release of version '%s' is %s, so the rollout has started and is left "+
				"as it is. Terraform has removed the resource from state only.\n\n"+
				"To release to everyone now, run `apple release phased complete`.", versionID, current),
		)
		return
	}

	if err := r.client.DeleteAppStoreVersionPhasedRelease(phased.ID, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError(
			"Error Deleting Phased Release",
			fmt.Sprintf("Could not turn off phased release for version '%s': %s", versionID, err.Error()),
		)
		return
	}

	tflog.Info(ctx, "Phased release deleted")
}

// Configure adds the provider configured client to the resource.
func (r *phasedReleaseResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*apple.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *apple.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

// ImportState imports a version's phased release.
//
// The import ID is the App Store version ID: a version has at most one, and
// Apple publishes no GET for a phased release by its own ID.
func (r *phasedReleaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Info(ctx, "Importing phased release resource", map[string]interface{}{"import_id": req.ID})

	phased, err := r.client.GetAppStoreVersionPhasedRelease(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Importing Phased Release",
			fmt.Sprintf("Could not read the phased release of version '%s': %s\n\n"+
				"The import ID is the App Store version ID, since a version has at most one phased "+
				"release.", req.ID, err.Error()),
		)
		return
	}

	state := phasedReleaseModel{AppStoreVersionID: types.StringValue(req.ID)}
	applyPhasedRelease(&state, phased)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// applyPhasedRelease copies Apple's view of the record into the model.
func applyPhasedRelease(model *phasedReleaseModel, phased *models.AppStoreVersionPhasedRelease) {
	model.ID = types.StringValue(phased.ID)
	model.State = stringOrNull(phased.Attributes.PhasedReleaseState)
	model.StartDate = stringOrNull(phased.Attributes.StartDate)
	model.CurrentDayNumber = intOrNull(phased.Attributes.CurrentDayNumber)
	model.TotalPauseDuration = intOrNull(phased.Attributes.TotalPauseDuration)
}

func isNotFound(err error) bool {
	return strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "404")
}
