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
	_ datasource.DataSource              = &subscriptionIntroductoryOffersDataSource{}
	_ datasource.DataSourceWithConfigure = &subscriptionIntroductoryOffersDataSource{}
)

func NewSubscriptionIntroductoryOffersDataSource() datasource.DataSource {
	return &subscriptionIntroductoryOffersDataSource{}
}

type subscriptionIntroductoryOffersDataSource struct {
	client *apple.Client
}

// Metadata returns the data source type name.
func (d *subscriptionIntroductoryOffersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subscription_introductory_offers"
}

// Schema defines the schema for the data source.
func (d *subscriptionIntroductoryOffersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists the introductory offers of an auto-renewable subscription: one record per " +
			"offer, and Apple keeps at most one offer per territory at a time.\n\n" +
			"`subscription_id` is required because Apple publishes no top-level introductory offer " +
			"collection — an offer is reachable only through its subscription. To manage offers, use " +
			"`apple_subscription_introductory_offer_schedule` (every territory at once) or " +
			"`apple_subscription_introductory_offer` (one territory).",

		Attributes: map[string]schema.Attribute{
			"subscription_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the `apple_subscription` whose introductory offers to list.",
				Required:            true,
			},
			"territories": schema.ListAttribute{
				MarkdownDescription: "Three-letter Apple territory codes to restrict the listing to, for example " +
					"`[\"USA\", \"GBR\"]`. Sent to Apple as a filter rather than applied in memory. Omit it to " +
					"list the offers in every territory.",
				Optional:    true,
				ElementType: types.StringType,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(TerritoryValidator),
				},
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
				MarkdownDescription: "Field to sort by: `territory` (default), `start_date`, `end_date` or " +
					"`offer_mode`. Ties are ordered by territory, then start date.",
				Optional:   true,
				Validators: []validator.String{IntroductoryOfferSortByValidator},
			},
			"sort_order": schema.StringAttribute{
				MarkdownDescription: "Sort direction: `asc` (default) or `desc`.",
				Optional:            true,
				Validators:          []validator.String{SortOrderValidator},
			},
			"introductory_offers": schema.ListNestedAttribute{
				MarkdownDescription: "The introductory offers matching the filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The unique Apple-generated identifier for the offer.",
							Computed:            true,
						},
						"territory_id": schema.StringAttribute{
							MarkdownDescription: "The three-letter Apple territory code the offer applies in.",
							Computed:            true,
						},
						"offer_mode": schema.StringAttribute{
							MarkdownDescription: "What the customer pays during the offer: `FREE_TRIAL`, " +
								"`PAY_AS_YOU_GO` or `PAY_UP_FRONT`.",
							Computed: true,
						},
						"duration": schema.StringAttribute{
							MarkdownDescription: "How long one offer period lasts, for example `ONE_WEEK`.",
							Computed:            true,
						},
						"number_of_periods": schema.Int64Attribute{
							MarkdownDescription: "How many `duration` periods the offer lasts.",
							Computed:            true,
						},
						"price_point_id": schema.StringAttribute{
							MarkdownDescription: "The price point the customer pays during the offer. Null for a " +
								"free trial.",
							Computed: true,
						},
						"start_date": schema.StringAttribute{
							MarkdownDescription: "The first day the offer is available, as `YYYY-MM-DD`. Apple " +
								"records the day the offer was created when none was given.",
							Computed: true,
						},
						"end_date": schema.StringAttribute{
							MarkdownDescription: "The last day the offer is available, as `YYYY-MM-DD`. Null for an " +
								"offer with no end.",
							Computed: true,
						},
						"target_subscription_plan_type": schema.StringAttribute{
							MarkdownDescription: "Which plan the offer applies to, `MONTHLY` or `UPFRONT`, when " +
								"Apple reports one.",
							Computed: true,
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

// Read fetches and filters the introductory offers.
func (d *subscriptionIntroductoryOffersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	tflog.Info(ctx, "Reading subscription introductory offers data source")

	var config subscriptionIntroductoryOffersDataSourceModel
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

	offers, err := d.client.GetSubscriptionIntroductoryOffers(subscriptionID, territories)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read Subscription Introductory Offers",
			fmt.Sprintf("Could not retrieve introductory offers for subscription '%s': %s", subscriptionID, err.Error()),
		)
		return
	}

	totalCount := len(offers)

	filtered := FilterIntroductoryOffers(offers, IntroductoryOfferFilters{
		OfferMode: config.OfferMode.ValueString(),
	})
	filteredCount := len(filtered)

	SortIntroductoryOffers(filtered, config.SortBy.ValueString(), config.SortOrder.ValueString())

	if limit := int(config.Limit.ValueInt64()); limit > 0 && limit < len(filtered) {
		filtered = filtered[:limit]
	}

	offerModels := make([]subscriptionIntroductoryOfferListModel, len(filtered))
	for i, offer := range filtered {
		offerModels[i] = subscriptionIntroductoryOfferListModel{
			ID:                      types.StringValue(offer.ID),
			introductoryOfferValues: introductoryOfferEntryFromAPI(offer),
		}
	}

	config.IntroductoryOffers = offerModels
	config.TotalCount = types.Int64Value(int64(totalCount))
	config.FilteredCount = types.Int64Value(int64(filteredCount))

	tflog.Info(ctx, "Subscription introductory offers data source read completed", map[string]interface{}{
		"total_count":    totalCount,
		"filtered_count": filteredCount,
		"returned_count": len(offerModels),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// Configure adds the provider configured client to the data source.
func (d *subscriptionIntroductoryOffersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
