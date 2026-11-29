// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package subscription

import (
	"context"
	"fmt"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = &subscriptionPromotionalOffersDataSource{}
	_ datasource.DataSourceWithConfigure = &subscriptionPromotionalOffersDataSource{}
)

func NewSubscriptionPromotionalOffersDataSource() datasource.DataSource {
	return &subscriptionPromotionalOffersDataSource{}
}

type subscriptionPromotionalOffersDataSource struct {
	client *apple.Client
}

// Metadata returns the data source type name.
func (d *subscriptionPromotionalOffersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subscription_promotional_offers"
}

// Schema defines the schema for the data source.
func (d *subscriptionPromotionalOffersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists the promotional offers of an auto-renewable subscription, each with its " +
			"prices in every territory it is available in.\n\n" +
			"`subscription_id` is required because Apple publishes no top-level promotional offer " +
			"collection. Each returned offer costs one more request for its prices, made after filtering " +
			"and `limit`, so narrow the listing when only a few offers are needed. To manage an offer, use " +
			"`apple_subscription_promotional_offer`.",

		Attributes: map[string]schema.Attribute{
			"subscription_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the `apple_subscription` whose promotional offers to list.",
				Required:            true,
			},
			"territories": schema.ListAttribute{
				MarkdownDescription: "Three-letter Apple territory codes, for example `[\"USA\", \"GBR\"]`: " +
					"return only offers available in them. Sent to Apple as a filter rather than applied in " +
					"memory. Each offer's `prices` still lists every territory it is available in.",
				Optional:    true,
				ElementType: types.StringType,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(TerritoryValidator),
				},
			},
			"name_pattern": schema.StringAttribute{
				MarkdownDescription: "Return only offers whose reference name matches this regular expression " +
					"(a substring match unless anchored).",
				Optional: true,
			},
			"offer_code": schema.StringAttribute{
				MarkdownDescription: "Return only the offer with this offer code. Exact match.",
				Optional:            true,
			},
			"offer_mode": schema.StringAttribute{
				MarkdownDescription: "Return only offers of this mode. Exact match on one of `FREE_TRIAL`, " +
					"`PAY_AS_YOU_GO` or `PAY_UP_FRONT`.",
				Optional:   true,
				Validators: []validator.String{OfferModeValidator},
			},
			"limit": schema.Int64Attribute{
				MarkdownDescription: "Maximum number of offers to return. Applied after filtering and sorting.",
				Optional:            true,
			},
			"sort_by": schema.StringAttribute{
				MarkdownDescription: "Field to sort by: `name` (default), `offer_code` or `offer_mode`. Ties " +
					"are ordered by offer code.",
				Optional:   true,
				Validators: []validator.String{PromotionalOfferSortByValidator},
			},
			"sort_order": schema.StringAttribute{
				MarkdownDescription: "Sort direction: `asc` (default) or `desc`.",
				Optional:            true,
				Validators:          []validator.String{SortOrderValidator},
			},
			"promotional_offers": schema.ListNestedAttribute{
				MarkdownDescription: "The promotional offers matching the filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The unique Apple-generated identifier for the offer.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: promotionalOfferDescriptions["name"],
							Computed:            true,
						},
						"offer_code": schema.StringAttribute{
							MarkdownDescription: promotionalOfferDescriptions["offer_code"],
							Computed:            true,
						},
						"offer_mode": schema.StringAttribute{
							MarkdownDescription: "What the customer pays during the offer: `FREE_TRIAL`, " +
								"`PAY_AS_YOU_GO` or `PAY_UP_FRONT`.",
							Computed: true,
						},
						"duration": schema.StringAttribute{
							MarkdownDescription: "How long one offer period lasts, for example `ONE_MONTH`.",
							Computed:            true,
						},
						"number_of_periods": schema.Int64Attribute{
							MarkdownDescription: "How many `duration` periods the offer lasts.",
							Computed:            true,
						},
						"target_subscription_plan_type": schema.StringAttribute{
							MarkdownDescription: "Which plan the offer applies to, `MONTHLY` or `UPFRONT`, when " +
								"Apple reports one.",
							Computed: true,
						},
						"prices": schema.ListNestedAttribute{
							MarkdownDescription: "The offer's price in each territory it is available in, " +
								"ordered by territory.",
							Computed: true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"territory_id": schema.StringAttribute{
										MarkdownDescription: promotionalOfferDescriptions["territory_id"],
										Computed:            true,
									},
									"price_point_id": schema.StringAttribute{
										MarkdownDescription: "The price point charged in this territory. Null " +
											"for a free offer.",
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
			"total_count": schema.Int64Attribute{
				MarkdownDescription: "Number of offers Apple returned, after the `territories` filter and before " +
					"the others.",
				Computed: true,
			},
			"filtered_count": schema.Int64Attribute{
				MarkdownDescription: "Number of offers remaining after filtering, before the limit.",
				Computed:            true,
			},
		},
	}
}

// Read fetches and filters the promotional offers, then reads the prices of
// the ones it returns.
func (d *subscriptionPromotionalOffersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	tflog.Info(ctx, "Reading subscription promotional offers data source")

	var config subscriptionPromotionalOffersDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	subscriptionID := config.SubscriptionID.ValueString()
	ctx = tflog.SetField(ctx, "subscription_id", subscriptionID)

	var territories []string
	if !config.Territories.IsNull() && !config.Territories.IsUnknown() {
		var elements []types.String
		resp.Diagnostics.Append(config.Territories.ElementsAs(ctx, &elements, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, territory := range elements {
			if territory.IsNull() || territory.IsUnknown() {
				continue
			}
			territories = append(territories, territory.ValueString())
		}
	}

	offers, err := d.client.GetSubscriptionPromotionalOffers(subscriptionID, territories)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read Subscription Promotional Offers",
			fmt.Sprintf("Could not retrieve promotional offers for subscription '%s': %s", subscriptionID, err.Error()),
		)
		return
	}

	totalCount := len(offers)

	filtered, err := FilterPromotionalOffers(offers, PromotionalOfferFilters{
		NamePattern: config.NamePattern.ValueString(),
		OfferCode:   config.OfferCode.ValueString(),
		OfferMode:   config.OfferMode.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Invalid Filter", err.Error())
		return
	}
	filteredCount := len(filtered)

	SortPromotionalOffers(filtered, config.SortBy.ValueString(), config.SortOrder.ValueString())

	if limit := int(config.Limit.ValueInt64()); limit > 0 && limit < len(filtered) {
		filtered = filtered[:limit]
	}

	offerModels := make([]subscriptionPromotionalOfferListModel, len(filtered))
	for i, offer := range filtered {
		prices, err := d.client.GetSubscriptionPromotionalOfferPrices(offer.ID)
		if err != nil {
			resp.Diagnostics.AddError(
				"Unable to Read Subscription Promotional Offer Prices",
				fmt.Sprintf("Could not retrieve the prices of promotional offer '%s': %s", offer.ID, err.Error()),
			)
			return
		}

		var model subscriptionPromotionalOfferModel
		refreshPromotionalOffer(&model, &offer, prices)
		offerModels[i] = subscriptionPromotionalOfferListModel{
			ID:                         types.StringValue(offer.ID),
			Name:                       model.Name,
			OfferCode:                  model.OfferCode,
			OfferMode:                  model.OfferMode,
			Duration:                   model.Duration,
			NumberOfPeriods:            model.NumberOfPeriods,
			TargetSubscriptionPlanType: model.TargetSubscriptionPlanType,
			Prices:                     model.Prices,
		}
	}

	config.PromotionalOffers = offerModels
	config.TotalCount = types.Int64Value(int64(totalCount))
	config.FilteredCount = types.Int64Value(int64(filteredCount))

	tflog.Info(ctx, "Subscription promotional offers data source read completed", map[string]interface{}{
		"total_count":    totalCount,
		"filtered_count": filteredCount,
		"returned_count": len(offerModels),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// Configure adds the provider configured client to the data source.
func (d *subscriptionPromotionalOffersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*apple.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *apple.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}
