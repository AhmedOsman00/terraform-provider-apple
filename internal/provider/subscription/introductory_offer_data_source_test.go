// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package subscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple"
	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// readIntroductoryOffers runs the data source's Read against a fake App Store
// Connect holding listedOffers() under sub-1, which applies filter[territory]
// the way Apple does, and returns the state it wrote and the queries it saw.
func readIntroductoryOffers(t *testing.T, config subscriptionIntroductoryOffersDataSourceModel) (subscriptionIntroductoryOffersDataSourceModel, []string) {
	t.Helper()
	ctx := context.Background()

	var queries []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/subscriptions/sub-1/introductoryOffers" {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"errors":[{"status":"404","title":"Not found"}]}`)
			return
		}
		queries = append(queries, r.URL.RawQuery)
		offers := listedOffers()
		if filter := r.URL.Query().Get("filter[territory]"); filter != "" {
			wanted := strings.Split(filter, ",")
			offers = slices.DeleteFunc(offers, func(o models.SubscriptionIntroductoryOffer) bool {
				return !slices.Contains(wanted, offerTerritory(o))
			})
		}
		data, _ := json.Marshal(offers)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data":%s,"links":{}}`, data)
	}))
	t.Cleanup(srv.Close)

	d := &subscriptionIntroductoryOffersDataSource{
		client: &apple.Client{HostURL: srv.URL, HTTPClient: srv.Client(), Token: "test"},
	}
	var schemaResp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	s := schemaResp.Schema

	cfg := tfsdk.Config{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, config); diags.HasError() {
		t.Fatalf("building config: %v", diags)
	}
	cfg.Raw = state.Raw

	resp := datasource.ReadResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
	d.Read(ctx, datasource.ReadRequest{Config: cfg}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read: %v", resp.Diagnostics)
	}

	var got subscriptionIntroductoryOffersDataSourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	return got, queries
}

func offersConfig() subscriptionIntroductoryOffersDataSourceModel {
	return subscriptionIntroductoryOffersDataSourceModel{
		SubscriptionID: types.StringValue("sub-1"),
		Territories:    types.ListNull(types.StringType),
		OfferMode:      types.StringNull(),
		Limit:          types.Int64Null(),
		SortBy:         types.StringNull(),
		SortOrder:      types.StringNull(),
		TotalCount:     types.Int64Unknown(),
		FilteredCount:  types.Int64Unknown(),
	}
}

func listedIDs(models []subscriptionIntroductoryOfferListModel) []string {
	out := make([]string, 0, len(models))
	for _, m := range models {
		out = append(out, m.ID.ValueString())
	}
	return out
}

func TestIntroductoryOffersReadRecordsEveryOffer(t *testing.T) {
	got, queries := readIntroductoryOffers(t, offersConfig())

	if want := []string{"bare", "egy", "gbr", "gbr-later", "usa"}; !equalStrings(listedIDs(got.IntroductoryOffers), want) {
		t.Errorf("offers %v, want %v", listedIDs(got.IntroductoryOffers), want)
	}
	if got.TotalCount.ValueInt64() != 5 || got.FilteredCount.ValueInt64() != 5 {
		t.Errorf("counts %v/%v, want 5/5", got.TotalCount, got.FilteredCount)
	}
	if len(queries) != 1 || strings.Contains(queries[0], "filter") {
		t.Errorf("queries %v, want one unfiltered request", queries)
	}

	// The record carries Apple's values, through the same conversion an
	// import uses, and a free trial's price point is null rather than "".
	usa := got.IntroductoryOffers[4]
	if usa.TerritoryID.ValueString() != "USA" || usa.OfferMode.ValueString() != "FREE_TRIAL" ||
		usa.StartDate.ValueString() != "2026-01-01" || !usa.EndDate.IsNull() || !usa.PricePointID.IsNull() {
		t.Errorf("usa offer recorded as %+v", usa)
	}
}

func TestIntroductoryOffersReadSendsTerritoriesToApple(t *testing.T) {
	config := offersConfig()
	config.Territories = types.ListValueMust(types.StringType, []attr.Value{types.StringValue("GBR"), types.StringValue("EGY")})

	got, queries := readIntroductoryOffers(t, config)

	if len(queries) != 1 || !strings.Contains(queries[0], "filter%5Bterritory%5D=GBR%2CEGY") {
		t.Errorf("queries %v, want filter[territory]=GBR,EGY", queries)
	}
	// total_count is what Apple returned, so it follows the territory filter.
	if got.TotalCount.ValueInt64() != 3 {
		t.Errorf("total_count %v, want 3", got.TotalCount)
	}
}

func TestIntroductoryOffersReadFiltersSortsAndLimits(t *testing.T) {
	config := offersConfig()
	config.OfferMode = types.StringValue("FREE_TRIAL")
	config.SortBy = types.StringValue("start_date")
	config.SortOrder = types.StringValue("desc")
	config.Limit = types.Int64Value(1)

	got, _ := readIntroductoryOffers(t, config)

	if want := []string{"egy"}; !equalStrings(listedIDs(got.IntroductoryOffers), want) {
		t.Errorf("offers %v, want %v", listedIDs(got.IntroductoryOffers), want)
	}
	if got.TotalCount.ValueInt64() != 5 || got.FilteredCount.ValueInt64() != 2 {
		t.Errorf("counts %v/%v, want 5/2", got.TotalCount, got.FilteredCount)
	}
}
