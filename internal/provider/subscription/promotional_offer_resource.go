// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package subscription

import (
	"context"
	"fmt"
	"strings"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple"
	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                   = &subscriptionPromotionalOfferResource{}
	_ resource.ResourceWithConfigure      = &subscriptionPromotionalOfferResource{}
	_ resource.ResourceWithImportState    = &subscriptionPromotionalOfferResource{}
	_ resource.ResourceWithValidateConfig = &subscriptionPromotionalOfferResource{}
)

func NewSubscriptionPromotionalOfferResource() resource.Resource {
	return &subscriptionPromotionalOfferResource{}
}

type subscriptionPromotionalOfferResource struct {
	client *apple.Client
}

// Metadata returns the resource type name.
func (r *subscriptionPromotionalOfferResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subscription_promotional_offer"
}

// promotionalOfferDescriptions holds the attribute descriptions the resource
// and the listing share.
var promotionalOfferDescriptions = map[string]string{
	"name": "The offer's reference name, shown in App Store Connect and in reports. Customers do not see it.",
	"offer_code": "The identifier the app requests the offer by: the `offerIdentifier` StoreKit takes when it " +
		"presents the offer, signed by your server. Letters, digits, underscores and periods only, which " +
		"Apple enforces. Unique within the subscription.",
	"offer_mode": "What the customer pays during the offer: `FREE_TRIAL` (nothing), `PAY_AS_YOU_GO` (a " +
		"reduced price every billing period for `number_of_periods` periods) or `PAY_UP_FRONT` (a " +
		"reduced price once, for the whole `duration`).",
	"duration": "How long one offer period lasts: `THREE_DAYS`, `ONE_WEEK`, `TWO_WEEKS`, `ONE_MONTH`, " +
		"`TWO_MONTHS`, `THREE_MONTHS`, `SIX_MONTHS` or `ONE_YEAR`. Apple restricts the combinations " +
		"with the offer mode and the subscription's period, and validates them itself.",
	"number_of_periods": "How many `duration` periods the offer lasts: the number of discounted billing " +
		"periods for `PAY_AS_YOU_GO`, and `1` for the other two modes.",
	"target_subscription_plan_type": "Which plan the offer applies to: `MONTHLY` or `UPFRONT`. Omit it for an " +
		"ordinary subscription.",
	"prices":       "The territories the offer is available in, each with what it costs there.",
	"territory_id": "The three-letter Apple territory code, for example `USA`, `GBR` or `EGY`.",
	"price_point_id": "The price point the customer pays in this territory during a `PAY_AS_YOU_GO` or " +
		"`PAY_UP_FRONT` offer. Required for those modes and rejected for `FREE_TRIAL`. Obtain it from " +
		"`apple_subscription_price_points` or `apple_subscription_price_point_equalizations` for this " +
		"subscription; a price point ID encodes its subscription and territory.",
}

// Schema defines the schema for the resource.
func (r *subscriptionPromotionalOfferResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a promotional offer of an auto-renewable subscription: a discount the app " +
			"presents to existing or lapsed subscribers, such as a free month to win back a cancellation.\n\n" +
			"Unlike an introductory offer, which Apple applies to new subscribers by itself, a promotional " +
			"offer is only ever redeemed when the app asks for it, by `offer_code`, with a signature your " +
			"server computes from an In-App Purchase key. One offer covers every territory in `prices`.\n\n" +
			"Only `prices` changes in place; every other attribute forces replacement, because Apple's " +
			"update request carries nothing else.\n\n" +
			"~> **Replacing or destroying the offer withdraws it.** A replacement is a new Apple record, " +
			"and an app that requests the old one in the meantime cannot redeem it.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique Apple-generated identifier for the offer.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"subscription_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the `apple_subscription` this offer belongs to.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: promotionalOfferDescriptions["name"],
				Required:            true,
				Validators:          []validator.String{stringvalidator.UTF8LengthAtLeast(1)},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"offer_code": schema.StringAttribute{
				MarkdownDescription: promotionalOfferDescriptions["offer_code"],
				Required:            true,
				Validators:          []validator.String{OfferCodeValidator},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"offer_mode": schema.StringAttribute{
				MarkdownDescription: promotionalOfferDescriptions["offer_mode"],
				Required:            true,
				Validators:          []validator.String{OfferModeValidator},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"duration": schema.StringAttribute{
				MarkdownDescription: promotionalOfferDescriptions["duration"],
				Required:            true,
				Validators:          []validator.String{OfferDurationValidator},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"number_of_periods": schema.Int64Attribute{
				MarkdownDescription: promotionalOfferDescriptions["number_of_periods"],
				Required:            true,
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"target_subscription_plan_type": schema.StringAttribute{
				MarkdownDescription: promotionalOfferDescriptions["target_subscription_plan_type"] + "\n\n" +
					"Computed when it is not configured, because Apple may report a plan type on an " +
					"offer that never named one.",
				Optional:   true,
				Computed:   true,
				Validators: []validator.String{PlanTypeValidator},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"prices": schema.SetNestedAttribute{
				MarkdownDescription: promotionalOfferDescriptions["prices"] + " At least one, and one per " +
					"territory. A set, because Apple returns them in no particular order. Changes in place: " +
					"the whole set is sent again, and Apple keeps the ID of a price whose territory and price " +
					"point are unchanged.",
				Required: true,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"territory_id": schema.StringAttribute{
							MarkdownDescription: promotionalOfferDescriptions["territory_id"],
							Required:            true,
							Validators:          []validator.String{TerritoryValidator},
						},
						"price_point_id": schema.StringAttribute{
							MarkdownDescription: promotionalOfferDescriptions["price_point_id"],
							Optional:            true,
						},
					},
				},
			},
		},
	}
}

// ValidateConfig checks each price against the offer mode and refuses a
// territory listed twice.
func (r *subscriptionPromotionalOfferResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var mode types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("offer_mode"), &mode)...)

	// Read through types.Set: a set built by a for expression over a data
	// source is unknown at validation time, which a Go slice cannot hold.
	var set types.Set
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("prices"), &set)...)
	if resp.Diagnostics.HasError() || set.IsNull() || set.IsUnknown() {
		return
	}

	seen := map[string]bool{}
	for _, element := range set.Elements() {
		// A whole element can be unknown inside a known set; validation runs
		// again during plan, once it is known.
		if element.IsUnknown() || element.IsNull() {
			continue
		}
		object, ok := element.(types.Object)
		if !ok {
			resp.Diagnostics.AddAttributeError(path.Root("prices"), "Unexpected Price Type",
				fmt.Sprintf("Expected each price to be an object, got %T. Please report this issue to the provider developers.", element))
			return
		}

		var price promotionalOfferPriceValues
		decoded := object.As(ctx, &price, basetypes.ObjectAsOptions{})
		resp.Diagnostics.Append(decoded...)
		if decoded.HasError() {
			return
		}

		if !price.TerritoryID.IsNull() && !price.TerritoryID.IsUnknown() {
			territory := price.TerritoryID.ValueString()
			if seen[territory] {
				resp.Diagnostics.AddAttributeError(path.Root("prices"), "Duplicate Promotional Offer Territory",
					fmt.Sprintf("Territory '%s' is listed more than once. A promotional offer has one price per "+
						"territory.", territory))
			}
			seen[territory] = true
		}

		if mode.IsNull() || mode.IsUnknown() || price.PricePointID.IsUnknown() {
			continue
		}
		if problem := introductoryOfferPricePointProblem(mode.ValueString(), !price.PricePointID.IsNull()); problem != "" {
			resp.Diagnostics.AddAttributeError(path.Root("prices"), "Price Point Does Not Fit The Offer Mode",
				fmt.Sprintf("In territory '%s': %s", price.TerritoryID.ValueString(), problem))
		}
	}
}

// input converts the configurable attributes, apart from the prices, for the
// client.
func (m subscriptionPromotionalOfferModel) input() apple.SubscriptionPromotionalOfferInput {
	input := apple.SubscriptionPromotionalOfferInput{
		Name:            m.Name.ValueString(),
		OfferCode:       m.OfferCode.ValueString(),
		OfferMode:       models.SubscriptionOfferMode(m.OfferMode.ValueString()),
		Duration:        models.SubscriptionOfferDuration(m.Duration.ValueString()),
		NumberOfPeriods: int(m.NumberOfPeriods.ValueInt64()),
	}
	if !m.TargetSubscriptionPlanType.IsNull() && !m.TargetSubscriptionPlanType.IsUnknown() {
		planType := models.SubscriptionPlanType(m.TargetSubscriptionPlanType.ValueString())
		input.TargetPlanType = &planType
	}
	return input
}

// Create a new resource.
func (r *subscriptionPromotionalOfferResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "Creating subscription promotional offer resource")

	var plan subscriptionPromotionalOfferModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	subscriptionID := plan.SubscriptionID.ValueString()
	ctx = tflog.SetField(ctx, "subscription_id", subscriptionID)
	ctx = tflog.SetField(ctx, "offer_code", plan.OfferCode.ValueString())

	offer, err := r.client.CreateSubscriptionPromotionalOffer(subscriptionID, plan.input(), promotionalOfferPriceInputs(plan.Prices), nil)
	if err != nil {
		addPromotionalOfferWriteError(&resp.Diagnostics, subscriptionID, plan.OfferCode.ValueString(), err,
			fmt.Sprintf("Could not create promotional offer '%s' for subscription '%s'", plan.OfferCode.ValueString(), subscriptionID))
		tflog.Error(ctx, "Failed to create subscription promotional offer", map[string]interface{}{"error": err.Error()})
		return
	}

	plan.ID = types.StringValue(offer.ID)
	if plan.TargetSubscriptionPlanType.IsUnknown() {
		plan.TargetSubscriptionPlanType = planTypeOrNull(offer.Attributes.TargetSubscriptionPlanType)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Read refreshes the Terraform state with the latest data.
//
// The offer comes from its own GET, the prices from the offer's price
// collection: an include of prices is capped at 50, which an offer sold in
// every storefront exceeds.
func (r *subscriptionPromotionalOfferResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Debug(ctx, "Reading subscription promotional offer resource")

	var state subscriptionPromotionalOfferModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = tflog.SetField(ctx, "offer_id", state.ID.ValueString())

	found, diags := r.read(state.ID.ValueString(), &state)
	resp.Diagnostics.Append(diags...)
	if diags.HasError() {
		return
	}
	if !found {
		tflog.Info(ctx, "Subscription promotional offer not found, removing from state")
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// read fills model from Apple, reporting false for an offer that is gone.
func (r *subscriptionPromotionalOfferResource) read(offerID string, model *subscriptionPromotionalOfferModel) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	offer, err := r.client.GetSubscriptionPromotionalOffer(offerID)
	if err != nil {
		if isNotFound(err) {
			return false, diags
		}
		diags.AddError("Error Reading Subscription Promotional Offer",
			fmt.Sprintf("Could not read promotional offer '%s': %s", offerID, err.Error()))
		return false, diags
	}

	prices, err := r.client.GetSubscriptionPromotionalOfferPrices(offerID)
	if err != nil {
		if isNotFound(err) {
			return false, diags
		}
		diags.AddError("Error Reading Subscription Promotional Offer Prices",
			fmt.Sprintf("Could not read the prices of promotional offer '%s': %s", offerID, err.Error()))
		return false, diags
	}

	refreshPromotionalOffer(model, offer, prices)
	return true, diags
}

// Update replaces the prices, the only member of Apple's update request. Every
// other attribute forces replacement.
func (r *subscriptionPromotionalOfferResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "Updating subscription promotional offer resource")

	var plan subscriptionPromotionalOfferModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The whole set goes out inline; see SetSubscriptionPromotionalOfferPrices
	// for why kept prices cannot be named by ID.
	if err := r.client.SetSubscriptionPromotionalOfferPrices(plan.ID.ValueString(), promotionalOfferPriceInputs(plan.Prices), nil); err != nil {
		addPromotionalOfferWriteError(&resp.Diagnostics, plan.SubscriptionID.ValueString(), plan.OfferCode.ValueString(), err,
			fmt.Sprintf("Could not change the prices of promotional offer '%s'", plan.OfferCode.ValueString()))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *subscriptionPromotionalOfferResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "Deleting subscription promotional offer resource")

	var state subscriptionPromotionalOfferModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteSubscriptionPromotionalOffer(state.ID.ValueString(), nil); err != nil {
		if isNotFound(err) {
			tflog.Info(ctx, "Subscription promotional offer already deleted")
			return
		}

		resp.Diagnostics.AddError(
			"Error Deleting Subscription Promotional Offer",
			fmt.Sprintf("Could not delete promotional offer '%s': %s", state.ID.ValueString(), err.Error()),
		)
	}
}

// Configure adds the provider configured client to the resource.
func (r *subscriptionPromotionalOfferResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// ImportState imports an existing promotional offer, by Apple's offer ID or by
// "<subscription_id>/<offer_code>", the identifier the app already holds.
func (r *subscriptionPromotionalOfferResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Info(ctx, "Importing subscription promotional offer resource", map[string]interface{}{"import_id": req.ID})

	offerID := req.ID
	state := subscriptionPromotionalOfferModel{SubscriptionID: types.StringNull()}

	if subscriptionID, offerCode, ok := isPromotionalOfferImportComposite(req.ID); ok {
		offers, err := r.client.GetSubscriptionPromotionalOffers(subscriptionID, nil)
		if err != nil {
			resp.Diagnostics.AddError("Error Importing Subscription Promotional Offer",
				fmt.Sprintf("Could not list the promotional offers of subscription '%s': %s", subscriptionID, err.Error()))
			return
		}

		offerID = ""
		for _, offer := range offers {
			if stringOf(offer.Attributes.OfferCode) == offerCode {
				offerID = offer.ID
				break
			}
		}
		if offerID == "" {
			resp.Diagnostics.AddError("Promotional Offer Not Found",
				fmt.Sprintf("Subscription '%s' has no promotional offer with offer code '%s'.", subscriptionID, offerCode))
			return
		}
		state.SubscriptionID = types.StringValue(subscriptionID)
	}

	found, diags := r.read(offerID, &state)
	resp.Diagnostics.Append(diags...)
	if diags.HasError() {
		return
	}
	if !found {
		resp.Diagnostics.AddError("Promotional Offer Not Found",
			fmt.Sprintf("No promotional offer '%s' exists.\n\nUse Apple's offer ID or \"<subscription_id>/<offer_code>\".", req.ID))
		return
	}
	if state.SubscriptionID.IsNull() {
		resp.Diagnostics.AddError("Error Importing Subscription Promotional Offer",
			fmt.Sprintf("Apple did not report the subscription of promotional offer '%s'. Import it as "+
				"\"<subscription_id>/<offer_code>\" instead.", offerID))
		return
	}

	state.ID = types.StringValue(offerID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// refreshPromotionalOffer copies Apple's reported offer and prices into a
// model, for a read or an import. The subscription is taken from Apple only
// when it reports one, so a read whose response leaves the linkage out keeps
// the configured value.
func refreshPromotionalOffer(model *subscriptionPromotionalOfferModel, offer *models.SubscriptionPromotionalOffer, prices []models.SubscriptionPromotionalOfferPrice) {
	attributes := offer.Attributes

	if offer.Relationships != nil && offer.Relationships.Subscription != nil && offer.Relationships.Subscription.Data.ID != "" {
		model.SubscriptionID = types.StringValue(offer.Relationships.Subscription.Data.ID)
	}
	model.Name = stringOrNull(attributes.Name)
	model.OfferCode = stringOrNull(attributes.OfferCode)
	model.OfferMode = types.StringNull()
	if attributes.OfferMode != nil {
		model.OfferMode = types.StringValue(string(*attributes.OfferMode))
	}
	model.Duration = types.StringNull()
	if attributes.Duration != nil {
		model.Duration = types.StringValue(string(*attributes.Duration))
	}
	model.NumberOfPeriods = types.Int64Null()
	if attributes.NumberOfPeriods != nil {
		model.NumberOfPeriods = types.Int64Value(int64(*attributes.NumberOfPeriods))
	}
	model.TargetSubscriptionPlanType = planTypeOrNull(attributes.TargetSubscriptionPlanType)
	model.Prices = promotionalOfferPricesFromAPI(prices)
}

// planTypeOrNull converts Apple's optional plan type.
func planTypeOrNull(planType *models.SubscriptionPlanType) types.String {
	if planType == nil {
		return types.StringNull()
	}
	return types.StringValue(string(*planType))
}

// isNotFound reports whether an API error means the record does not exist.
func isNotFound(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "not found") || strings.Contains(msg, "404")
}

// addPromotionalOfferWriteError maps Apple's refusal of an offer write onto a
// diagnostic that names the likely cause.
func addPromotionalOfferWriteError(diags *diag.Diagnostics, subscriptionID, offerCode string, err error, summary string) {
	errMsg := err.Error()
	switch {
	case strings.Contains(errMsg, "set up availabilities first"):
		diags.AddError(
			"Subscription Has No Availability",
			fmt.Sprintf("%s: %s\n\n"+
				"Apple refuses an offer on a subscription with no availability. Add an "+
				"apple_subscription_availability for subscription '%s' and make this resource depend on it.",
				summary, errMsg, subscriptionID),
		)
	case strings.Contains(errMsg, "already") || strings.Contains(strings.ToLower(errMsg), "duplicate"):
		diags.AddError(
			"Promotional Offer Code Already Used",
			fmt.Sprintf("%s: %s\n\n"+
				"Another promotional offer already uses offer code '%s'. To manage it, import it with "+
				"\"%s/%s\", or choose a different offer_code.",
				summary, errMsg, offerCode, subscriptionID, offerCode),
		)
	case isNotFound(err):
		diags.AddError(
			"Subscription or Price Point Not Found",
			fmt.Sprintf("%s: %s\n\n"+
				"A price point ID is only valid for the subscription it was read from — it encodes the "+
				"subscription, the territory and the tier together. Read it from "+
				"apple_subscription_price_points or apple_subscription_price_point_equalizations scoped to "+
				"subscription '%s'.",
				summary, errMsg, subscriptionID),
		)
	default:
		diags.AddError(
			"Error Writing Subscription Promotional Offer",
			fmt.Sprintf("%s: %s\n\n"+
				"Apple validates the duration and number of periods against the offer mode and the "+
				"subscription's period, and each price point against the territory it is listed under.",
				summary, errMsg),
		)
	}
}
