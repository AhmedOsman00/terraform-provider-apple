// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package subscription

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple"
	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// promoPrice is one price the fake holds.
type promoPrice struct {
	ID, Territory, Point string
}

// promoServer is an App Store Connect that keeps promotional offers and their
// prices between requests. Like Apple, it treats the prices relationship of a
// PATCH as the complete set, refuses one naming a price that is not in
// "included", and derives a price's ID from its content.
type promoServer struct {
	mu       sync.Mutex
	offers   map[string]models.SubscriptionPromotionalOfferAttributes
	prices   map[string][]promoPrice
	nextID   int
	requests []string
	bodies   map[string]string
}

func newPromoServer(t *testing.T) (*promoServer, *subscriptionPromotionalOfferResource) {
	t.Helper()
	ps := &promoServer{
		offers: map[string]models.SubscriptionPromotionalOfferAttributes{},
		prices: map[string][]promoPrice{},
		bodies: map[string]string{},
	}
	srv := httptest.NewServer(http.HandlerFunc(ps.serve))
	t.Cleanup(srv.Close)
	client := &apple.Client{HostURL: srv.URL, HTTPClient: srv.Client(), WriteHTTPClient: srv.Client(), Token: "test"}
	return ps, &subscriptionPromotionalOfferResource{client: client}
}

func (ps *promoServer) id(prefix string) string {
	ps.nextID++
	return fmt.Sprintf("%s-%d", prefix, ps.nextID)
}

// hold seeds an offer on sub-1.
func (ps *promoServer) hold(offerID, code string, prices ...promoPrice) {
	mode := models.SubscriptionOfferModeFreeTrial
	duration := models.SubscriptionOfferDuration("ONE_MONTH")
	periods := 1
	name := "Win back"
	ps.offers[offerID] = models.SubscriptionPromotionalOfferAttributes{
		Name: &name, OfferCode: &code, OfferMode: &mode, Duration: &duration, NumberOfPeriods: &periods,
	}
	ps.prices[offerID] = prices
}

func (ps *promoServer) serve(w http.ResponseWriter, r *http.Request) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	key := r.Method + " " + r.URL.Path
	ps.requests = append(ps.requests, key)
	body, _ := io.ReadAll(r.Body)
	ps.bodies[key] = string(body)

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	switch {
	case r.Method == "GET" && len(parts) == 4 && parts[1] == "subscriptions" && parts[3] == "promotionalOffers":
		ids := make([]string, 0, len(ps.offers))
		for id := range ps.offers {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		records := make([]string, 0, len(ids))
		for _, id := range ids {
			records = append(records, ps.offerJSON(id, false))
		}
		fmt.Fprintf(w, `{"data":[%s],"links":{}}`, strings.Join(records, ","))

	case r.Method == "GET" && len(parts) == 3 && parts[1] == "subscriptionPromotionalOffers":
		if _, ok := ps.offers[parts[2]]; !ok {
			ps.notFound(w)
			return
		}
		fmt.Fprintf(w, `{"data":%s}`, ps.offerJSON(parts[2], true))

	case r.Method == "GET" && len(parts) == 4 && parts[1] == "subscriptionPromotionalOffers" && parts[3] == "prices":
		prices, ok := ps.prices[parts[2]]
		if !ok {
			ps.notFound(w)
			return
		}
		records := make([]string, 0, len(prices))
		for _, price := range prices {
			records = append(records, priceJSON(price))
		}
		fmt.Fprintf(w, `{"data":[%s],"links":{}}`, strings.Join(records, ","))

	case r.Method == "POST" && len(parts) == 2 && parts[1] == "subscriptionPromotionalOffers":
		var request models.SubscriptionPromotionalOfferWriteRequest[models.SubscriptionPromotionalOfferCreateRequest]
		if err := json.Unmarshal(body, &request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		attributes := request.Data.Attributes
		for _, held := range ps.offers {
			if *held.OfferCode == attributes.OfferCode {
				w.WriteHeader(http.StatusConflict)
				fmt.Fprint(w, `{"errors":[{"status":"409","code":"ENTITY_ERROR","title":"conflict","detail":"An offer with this code already exists."}]}`)
				return
			}
		}
		offerID := ps.id("offer")
		ps.offers[offerID] = models.SubscriptionPromotionalOfferAttributes{
			Name: &attributes.Name, OfferCode: &attributes.OfferCode, OfferMode: &attributes.OfferMode,
			Duration: &attributes.Duration, NumberOfPeriods: &attributes.NumberOfPeriods,
		}
		ps.prices[offerID] = ps.inline(request.Included)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"data":%s}`, ps.offerJSON(offerID, false))

	case r.Method == "PATCH" && len(parts) == 3 && parts[1] == "subscriptionPromotionalOffers":
		var request models.SubscriptionPromotionalOfferWriteRequest[models.SubscriptionPromotionalOfferUpdateRequest]
		if err := json.Unmarshal(body, &request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		inlined := map[string]bool{}
		for _, price := range request.Included {
			inlined[price.ID] = true
		}
		for _, linkage := range request.Data.Relationships.Prices.Data {
			if !inlined[linkage.ID] {
				w.WriteHeader(http.StatusConflict)
				fmt.Fprint(w, `{"errors":[{"status":"409","code":"ENTITY_ERROR.RELATIONSHIP.INVALID","title":"invalid","detail":"Missing a required include subscriptionPricePoint"}]}`)
				return
			}
		}
		ps.prices[parts[2]] = ps.inline(request.Included)
		fmt.Fprintf(w, `{"data":%s}`, ps.offerJSON(parts[2], false))

	case r.Method == "DELETE" && len(parts) == 3 && parts[1] == "subscriptionPromotionalOffers":
		if _, ok := ps.offers[parts[2]]; !ok {
			ps.notFound(w)
			return
		}
		delete(ps.offers, parts[2])
		delete(ps.prices, parts[2])
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "unexpected "+key, http.StatusTeapot)
	}
}

func (ps *promoServer) inline(included []models.SubscriptionPromotionalOfferPriceInlineCreate) []promoPrice {
	prices := make([]promoPrice, 0, len(included))
	for _, price := range included {
		created := promoPrice{}
		if t := price.Relationships.Territory; t != nil {
			created.Territory = t.Data.ID
		}
		if p := price.Relationships.SubscriptionPricePoint; p != nil {
			created.Point = p.Data.ID
		}
		created.ID = "p-" + created.Territory + "-" + created.Point
		prices = append(prices, created)
	}
	return prices
}

func (ps *promoServer) notFound(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprint(w, `{"errors":[{"status":"404","code":"NOT_FOUND","title":"not found","detail":"The specified resource does not exist"}]}`)
}

func (ps *promoServer) offerJSON(id string, withSubscription bool) string {
	attributes, _ := json.Marshal(ps.offers[id])
	relationships := ""
	if withSubscription {
		relationships = `,"relationships":{"subscription":{"data":{"type":"subscriptions","id":"sub-1"}}}`
	}
	return fmt.Sprintf(`{"type":"subscriptionPromotionalOffers","id":%q,"attributes":%s%s}`, id, attributes, relationships)
}

func priceJSON(price promoPrice) string {
	relationships := fmt.Sprintf(`"territory":{"data":{"type":"territories","id":%q}}`, price.Territory)
	if price.Point != "" {
		relationships += fmt.Sprintf(`,"subscriptionPricePoint":{"data":{"type":"subscriptionPricePoints","id":%q}}`, price.Point)
	}
	return fmt.Sprintf(`{"type":"subscriptionPromotionalOfferPrices","id":%q,"relationships":{%s}}`, price.ID, relationships)
}

// writes lists the requests that changed something, in order.
func (ps *promoServer) writes() []string {
	var writes []string
	for _, request := range ps.requests {
		if !strings.HasPrefix(request, "GET ") {
			writes = append(writes, request)
		}
	}
	return writes
}

func promoSchema(t *testing.T) schema.Schema {
	t.Helper()
	var resp resource.SchemaResponse
	(&subscriptionPromotionalOfferResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", resp.Diagnostics)
	}
	return resp.Schema
}

func promoState(t *testing.T, s schema.Schema, model subscriptionPromotionalOfferModel) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatalf("building state: %v", diags)
	}
	return state
}

func promoIn(t *testing.T, state tfsdk.State) subscriptionPromotionalOfferModel {
	t.Helper()
	var model subscriptionPromotionalOfferModel
	if diags := state.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	return model
}

func promoPriceValue(territory, point string) promotionalOfferPriceValues {
	value := promotionalOfferPriceValues{TerritoryID: types.StringValue(territory), PricePointID: types.StringNull()}
	if point != "" {
		value.PricePointID = types.StringValue(point)
	}
	return value
}

func promoModel(id types.String, mode string, prices ...promotionalOfferPriceValues) subscriptionPromotionalOfferModel {
	return subscriptionPromotionalOfferModel{
		ID:                         id,
		SubscriptionID:             types.StringValue("sub-1"),
		Name:                       types.StringValue("Win back"),
		OfferCode:                  types.StringValue("win_back"),
		OfferMode:                  types.StringValue(mode),
		Duration:                   types.StringValue("ONE_MONTH"),
		NumberOfPeriods:            types.Int64Value(1),
		TargetSubscriptionPlanType: types.StringNull(),
		Prices:                     prices,
	}
}

func territoriesOfPrices(prices []promotionalOfferPriceValues) string {
	out := make([]string, 0, len(prices))
	for _, price := range prices {
		entry := price.TerritoryID.ValueString()
		if !price.PricePointID.IsNull() {
			entry += "=" + price.PricePointID.ValueString()
		}
		out = append(out, entry)
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

// TestPromotionalOfferCreateSendsPricesInline checks that the offer and every
// price go out in one POST, the prices under placeholders, and that the
// target plan type left unknown by the plan is resolved rather than stored
// unknown.
func TestPromotionalOfferCreateSendsPricesInline(t *testing.T) {
	ps, r := newPromoServer(t)
	s := promoSchema(t)
	plan := promoModel(types.StringUnknown(), "FREE_TRIAL", promoPriceValue("USA", ""), promoPriceValue("GBR", ""))
	plan.TargetSubscriptionPlanType = types.StringUnknown()
	planned := promoState(t, s, plan)

	resp := resource.CreateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}}
	r.Create(context.Background(), resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: planned.Raw}}, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create: %v", resp.Diagnostics)
	}
	if got := ps.writes(); strings.Join(got, ",") != "POST /v1/subscriptionPromotionalOffers" {
		t.Errorf("writes = %v, want one POST", got)
	}
	body := ps.bodies["POST /v1/subscriptionPromotionalOffers"]
	for _, want := range []string{`"offerCode":"win_back"`, `"id":"${price0}"`, `"id":"${price1}"`, `"subscription":{"data":{"type":"subscriptions","id":"sub-1"}}`} {
		if !strings.Contains(body, want) {
			t.Errorf("create body lacks %s: %s", want, body)
		}
	}
	if strings.Contains(body, "subscriptionPricePoint") {
		t.Errorf("a free offer's prices named a price point: %s", body)
	}

	got := promoIn(t, resp.State)
	if got.ID.ValueString() != "offer-1" {
		t.Errorf("id = %v, want offer-1", got.ID)
	}
	if !got.TargetSubscriptionPlanType.IsNull() {
		t.Errorf("target_subscription_plan_type = %v, want null", got.TargetSubscriptionPlanType)
	}
}

// TestPromotionalOfferCreateNamesTheImportForATakenCode checks the diagnostic
// for an offer code already on the subscription.
func TestPromotionalOfferCreateNamesTheImportForATakenCode(t *testing.T) {
	ps, r := newPromoServer(t)
	ps.hold("offer-live", "win_back", promoPrice{ID: "p-usa", Territory: "USA"})
	s := promoSchema(t)
	planned := promoState(t, s, promoModel(types.StringUnknown(), "FREE_TRIAL", promoPriceValue("USA", "")))

	resp := resource.CreateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}}
	r.Create(context.Background(), resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: planned.Raw}}, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded, want the conflict")
	}
	if got := resp.Diagnostics.Errors()[0]; got.Summary() != "Promotional Offer Code Already Used" || !strings.Contains(got.Detail(), `"sub-1/win_back"`) {
		t.Errorf("diagnostic = %s: %s", got.Summary(), got.Detail())
	}
}

// TestPromotionalOfferUpdateSendsTheWholeSetInline checks that a price change
// sends every planned price inline, the unchanged ones included, since Apple
// refuses a kept price named by ID, and that a dropped territory comes off.
func TestPromotionalOfferUpdateSendsTheWholeSetInline(t *testing.T) {
	ps, r := newPromoServer(t)
	ps.hold("offer-live", "win_back",
		promoPrice{ID: "p-USA-usa-1", Territory: "USA", Point: "usa-1"},
		promoPrice{ID: "p-GBR-gbr-1", Territory: "GBR", Point: "gbr-1"},
		promoPrice{ID: "p-DEU-deu-1", Territory: "DEU", Point: "deu-1"},
	)
	s := promoSchema(t)
	prior := promoState(t, s, promoModel(types.StringValue("offer-live"), "PAY_UP_FRONT",
		promoPriceValue("USA", "usa-1"), promoPriceValue("GBR", "gbr-1"), promoPriceValue("DEU", "deu-1")))
	planned := promoState(t, s, promoModel(types.StringValue("offer-live"), "PAY_UP_FRONT",
		promoPriceValue("USA", "usa-1"), promoPriceValue("GBR", "gbr-2")))

	resp := resource.UpdateResponse{State: prior}
	r.Update(context.Background(), resource.UpdateRequest{Plan: tfsdk.Plan{Schema: s, Raw: planned.Raw}, State: prior}, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Update: %v", resp.Diagnostics)
	}
	if got := ps.writes(); strings.Join(got, ",") != "PATCH /v1/subscriptionPromotionalOffers/offer-live" {
		t.Errorf("writes = %v, want one PATCH", got)
	}
	body := ps.bodies["PATCH /v1/subscriptionPromotionalOffers/offer-live"]
	for _, want := range []string{`"id":"usa-1"`, `"id":"gbr-2"`, `"id":"${price0}"`, `"id":"${price1}"`} {
		if !strings.Contains(body, want) {
			t.Errorf("PATCH body lacks %s: %s", want, body)
		}
	}

	var held []promotionalOfferPriceValues
	for _, price := range ps.prices["offer-live"] {
		held = append(held, promoPriceValue(price.Territory, price.Point))
	}
	if got := territoriesOfPrices(held); got != "GBR=gbr-2,USA=usa-1" {
		t.Errorf("Apple holds %s, want GBR=gbr-2,USA=usa-1", got)
	}
}

// TestPromotionalOfferRead covers a refresh: Apple's prices replace state's,
// and a deleted offer is removed.
func TestPromotionalOfferRead(t *testing.T) {
	t.Run("prices are refreshed from the offer's own collection", func(t *testing.T) {
		ps, r := newPromoServer(t)
		ps.hold("offer-live", "win_back",
			promoPrice{ID: "p-usa", Territory: "USA"},
			promoPrice{ID: "p-fra", Territory: "FRA"},
		)
		s := promoSchema(t)
		state := promoState(t, s, promoModel(types.StringValue("offer-live"), "FREE_TRIAL", promoPriceValue("USA", "")))

		resp := resource.ReadResponse{State: state}
		r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("Read: %v", resp.Diagnostics)
		}
		if got := territoriesOfPrices(promoIn(t, resp.State).Prices); got != "FRA,USA" {
			t.Errorf("prices = %s, want FRA,USA", got)
		}
	})

	t.Run("a deleted offer is removed", func(t *testing.T) {
		_, r := newPromoServer(t)
		s := promoSchema(t)
		state := promoState(t, s, promoModel(types.StringValue("offer-gone"), "FREE_TRIAL", promoPriceValue("USA", "")))

		resp := resource.ReadResponse{State: state}
		r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("Read: %v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Errorf("state = %v, want it removed", resp.State.Raw)
		}
	})
}

// TestPromotionalOfferImport checks both import forms record the same state,
// the subscription coming from include=subscription for a bare ID.
func TestPromotionalOfferImport(t *testing.T) {
	for _, id := range []string{"offer-live", "6740021496/win_back"} {
		t.Run(id, func(t *testing.T) {
			ps, r := newPromoServer(t)
			ps.hold("offer-live", "win_back", promoPrice{ID: "p-usa", Territory: "USA"})
			s := promoSchema(t)

			resp := resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}}
			r.ImportState(context.Background(), resource.ImportStateRequest{ID: id}, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("ImportState: %v", resp.Diagnostics)
			}
			got := promoIn(t, resp.State)
			if got.ID.ValueString() != "offer-live" || got.OfferCode.ValueString() != "win_back" {
				t.Errorf("imported %v / %v", got.ID, got.OfferCode)
			}
			if got.SubscriptionID.IsNull() {
				t.Error("subscription_id is null")
			}
			if territoriesOfPrices(got.Prices) != "USA" {
				t.Errorf("prices = %s, want USA", territoriesOfPrices(got.Prices))
			}
		})
	}

	t.Run("an unknown offer code is refused", func(t *testing.T) {
		_, r := newPromoServer(t)
		s := promoSchema(t)
		resp := resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}}
		r.ImportState(context.Background(), resource.ImportStateRequest{ID: "6740021496/missing"}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("ImportState succeeded for an offer code nobody holds")
		}
	})
}

// TestPromotionalOfferDelete checks destroy deletes the offer and tolerates
// one already gone.
func TestPromotionalOfferDelete(t *testing.T) {
	ps, r := newPromoServer(t)
	ps.hold("offer-live", "win_back", promoPrice{ID: "p-usa", Territory: "USA"})
	s := promoSchema(t)

	for _, id := range []string{"offer-live", "offer-live"} {
		state := promoState(t, s, promoModel(types.StringValue(id), "FREE_TRIAL", promoPriceValue("USA", "")))
		resp := resource.DeleteResponse{State: state}
		r.Delete(context.Background(), resource.DeleteRequest{State: state}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete: %v", resp.Diagnostics)
		}
	}
	if _, ok := ps.offers["offer-live"]; ok {
		t.Error("the offer is still held")
	}
}

// TestPromotionalOfferValidateConfig checks the two plan-time refusals.
func TestPromotionalOfferValidateConfig(t *testing.T) {
	cases := []struct {
		name  string
		model subscriptionPromotionalOfferModel
		want  string
	}{
		{
			name:  "a free offer with a price point",
			model: promoModel(types.StringNull(), "FREE_TRIAL", promoPriceValue("USA", "usa-1")),
			want:  "Price Point Does Not Fit The Offer Mode",
		},
		{
			name:  "a paid offer without one",
			model: promoModel(types.StringNull(), "PAY_UP_FRONT", promoPriceValue("USA", "")),
			want:  "Price Point Does Not Fit The Offer Mode",
		},
		{
			name:  "a territory twice",
			model: promoModel(types.StringNull(), "PAY_UP_FRONT", promoPriceValue("USA", "usa-1"), promoPriceValue("USA", "usa-2")),
			want:  "Duplicate Promotional Offer Territory",
		},
		{
			name:  "a valid paid offer",
			model: promoModel(types.StringNull(), "PAY_AS_YOU_GO", promoPriceValue("USA", "usa-1"), promoPriceValue("GBR", "gbr-1")),
		},
	}

	s := promoSchema(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := promoState(t, s, tc.model)
			resp := resource.ValidateConfigResponse{}
			(&subscriptionPromotionalOfferResource{}).ValidateConfig(context.Background(),
				resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: s, Raw: state.Raw}}, &resp)

			if tc.want == "" {
				if resp.Diagnostics.HasError() {
					t.Errorf("unexpected error: %v", resp.Diagnostics)
				}
				return
			}
			if !resp.Diagnostics.HasError() || resp.Diagnostics.Errors()[0].Summary() != tc.want {
				t.Errorf("diagnostics = %v, want %s", resp.Diagnostics, tc.want)
			}
		})
	}
}

func TestIsPromotionalOfferImportComposite(t *testing.T) {
	cases := []struct {
		id, subscription, code string
		ok                     bool
	}{
		{"6740021496/win_back", "6740021496", "win_back", true},
		{"6740021496/win/back", "6740021496", "win/back", true},
		{"eyJz/IjoiNjc0", "", "", false},
		{"offer-id", "", "", false},
		{"6740021496/", "", "", false},
	}
	for _, tc := range cases {
		subscription, code, ok := isPromotionalOfferImportComposite(tc.id)
		if subscription != tc.subscription || code != tc.code || ok != tc.ok {
			t.Errorf("%q = (%q, %q, %v), want (%q, %q, %v)", tc.id, subscription, code, ok, tc.subscription, tc.code, tc.ok)
		}
	}
}

func TestFilterAndSortPromotionalOffers(t *testing.T) {
	offer := func(id, name, code string, mode models.SubscriptionOfferMode) models.SubscriptionPromotionalOffer {
		return models.SubscriptionPromotionalOffer{ID: id, Attributes: models.SubscriptionPromotionalOfferAttributes{
			Name: &name, OfferCode: &code, OfferMode: &mode}}
	}
	offers := []models.SubscriptionPromotionalOffer{
		offer("3", "win back", "wb", models.SubscriptionOfferModeFreeTrial),
		offer("1", "Annual discount", "annual", models.SubscriptionOfferModePayUpFront),
		offer("2", "Win back paid", "wb-paid", models.SubscriptionOfferModePayAsYouGo),
	}

	ids := func(offers []models.SubscriptionPromotionalOffer) string {
		out := make([]string, 0, len(offers))
		for _, o := range offers {
			out = append(out, o.ID)
		}
		return strings.Join(out, ",")
	}

	all, err := FilterPromotionalOffers(offers, PromotionalOfferFilters{})
	if err != nil {
		t.Fatal(err)
	}
	SortPromotionalOffers(all, "", "")
	if got := ids(all); got != "1,3,2" {
		t.Errorf("sorted by name = %s, want 1,3,2", got)
	}
	SortPromotionalOffers(all, "offer_code", "desc")
	if got := ids(all); got != "2,3,1" {
		t.Errorf("sorted by offer_code desc = %s, want 2,3,1", got)
	}

	byPattern, err := FilterPromotionalOffers(offers, PromotionalOfferFilters{NamePattern: "^[Ww]in"})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(byPattern); got != "3,2" {
		t.Errorf("name_pattern = %s, want 3,2", got)
	}

	byCode, _ := FilterPromotionalOffers(offers, PromotionalOfferFilters{OfferCode: "wb"})
	if got := ids(byCode); got != "3" {
		t.Errorf("offer_code = %s, want 3", got)
	}

	byMode, _ := FilterPromotionalOffers(offers, PromotionalOfferFilters{OfferMode: "PAY_AS_YOU_GO"})
	if got := ids(byMode); got != "2" {
		t.Errorf("offer_mode = %s, want 2", got)
	}

	if _, err := FilterPromotionalOffers(offers, PromotionalOfferFilters{NamePattern: "("}); err == nil {
		t.Error("a malformed name_pattern was accepted")
	}
}
