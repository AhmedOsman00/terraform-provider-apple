// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package subscription

import (
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple"
	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// SubscriptionGroupFilters represents the filtering configuration for groups.
type SubscriptionGroupFilters struct {
	ReferenceNamePattern string
}

// FilterSubscriptionGroups applies filters to a list of subscription groups.
//
// Patterns are regular expressions matched as substrings unless anchored, which
// is the convention the device, merchant, passtypeid and profile packages
// follow. The bundle and certificate packages use globs instead; these are new
// data sources, so they take the more expressive of the two.
func FilterSubscriptionGroups(groups []models.SubscriptionGroup, filters SubscriptionGroupFilters) ([]models.SubscriptionGroup, error) {
	if filters.ReferenceNamePattern != "" {
		if _, err := regexp.Compile(filters.ReferenceNamePattern); err != nil {
			return nil, fmt.Errorf("invalid reference_name_pattern %q: %w", filters.ReferenceNamePattern, err)
		}
	}

	filtered := make([]models.SubscriptionGroup, 0, len(groups))
	for _, group := range groups {
		if filters.ReferenceNamePattern != "" {
			matched, err := regexp.MatchString(filters.ReferenceNamePattern, group.Attributes.ReferenceName)
			if err != nil || !matched {
				continue
			}
		}
		filtered = append(filtered, group)
	}

	return filtered, nil
}

// SortSubscriptionGroups sorts subscription groups in place.
func SortSubscriptionGroups(groups []models.SubscriptionGroup, sortBy, sortOrder string) {
	ascending := sortOrder != "desc"

	sort.Slice(groups, func(i, j int) bool {
		var less bool

		switch sortBy {
		case "id":
			less = groups[i].ID < groups[j].ID
		case "reference_name":
			less = strings.ToLower(groups[i].Attributes.ReferenceName) < strings.ToLower(groups[j].Attributes.ReferenceName)
		default:
			less = strings.ToLower(groups[i].Attributes.ReferenceName) < strings.ToLower(groups[j].Attributes.ReferenceName)
		}

		if ascending {
			return less
		}
		return !less
	})
}

// SubscriptionFilters represents the filtering configuration for subscriptions.
type SubscriptionFilters struct {
	NamePattern      string
	ProductIDPattern string
	State            string
	Period           string
}

// FilterSubscriptions applies filters to a list of subscriptions.
func FilterSubscriptions(subscriptions []models.Subscription, filters SubscriptionFilters) ([]models.Subscription, error) {
	if filters.NamePattern != "" {
		if _, err := regexp.Compile(filters.NamePattern); err != nil {
			return nil, fmt.Errorf("invalid name_pattern %q: %w", filters.NamePattern, err)
		}
	}
	if filters.ProductIDPattern != "" {
		if _, err := regexp.Compile(filters.ProductIDPattern); err != nil {
			return nil, fmt.Errorf("invalid product_id_pattern %q: %w", filters.ProductIDPattern, err)
		}
	}

	filtered := make([]models.Subscription, 0, len(subscriptions))
	for _, subscription := range subscriptions {
		if shouldIncludeSubscription(subscription, filters) {
			filtered = append(filtered, subscription)
		}
	}

	return filtered, nil
}

// shouldIncludeSubscription determines whether one subscription passes filters.
func shouldIncludeSubscription(subscription models.Subscription, filters SubscriptionFilters) bool {
	if filters.NamePattern != "" {
		matched, err := regexp.MatchString(filters.NamePattern, subscription.Attributes.Name)
		if err != nil || !matched {
			return false
		}
	}

	if filters.ProductIDPattern != "" {
		matched, err := regexp.MatchString(filters.ProductIDPattern, subscription.Attributes.ProductID)
		if err != nil || !matched {
			return false
		}
	}

	// State and period are exact matches on Apple's enums, not patterns. A
	// subscription Apple reported without the attribute cannot match a filter
	// that asks for one.
	if filters.State != "" {
		if subscription.Attributes.State == nil || string(*subscription.Attributes.State) != filters.State {
			return false
		}
	}

	if filters.Period != "" {
		if subscription.Attributes.SubscriptionPeriod == nil || string(*subscription.Attributes.SubscriptionPeriod) != filters.Period {
			return false
		}
	}

	return true
}

// SortSubscriptions sorts subscriptions in place.
func SortSubscriptions(subscriptions []models.Subscription, sortBy, sortOrder string) {
	ascending := sortOrder != "desc"

	sort.Slice(subscriptions, func(i, j int) bool {
		var less bool

		switch sortBy {
		case "name":
			less = strings.ToLower(subscriptions[i].Attributes.Name) < strings.ToLower(subscriptions[j].Attributes.Name)
		case "state":
			less = subscriptionStateOf(subscriptions[i]) < subscriptionStateOf(subscriptions[j])
		case "group_level":
			less = groupLevelOf(subscriptions[i]) < groupLevelOf(subscriptions[j])
		case "product_id":
			less = subscriptions[i].Attributes.ProductID < subscriptions[j].Attributes.ProductID
		default:
			less = subscriptions[i].Attributes.ProductID < subscriptions[j].Attributes.ProductID
		}

		if ascending {
			return less
		}
		return !less
	})
}

// subscriptionStateOf reads a state for sorting, treating a missing one as
// empty so it sorts consistently rather than panicking.
func subscriptionStateOf(subscription models.Subscription) string {
	if subscription.Attributes.State == nil {
		return ""
	}
	return string(*subscription.Attributes.State)
}

// groupLevelOf reads a group level for sorting. Apple assigns 1 when none was
// sent, so an absent level sorts as the highest service level.
func groupLevelOf(subscription models.Subscription) int {
	if subscription.Attributes.GroupLevel == nil {
		return 1
	}
	return *subscription.Attributes.GroupLevel
}

// SubscriptionPricePointFilters represents the in-memory filtering applied to
// price points after Apple has narrowed them by territory.
type SubscriptionPricePointFilters struct {
	CustomerPrice string
}

// FilterSubscriptionPricePoints applies filters to a list of price points.
//
// The territory filter is deliberately absent: it is applied server-side,
// because the unfiltered catalogue spans every territory the App Store sells in.
func FilterSubscriptionPricePoints(points []models.SubscriptionPricePoint, filters SubscriptionPricePointFilters) []models.SubscriptionPricePoint {
	if filters.CustomerPrice == "" {
		return points
	}

	filtered := make([]models.SubscriptionPricePoint, 0, len(points))
	for _, point := range points {
		if samePrice(filters.CustomerPrice, point.Attributes.CustomerPrice) {
			filtered = append(filtered, point)
		}
	}

	return filtered
}

// PricePointIDsByTerritory indexes price points by the territory they price.
//
// This is what makes an equalization read usable from a for_each: a map from
// territory code to price point ID, so a price resource can look its own
// storefront up instead of filtering the nested list. A point Apple returns
// without a territory linkage is skipped rather than keyed under the empty
// string -- an unidentifiable point is not addressable as anything.
//
// Apple returns one point per territory here, so a duplicate key should not
// occur; if one does, the first is kept, because the alternative is a map whose
// contents depend on response order.
func PricePointIDsByTerritory(points []models.SubscriptionPricePoint) map[string]string {
	ids := make(map[string]string, len(points))

	for _, point := range points {
		if point.Relationships == nil || point.Relationships.Territory == nil {
			continue
		}

		territory := point.Relationships.Territory.Data.ID
		if territory == "" {
			continue
		}
		if _, seen := ids[territory]; seen {
			continue
		}

		ids[territory] = point.ID
	}

	return ids
}

// introductoryOfferPricePointProblem reports what is wrong with an offer's price
// point for its mode, or "" when nothing is.
//
// A free trial charges nothing and so references no price point; the two paid
// modes are a reduced price, and a price is always a price point. Apple refuses
// both mistakes, but at apply time and without naming the mode.
func introductoryOfferPricePointProblem(mode string, hasPricePoint bool) string {
	switch models.SubscriptionOfferMode(mode) {
	case models.SubscriptionOfferModeFreeTrial:
		if hasPricePoint {
			return "A FREE_TRIAL offer charges nothing, so it takes no price_point_id. Remove price_point_id, " +
				"or use PAY_AS_YOU_GO or PAY_UP_FRONT for a reduced price."
		}
	case models.SubscriptionOfferModePayAsYouGo, models.SubscriptionOfferModePayUpFront:
		if !hasPricePoint {
			return fmt.Sprintf("A %s offer is a reduced price, and a price is always a price point. Set "+
				"price_point_id to a point from the apple_subscription_price_points data source for this "+
				"subscription and territory, or use FREE_TRIAL.", mode)
		}
	}
	return ""
}

// offerTerritory reads an offer's territory, or "" when Apple did not populate it.
func offerTerritory(offer models.SubscriptionIntroductoryOffer) string {
	if offer.Relationships == nil {
		return ""
	}
	return territoryID(offer.Relationships.Territory).ValueString()
}

// offerPricePoint reads an offer's price point, or "" for a free trial.
func offerPricePoint(offer models.SubscriptionIntroductoryOffer) string {
	if offer.Relationships == nil || offer.Relationships.SubscriptionPricePoint == nil {
		return ""
	}
	return offer.Relationships.SubscriptionPricePoint.Data.ID
}

// introductoryOfferMatches reports whether Apple's offer is the one a schedule
// entry describes.
//
// Everything Apple refuses to change in place has to agree. start_date and
// target_subscription_plan_type take part only when configured, because Apple
// may report a value for either on an offer that never named one. end_date is
// left out: it is the one attribute an existing offer can change, so a
// different end date is an update to this offer rather than another offer.
func introductoryOfferMatches(entry introductoryOfferValues, offer models.SubscriptionIntroductoryOffer) bool {
	attributes := offer.Attributes

	if entry.TerritoryID.ValueString() != offerTerritory(offer) {
		return false
	}
	if attributes.OfferMode == nil || entry.OfferMode.ValueString() != string(*attributes.OfferMode) {
		return false
	}
	if attributes.Duration == nil || entry.Duration.ValueString() != string(*attributes.Duration) {
		return false
	}
	if attributes.NumberOfPeriods == nil || entry.NumberOfPeriods.ValueInt64() != int64(*attributes.NumberOfPeriods) {
		return false
	}
	if entry.PricePointID.ValueString() != offerPricePoint(offer) {
		return false
	}
	if !entry.StartDate.IsNull() && entry.StartDate.ValueString() != stringOrNull(attributes.StartDate).ValueString() {
		return false
	}
	if !entry.TargetSubscriptionPlanType.IsNull() {
		if attributes.TargetSubscriptionPlanType == nil ||
			entry.TargetSubscriptionPlanType.ValueString() != string(*attributes.TargetSubscriptionPlanType) {
			return false
		}
	}
	return true
}

// constrainedFirst orders entries so that those naming a start_date or plan type
// are matched before those that leave them unset.
//
// An unset start_date matches an offer with any start date, so an entry without
// one, matched first, can claim the offer a dated entry in the same territory
// describes, leaving the dated entry to be created again and its offer removed.
// A start_date outweighs a plan type: it pins one offer in a territory, where a
// plan type can fit several.
func constrainedFirst(entries []introductoryOfferValues) []introductoryOfferValues {
	constraints := func(entry introductoryOfferValues) int {
		n := 0
		if !entry.StartDate.IsNull() {
			n += 2
		}
		if !entry.TargetSubscriptionPlanType.IsNull() {
			n++
		}
		return n
	}

	ordered := append([]introductoryOfferValues(nil), entries...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return constraints(ordered[i]) > constraints(ordered[j])
	})
	return ordered
}

// matchIntroductoryOffer finds the unclaimed offer an entry describes, or -1.
//
// An entry with no start_date can fit several offers in a territory. It takes
// the earliest: Apple dates such an offer the day it was created, so any other
// that fits is one scheduled behind it, and Apple's listing order says nothing.
func matchIntroductoryOffer(entry introductoryOfferValues, offers []models.SubscriptionIntroductoryOffer, claimed []bool) int {
	matched := -1
	for i, offer := range offers {
		if claimed[i] || !introductoryOfferMatches(entry, offer) {
			continue
		}
		if matched < 0 ||
			stringOrNull(offer.Attributes.StartDate).ValueString() < stringOrNull(offers[matched].Attributes.StartDate).ValueString() {
			matched = i
		}
	}
	return matched
}

// keptIntroductoryOffer is a schedule entry Apple already holds.
type keptIntroductoryOffer struct {
	ID             string
	Entry          introductoryOfferValues
	EndDateChanged bool
}

// introductoryOfferPlan is what a schedule write has to do.
type introductoryOfferPlan struct {
	Keep   []keptIntroductoryOffer
	Remove []string
	Create []introductoryOfferValues
}

// planIntroductoryOffers matches planned entries against the offers Apple
// holds, one for one.
//
// Each existing offer can satisfy at most one entry, so two identical entries
// need two offers. An existing offer no entry claims is removed; an entry no
// offer satisfies is created.
//
// managedEndDates names the offers whose end date state already held. An entry
// with no end_date clears an offer's end date only when it is one of those:
// Read does not adopt an end date the configuration never set, so one set in
// App Store Connect is invisible to the plan, and clearing it on an unrelated
// write would change something the plan never showed.
func planIntroductoryOffers(planned []introductoryOfferValues, existing []models.SubscriptionIntroductoryOffer, managedEndDates map[string]bool) introductoryOfferPlan {
	var plan introductoryOfferPlan
	claimed := make([]bool, len(existing))

	for _, entry := range constrainedFirst(planned) {
		matched := matchIntroductoryOffer(entry, existing, claimed)
		if matched < 0 {
			plan.Create = append(plan.Create, entry)
			continue
		}

		claimed[matched] = true
		offer := existing[matched]
		changed := entry.EndDate.ValueString() != stringOrNull(offer.Attributes.EndDate).ValueString()
		if entry.EndDate.IsNull() && !managedEndDates[offer.ID] {
			changed = false
		}
		plan.Keep = append(plan.Keep, keptIntroductoryOffer{
			ID:             offer.ID,
			Entry:          entry,
			EndDateChanged: changed,
		})
	}

	for i, offer := range existing {
		if !claimed[i] {
			plan.Remove = append(plan.Remove, offer.ID)
		}
	}

	return plan
}

// managedEndDateOffers names the existing offers whose end date the prior
// state held, which are the only ones a write may clear.
func managedEndDateOffers(prior []introductoryOfferValues, existing []models.SubscriptionIntroductoryOffer) map[string]bool {
	managed := map[string]bool{}
	for _, kept := range planIntroductoryOffers(prior, existing, nil).Keep {
		if !kept.Entry.EndDate.IsNull() {
			managed[kept.ID] = true
		}
	}
	return managed
}

// pendingEndDates returns the planned entries with Apple's end date restored
// on each one whose clear has not happened yet: an entry with no end_date,
// matched to an offer whose end date prior state held, that Apple still
// reports with one. Reconciling against the result records those dates rather
// than the null the plan asked for.
func pendingEndDates(planned, prior []introductoryOfferValues, offers []models.SubscriptionIntroductoryOffer) []introductoryOfferValues {
	endDates := make(map[string]*string, len(offers))
	for _, offer := range offers {
		endDates[offer.ID] = offer.Attributes.EndDate
	}

	changes := planIntroductoryOffers(planned, offers, managedEndDateOffers(prior, offers))
	entries := make([]introductoryOfferValues, 0, len(planned))
	for _, kept := range changes.Keep {
		entry := kept.Entry
		if kept.EndDateChanged && entry.EndDate.IsNull() {
			entry.EndDate = stringOrNull(endDates[kept.ID])
		}
		entries = append(entries, entry)
	}
	return append(entries, changes.Create...)
}

// introductoryOfferEntryFromAPI records an offer with Apple's own values, as an
// import does. A free trial's price point is null rather than "".
func introductoryOfferEntryFromAPI(offer models.SubscriptionIntroductoryOffer) introductoryOfferValues {
	attributes := offer.Attributes

	entry := introductoryOfferValues{
		TerritoryID:                types.StringNull(),
		OfferMode:                  types.StringNull(),
		Duration:                   types.StringNull(),
		NumberOfPeriods:            types.Int64Null(),
		PricePointID:               types.StringNull(),
		StartDate:                  stringOrNull(attributes.StartDate),
		EndDate:                    stringOrNull(attributes.EndDate),
		TargetSubscriptionPlanType: types.StringNull(),
	}
	if territory := offerTerritory(offer); territory != "" {
		entry.TerritoryID = types.StringValue(territory)
	}
	if point := offerPricePoint(offer); point != "" {
		entry.PricePointID = types.StringValue(point)
	}
	if attributes.OfferMode != nil {
		entry.OfferMode = types.StringValue(string(*attributes.OfferMode))
	}
	if attributes.Duration != nil {
		entry.Duration = types.StringValue(string(*attributes.Duration))
	}
	if attributes.NumberOfPeriods != nil {
		entry.NumberOfPeriods = types.Int64Value(int64(*attributes.NumberOfPeriods))
	}
	if attributes.TargetSubscriptionPlanType != nil {
		entry.TargetSubscriptionPlanType = types.StringValue(string(*attributes.TargetSubscriptionPlanType))
	}
	return entry
}

// reconcileIntroductoryOffers matches Apple's offers against what state holds.
//
// An entry state already knows about is kept as configured, the way
// reconcileSchedulePrices keeps a price, except that a configured end_date is
// refreshed: it is the one attribute that can change in place, so a date
// changed in App Store Connect shows as drift. An offer Apple reports that state
// does not know about is added with Apple's values, so an offer created by hand
// surfaces rather than disappearing.
func reconcileIntroductoryOffers(state []introductoryOfferValues, reported []models.SubscriptionIntroductoryOffer) []introductoryOfferValues {
	claimed := make([]bool, len(reported))
	reconciled := make([]introductoryOfferValues, 0, len(reported))

	for _, entry := range constrainedFirst(state) {
		matched := matchIntroductoryOffer(entry, reported, claimed)
		if matched < 0 {
			continue
		}
		claimed[matched] = true
		if !entry.EndDate.IsNull() {
			entry.EndDate = stringOrNull(reported[matched].Attributes.EndDate)
		}
		reconciled = append(reconciled, entry)
	}

	for i, offer := range reported {
		if !claimed[i] {
			reconciled = append(reconciled, introductoryOfferEntryFromAPI(offer))
		}
	}

	return reconciled
}

// introductoryOfferInput converts an offer's values to the client's input.
func introductoryOfferInput(entry introductoryOfferValues) apple.SubscriptionIntroductoryOfferInput {
	input := apple.SubscriptionIntroductoryOfferInput{
		TerritoryID:     entry.TerritoryID.ValueString(),
		OfferMode:       models.SubscriptionOfferMode(entry.OfferMode.ValueString()),
		Duration:        models.SubscriptionOfferDuration(entry.Duration.ValueString()),
		NumberOfPeriods: int(entry.NumberOfPeriods.ValueInt64()),
		PricePointID:    entry.PricePointID.ValueString(),
		StartDate:       stringOrNil(entry.StartDate),
		EndDate:         stringOrNil(entry.EndDate),
	}
	if planType := stringOrNil(entry.TargetSubscriptionPlanType); planType != nil {
		t := models.SubscriptionPlanType(*planType)
		input.TargetPlanType = &t
	}
	return input
}

// priceChangeLeadDays is how far ahead an undated price change is scheduled.
//
// A POST /v1/subscriptionPrices with no startDate is an initial price, which
// Apple refuses once the subscription is approved ("Initial price cannot be
// created again after subscription is approved"), so a change always needs a
// date. Apple's help gives one to two days in advance as the soonest a change
// can take effect, depending on the time zone; three days clears that
// everywhere.
const priceChangeLeadDays = 3

// subscriptionDateLayout is Apple's plain-date form for price start dates.
const subscriptionDateLayout = "2006-01-02"

// initialPriceStates are the subscription states in which Apple accepts the
// replace-all PATCH /v1/subscriptions/{id}. It reads undated prices there as
// the initial price, which it takes only before the subscription is approved.
var initialPriceStates = map[models.SubscriptionState]bool{
	models.SubscriptionStateMissingMetadata:       true,
	models.SubscriptionStateReadyToSubmit:         true,
	models.SubscriptionStateDeveloperActionNeeded: true,
}

// reviewPriceStates are the states in which Apple refuses any price write.
var reviewPriceStates = map[models.SubscriptionState]bool{
	models.SubscriptionStateWaitingForReview:      true,
	models.SubscriptionStateInReview:              true,
	models.SubscriptionStatePendingBinaryApproval: true,
}

// pricePointOf returns the price point a reported price references, or "".
func pricePointOf(price models.SubscriptionPrice) string {
	if price.Relationships == nil || price.Relationships.SubscriptionPricePoint == nil {
		return ""
	}
	return price.Relationships.SubscriptionPricePoint.Data.ID
}

// priceTerritoryOf returns the territory of a reported price, or "".
func priceTerritoryOf(price models.SubscriptionPrice) string {
	if price.Relationships == nil || price.Relationships.Territory == nil {
		return ""
	}
	return price.Relationships.Territory.Data.ID
}

// startsLater reports whether start date a is later than b. A null start date
// is a price in effect since before any dated one, so it is never later.
func startsLater(a, b *string) bool {
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	return *a > *b
}

// effectivePrices reduces Apple's price history to the price that applies in
// each territory.
//
// Apple lists ended and preserved records beside the current price: a change
// on an approved subscription leaves the old price in the collection, and a
// change that preserves the current price for existing subscribers is
// reported as a separate preserved record. The price that applies is the
// latest-starting record that is not preserved, a scheduled change included.
// The result is keyed by territory; a record Apple reports with no territory is
// keyed by its price point, so it is still adopted rather than lost.
func effectivePrices(reported []models.SubscriptionPrice) map[string]models.SubscriptionPrice {
	effective := make(map[string]models.SubscriptionPrice, len(reported))
	for _, price := range reported {
		point := pricePointOf(price)
		if point == "" || (price.Attributes.Preserved != nil && *price.Attributes.Preserved) {
			continue
		}

		key := priceTerritoryOf(price)
		if key == "" {
			key = point
		}
		if current, ok := effective[key]; !ok || startsLater(price.Attributes.StartDate, current.Attributes.StartDate) {
			effective[key] = price
		}
	}
	return effective
}

// reconcileSchedulePrices matches Apple's prices against what state holds.
//
// A price state already knows about is kept exactly as configured. Apple
// reports the territory of every price whether or not one was sent, and reports
// planType on prices that never named one, so adopting what it returns would
// show as a permanent diff against a configuration that set neither -- the same
// reason territory_id had to become Optional+Computed on
// apple_subscription_price, solved here by not refreshing rather than by
// widening the attribute, because a computed attribute inside a set makes the
// element unknown at plan time.
//
// Only the price in effect in each territory is adopted (effectivePrices), so
// the history Apple lists beside it never reads as prices of their own. A state
// price is dropped when Apple no longer reports it, or when another price has
// superseded it in its territory and state does not hold that one -- a price
// changed in App Store Connect. The price adopted in its place takes the form of
// the one it replaced: an unset start_date stays unset, preserve_current_price
// keeps its value, and an UPFRONT plan stays unset unless the replaced price
// said UPFRONT. Apple reports UPFRONT on the ordinary price, so adopting it
// literally would plan an update forever against a configuration that leaves
// plan_type out. Two prices of one territory that state both holds (a price and
// a scheduled change, configured before approval) are both kept.
//
// A price in a territory no state price names is adopted only when
// adoptUnnamed is set: on import, and before approval, when a write replaces
// the whole set and would remove it. After approval a write leaves such a
// price alone, since a live price cannot be withdrawn, so adopting it planned
// its removal on every run -- a territory taken off the subscription's
// availability keeps its last price at Apple, and no configuration could clear
// the diff.
//
// Matching is by price point, which is also what makes two prices sharing a
// price point indistinguishable here. They would differ only by start date, and
// scheduling the same price twice is not a thing a configuration does.
func reconcileSchedulePrices(state []subscriptionSchedulePriceModel, reported []models.SubscriptionPrice, adoptUnnamed bool) []subscriptionSchedulePriceModel {
	pointTerritory := make(map[string]string, len(reported))
	for _, price := range reported {
		if point := pricePointOf(price); point != "" {
			pointTerritory[point] = priceTerritoryOf(price)
		}
	}

	effective := effectivePrices(reported)
	effectivePoints := make(map[string]bool, len(effective))
	for _, price := range effective {
		effectivePoints[pricePointOf(price)] = true
	}

	statePoints := make(map[string]bool, len(state))
	stateTerritories := make(map[string]bool, len(state))
	for _, price := range state {
		point := price.PricePointID.ValueString()
		statePoints[point] = true
		if !price.TerritoryID.IsNull() && !price.TerritoryID.IsUnknown() {
			stateTerritories[price.TerritoryID.ValueString()] = true
		} else if territory := pointTerritory[point]; territory != "" {
			stateTerritories[territory] = true
		}
	}

	reconciled := make([]subscriptionSchedulePriceModel, 0, len(effective))
	replaced := make(map[string]subscriptionSchedulePriceModel)
	for _, price := range state {
		point := price.PricePointID.ValueString()
		territory, known := pointTerritory[point]
		if !price.TerritoryID.IsNull() && !price.TerritoryID.IsUnknown() {
			territory = price.TerritoryID.ValueString()
		}

		if !known {
			if territory != "" {
				replaced[territory] = price
			}
			continue
		}

		if !effectivePoints[point] && territory != "" {
			if current, ok := effective[territory]; ok && !statePoints[pricePointOf(current)] {
				replaced[territory] = price
				continue
			}
		}

		reconciled = append(reconciled, price)
	}

	for _, price := range effective {
		point := pricePointOf(price)
		if statePoints[point] {
			continue
		}
		prior, hasPrior := replaced[priceTerritoryOf(price)]
		if !adoptUnnamed && !hasPrior && !stateTerritories[priceTerritoryOf(price)] {
			continue
		}

		adopted := subscriptionSchedulePriceModel{
			PricePointID: types.StringValue(point),
			StartDate:    stringOrNull(price.Attributes.StartDate),
			// preserveCurrentPrice is an instruction on a price change, not a
			// property of a price: Apple never reports it back. Leave it null
			// unless the price this one replaced held a value.
			PreserveCurrentPrice: types.BoolNull(),
			PlanType:             types.StringNull(),
		}
		if price.Relationships != nil {
			adopted.TerritoryID = territoryID(price.Relationships.Territory)
		} else {
			adopted.TerritoryID = types.StringNull()
		}

		if hasPrior {
			if prior.StartDate.IsNull() {
				adopted.StartDate = types.StringNull()
			}
			if prior.TerritoryID.IsNull() {
				adopted.TerritoryID = types.StringNull()
			}
			adopted.PreserveCurrentPrice = prior.PreserveCurrentPrice
		}

		if planType := price.Attributes.PlanType; planType != nil {
			upfront := *planType == models.SubscriptionPlanTypeUpfront
			if !upfront || (hasPrior && prior.PlanType.ValueString() == string(models.SubscriptionPlanTypeUpfront)) {
				adopted.PlanType = types.StringValue(string(*planType))
			}
		}

		reconciled = append(reconciled, adopted)
	}

	return reconciled
}

// priceChanges is what a write to an approved subscription sends: Apple keeps
// the price history, so a change is a new dated record per territory rather
// than a replacement of the set.
type priceChanges struct {
	// Deletions are the IDs of scheduled changes the plan no longer wants.
	// Apple deletes a price change that has not taken effect yet.
	Deletions []string
	// Creations are one dated price change per territory whose price differs
	// from the one in effect.
	Creations []apple.SubscriptionManualPrice
	// NoTerritory are planned price points with no territory_id whose
	// territory Apple's prices do not reveal either, so there is nowhere to
	// post them.
	NoTerritory []string
	// Unmanaged are territories with a price the plan does not name. A live
	// price cannot be withdrawn, so they are left alone.
	Unmanaged []string
}

// planPriceChanges decides what an approved subscription's prices need.
//
// For each territory the plan names, a scheduled change the plan does not
// want is deleted, and a planned price that is neither in effect nor already
// scheduled is created. An undated planned price is scheduled
// priceChangeLeadDays after today (UTC), since Apple refuses an undated change.
// A territory the plan does not name is reported, not touched.
func planPriceChanges(planned []subscriptionSchedulePriceModel, reported []models.SubscriptionPrice, now time.Time) priceChanges {
	today := now.UTC().Format(subscriptionDateLayout)
	defaultStart := now.UTC().AddDate(0, 0, priceChangeLeadDays).Format(subscriptionDateLayout)

	type territoryPrices struct {
		inForce *models.SubscriptionPrice
		pending []models.SubscriptionPrice
	}

	pointTerritory := make(map[string]string, len(reported))
	byTerritory := make(map[string]*territoryPrices)
	for _, price := range reported {
		point, territory := pricePointOf(price), priceTerritoryOf(price)
		if point == "" || territory == "" {
			continue
		}
		pointTerritory[point] = territory
		if price.Attributes.Preserved != nil && *price.Attributes.Preserved {
			continue
		}

		prices := byTerritory[territory]
		if prices == nil {
			prices = &territoryPrices{}
			byTerritory[territory] = prices
		}

		start := price.Attributes.StartDate
		switch {
		case start != nil && *start > today:
			prices.pending = append(prices.pending, price)
		case prices.inForce == nil || startsLater(start, prices.inForce.Attributes.StartDate):
			p := price
			prices.inForce = &p
		}
	}

	var changes priceChanges
	plannedByTerritory := make(map[string][]subscriptionSchedulePriceModel)
	for _, price := range planned {
		point := price.PricePointID.ValueString()
		territory := price.TerritoryID.ValueString()
		if price.TerritoryID.IsNull() || price.TerritoryID.IsUnknown() {
			territory = pointTerritory[point]
		}
		if territory == "" {
			changes.NoTerritory = append(changes.NoTerritory, point)
			continue
		}
		plannedByTerritory[territory] = append(plannedByTerritory[territory], price)
	}

	territories := make([]string, 0, len(plannedByTerritory))
	for territory := range plannedByTerritory {
		territories = append(territories, territory)
	}
	sort.Strings(territories)

	for _, territory := range territories {
		prices := plannedByTerritory[territory]
		wanted := make(map[string]bool, len(prices))
		for _, price := range prices {
			wanted[price.PricePointID.ValueString()] = true
		}

		current := byTerritory[territory]
		scheduled := make(map[string]bool)
		if current != nil {
			for _, pending := range current.pending {
				if point := pricePointOf(pending); wanted[point] {
					scheduled[point] = true
				} else {
					changes.Deletions = append(changes.Deletions, pending.ID)
				}
			}
		}

		for _, price := range prices {
			point := price.PricePointID.ValueString()
			if scheduled[point] {
				continue
			}
			if current != nil && current.inForce != nil && pricePointOf(*current.inForce) == point {
				continue
			}

			start := defaultStart
			if s := stringOrNil(price.StartDate); s != nil {
				start = *s
			}
			change := apple.SubscriptionManualPrice{
				PricePointID:         point,
				TerritoryID:          territory,
				StartDate:            &start,
				PreserveCurrentPrice: boolOrNil(price.PreserveCurrentPrice),
			}
			if planType := stringOrNil(price.PlanType); planType != nil {
				t := models.SubscriptionPlanType(*planType)
				change.PlanType = &t
			}
			changes.Creations = append(changes.Creations, change)
		}
	}

	for territory := range byTerritory {
		if _, ok := plannedByTerritory[territory]; !ok {
			changes.Unmanaged = append(changes.Unmanaged, territory)
		}
	}
	sort.Strings(changes.Unmanaged)
	sort.Strings(changes.NoTerritory)

	return changes
}

// planScheduledPrices decides the dated prices of a subscription that is not
// yet approved.
//
// Before approval the prices go out in one PATCH, which Apple reads as the
// initial price, and it refuses that PATCH when any price in it carries a
// start date. A dated price is accepted only as its own
// POST /v1/subscriptionPrices once an initial price exists (checked against
// the live API, 2026-11-30). So the PATCH carries the undated prices and this
// decides the rest from what Apple lists afterwards: a scheduled price the
// plan does not name is deleted, and a planned dated price not already
// scheduled is created with its own start date. A price is matched on its
// territory, price point and start date, so moving a date replaces it.
func planScheduledPrices(dated []subscriptionSchedulePriceModel, reported []models.SubscriptionPrice, now time.Time) priceChanges {
	today := now.UTC().Format(subscriptionDateLayout)
	key := func(territory, point, start string) string { return territory + "|" + point + "|" + start }

	pointTerritory := make(map[string]string, len(reported))
	for _, price := range reported {
		if point, territory := pricePointOf(price), priceTerritoryOf(price); point != "" && territory != "" {
			pointTerritory[point] = territory
		}
	}

	var changes priceChanges
	wanted := make(map[string]apple.SubscriptionManualPrice, len(dated))
	order := make([]string, 0, len(dated))
	for _, price := range dated {
		point := price.PricePointID.ValueString()
		territory := price.TerritoryID.ValueString()
		if price.TerritoryID.IsNull() || price.TerritoryID.IsUnknown() {
			territory = pointTerritory[point]
		}
		if territory == "" {
			changes.NoTerritory = append(changes.NoTerritory, point)
			continue
		}
		start := price.StartDate.ValueString()
		change := apple.SubscriptionManualPrice{
			PricePointID:         point,
			TerritoryID:          territory,
			StartDate:            &start,
			PreserveCurrentPrice: boolOrNil(price.PreserveCurrentPrice),
		}
		if planType := stringOrNil(price.PlanType); planType != nil {
			t := models.SubscriptionPlanType(*planType)
			change.PlanType = &t
		}
		k := key(territory, point, start)
		if _, seen := wanted[k]; !seen {
			order = append(order, k)
		}
		wanted[k] = change
	}

	scheduled := make(map[string]bool)
	for _, price := range reported {
		start := price.Attributes.StartDate
		if start == nil || *start <= today {
			continue
		}
		if price.Attributes.Preserved != nil && *price.Attributes.Preserved {
			continue
		}
		k := key(priceTerritoryOf(price), pricePointOf(price), *start)
		if _, ok := wanted[k]; ok {
			scheduled[k] = true
		} else {
			changes.Deletions = append(changes.Deletions, price.ID)
		}
	}

	sort.Strings(order)
	for _, k := range order {
		if !scheduled[k] {
			changes.Creations = append(changes.Creations, wanted[k])
		}
	}
	sort.Strings(changes.NoTerritory)

	return changes
}

// samePrice reports whether a configured customer price names the same amount
// as one Apple reports.
//
// The comparison is numeric, because Apple's formatting is not fixed: it
// reports the free price point as "0.0" and trims trailing zeros elsewhere
// ("0.5", not "0.50"), so an exact string match left customer_price = "0"
// matching nothing. Both sides are parsed as exact decimals rather than
// floats, so 9.99 never equals 9.9. A value that does not parse falls back to
// string equality; the validator keeps a configured one from getting there.
func samePrice(configured, reported string) bool {
	a, okA := new(big.Rat).SetString(configured)
	b, okB := new(big.Rat).SetString(reported)
	if !okA || !okB {
		return configured == reported
	}

	return a.Cmp(b) == 0
}

// IntroductoryOfferFilters represents the in-memory filters for the
// introductory offer listing. Territories are not here: they are sent to
// Apple as filter[territory].
type IntroductoryOfferFilters struct {
	OfferMode string
}

// FilterIntroductoryOffers applies the in-memory filters. offer_mode is an
// exact match on Apple's enum, and an offer Apple reported without one cannot
// match a filter that asks for one.
func FilterIntroductoryOffers(offers []models.SubscriptionIntroductoryOffer, filters IntroductoryOfferFilters) []models.SubscriptionIntroductoryOffer {
	filtered := make([]models.SubscriptionIntroductoryOffer, 0, len(offers))
	for _, offer := range offers {
		if filters.OfferMode != "" {
			if offer.Attributes.OfferMode == nil || string(*offer.Attributes.OfferMode) != filters.OfferMode {
				continue
			}
		}
		filtered = append(filtered, offer)
	}
	return filtered
}

// SortIntroductoryOffers sorts offers in place. Every key falls back to
// territory then start date, so offers that tie on the key keep a stable,
// meaningful order rather than Apple's listing order, which means nothing.
// A missing value sorts as "" (or 0), first in ascending order.
func SortIntroductoryOffers(offers []models.SubscriptionIntroductoryOffer, sortBy, sortOrder string) {
	ascending := sortOrder != "desc"
	key := func(offer models.SubscriptionIntroductoryOffer) string {
		switch sortBy {
		case "start_date":
			return stringOf(offer.Attributes.StartDate)
		case "end_date":
			return stringOf(offer.Attributes.EndDate)
		case "offer_mode":
			if offer.Attributes.OfferMode == nil {
				return ""
			}
			return string(*offer.Attributes.OfferMode)
		default:
			return offerTerritory(offer)
		}
	}
	tiebreak := func(offer models.SubscriptionIntroductoryOffer) string {
		return offerTerritory(offer) + "\x00" + stringOf(offer.Attributes.StartDate) + "\x00" + offer.ID
	}

	sort.SliceStable(offers, func(i, j int) bool {
		ki, kj := key(offers[i]), key(offers[j])
		if ki == kj {
			ki, kj = tiebreak(offers[i]), tiebreak(offers[j])
		}
		if ascending {
			return ki < kj
		}
		return ki > kj
	})
}

// stringOf reads an optional string, treating a missing one as "".
func stringOf(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// PromotionalOfferFilters represents the in-memory filtering applied to
// promotional offers after Apple has narrowed them by territory.
type PromotionalOfferFilters struct {
	NamePattern string
	OfferCode   string
	OfferMode   string
}

// FilterPromotionalOffers applies filters to a list of promotional offers.
// name_pattern is a regular expression, matched as a substring unless
// anchored; offer_code and offer_mode match exactly.
func FilterPromotionalOffers(offers []models.SubscriptionPromotionalOffer, filters PromotionalOfferFilters) ([]models.SubscriptionPromotionalOffer, error) {
	var namePattern *regexp.Regexp
	if filters.NamePattern != "" {
		compiled, err := regexp.Compile(filters.NamePattern)
		if err != nil {
			return nil, fmt.Errorf("invalid name_pattern %q: %w", filters.NamePattern, err)
		}
		namePattern = compiled
	}

	filtered := make([]models.SubscriptionPromotionalOffer, 0, len(offers))
	for _, offer := range offers {
		attributes := offer.Attributes
		if namePattern != nil && !namePattern.MatchString(stringOf(attributes.Name)) {
			continue
		}
		if filters.OfferCode != "" && stringOf(attributes.OfferCode) != filters.OfferCode {
			continue
		}
		if filters.OfferMode != "" && (attributes.OfferMode == nil || string(*attributes.OfferMode) != filters.OfferMode) {
			continue
		}
		filtered = append(filtered, offer)
	}

	return filtered, nil
}

// SortPromotionalOffers sorts offers in place, by name unless told otherwise.
// Ties fall back to the offer code, which Apple keeps unique per subscription,
// then the ID, so the order never depends on Apple's listing order.
func SortPromotionalOffers(offers []models.SubscriptionPromotionalOffer, sortBy, sortOrder string) {
	ascending := sortOrder != "desc"
	key := func(offer models.SubscriptionPromotionalOffer) string {
		switch sortBy {
		case "offer_code":
			return stringOf(offer.Attributes.OfferCode)
		case "offer_mode":
			if offer.Attributes.OfferMode == nil {
				return ""
			}
			return string(*offer.Attributes.OfferMode)
		default:
			return strings.ToLower(stringOf(offer.Attributes.Name))
		}
	}
	tiebreak := func(offer models.SubscriptionPromotionalOffer) string {
		return stringOf(offer.Attributes.OfferCode) + "\x00" + offer.ID
	}

	sort.SliceStable(offers, func(i, j int) bool {
		ki, kj := key(offers[i]), key(offers[j])
		if ki == kj {
			ki, kj = tiebreak(offers[i]), tiebreak(offers[j])
		}
		if ascending {
			return ki < kj
		}
		return ki > kj
	})
}

// promotionalOfferPriceTerritory reads a price's territory, or "".
func promotionalOfferPriceTerritory(price models.SubscriptionPromotionalOfferPrice) string {
	if price.Relationships == nil || price.Relationships.Territory == nil {
		return ""
	}
	return price.Relationships.Territory.Data.ID
}

// promotionalOfferPricePoint reads a price's price point, or "" for a free offer.
func promotionalOfferPricePoint(price models.SubscriptionPromotionalOfferPrice) string {
	if price.Relationships == nil || price.Relationships.SubscriptionPricePoint == nil {
		return ""
	}
	return price.Relationships.SubscriptionPricePoint.Data.ID
}

// promotionalOfferPricesFromAPI converts Apple's prices into the values state
// records, ordered by territory so a listing is stable. A free offer's price
// has no price point, which is recorded as null, matching a configuration that
// leaves it unset.
func promotionalOfferPricesFromAPI(prices []models.SubscriptionPromotionalOfferPrice) []promotionalOfferPriceValues {
	values := make([]promotionalOfferPriceValues, 0, len(prices))
	for _, price := range prices {
		value := promotionalOfferPriceValues{
			TerritoryID:  types.StringNull(),
			PricePointID: types.StringNull(),
		}
		if territory := promotionalOfferPriceTerritory(price); territory != "" {
			value.TerritoryID = types.StringValue(territory)
		}
		if point := promotionalOfferPricePoint(price); point != "" {
			value.PricePointID = types.StringValue(point)
		}
		values = append(values, value)
	}

	sort.SliceStable(values, func(i, j int) bool {
		if values[i].TerritoryID.ValueString() != values[j].TerritoryID.ValueString() {
			return values[i].TerritoryID.ValueString() < values[j].TerritoryID.ValueString()
		}
		return values[i].PricePointID.ValueString() < values[j].PricePointID.ValueString()
	})
	return values
}

// promotionalOfferPriceInputs converts planned prices for a write.
func promotionalOfferPriceInputs(prices []promotionalOfferPriceValues) []apple.SubscriptionPromotionalOfferPriceInput {
	inputs := make([]apple.SubscriptionPromotionalOfferPriceInput, 0, len(prices))
	for _, price := range prices {
		inputs = append(inputs, apple.SubscriptionPromotionalOfferPriceInput{
			TerritoryID:  price.TerritoryID.ValueString(),
			PricePointID: price.PricePointID.ValueString(),
		})
	}
	return inputs
}

// isPromotionalOfferImportComposite reports whether an import ID is the
// "<subscription_id>/<offer_code>" form rather than Apple's offer ID. A
// subscription ID is all digits; an offer ID is not known to be, and may
// contain a slash of its own, so the split is made only on a numeric prefix.
func isPromotionalOfferImportComposite(id string) (subscriptionID, offerCode string, ok bool) {
	subscriptionID, offerCode, found := strings.Cut(id, "/")
	if !found || subscriptionID == "" || offerCode == "" {
		return "", "", false
	}
	for _, r := range subscriptionID {
		if r < '0' || r > '9' {
			return "", "", false
		}
	}
	return subscriptionID, offerCode, true
}
