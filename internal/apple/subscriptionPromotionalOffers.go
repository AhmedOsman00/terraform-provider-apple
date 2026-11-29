// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package apple

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"
)

// GetSubscriptionPromotionalOffers retrieves the promotional offers of a
// subscription, optionally narrowed to offers priced in some territories.
//
// The prices are not included: Apple caps an include at 50 records, so an offer
// priced in every storefront would come back truncated. Read them through
// GetSubscriptionPromotionalOfferPrices.
func (c *Client) GetSubscriptionPromotionalOffers(subscriptionID string, territories []string) ([]models.SubscriptionPromotionalOffer, error) {
	params := url.Values{}
	if len(territories) > 0 {
		params.Set("filter[territory]", strings.Join(territories, ","))
	}

	return getAllPagesQuery[models.SubscriptionPromotionalOffer](
		c,
		fmt.Sprintf("/v1/subscriptions/%s/promotionalOffers", subscriptionID),
		defaultPageSize,
		params,
	)
}

// GetSubscriptionPromotionalOffer retrieves one promotional offer by its ID.
//
// include=subscription populates the parent linkage, which an import from a
// bare offer ID needs.
func (c *Client) GetSubscriptionPromotionalOffer(offerID string) (*models.SubscriptionPromotionalOffer, error) {
	params := url.Values{}
	params.Set("include", "subscription")

	req, err := http.NewRequest("GET", fmt.Sprintf("%s/v1/subscriptionPromotionalOffers/%s?%s", c.HostURL, offerID, params.Encode()), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, nil)
	if err != nil {
		return nil, err
	}

	response := models.Response[models.SubscriptionPromotionalOffer]{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

// GetSubscriptionPromotionalOfferPrices retrieves every price of a promotional
// offer, from the offer's own collection rather than an include, which is
// capped at 50.
//
// include is required for the result to be usable: without it Apple reports
// the territory and price point as links alone.
func (c *Client) GetSubscriptionPromotionalOfferPrices(offerID string) ([]models.SubscriptionPromotionalOfferPrice, error) {
	params := url.Values{}
	params.Set("include", "territory,subscriptionPricePoint")

	return getAllPagesQuery[models.SubscriptionPromotionalOfferPrice](
		c,
		fmt.Sprintf("/v1/subscriptionPromotionalOffers/%s/prices", offerID),
		defaultPageSize,
		params,
	)
}

// SubscriptionPromotionalOfferInput is the configurable part of a promotional
// offer, apart from its prices.
type SubscriptionPromotionalOfferInput struct {
	Name            string
	OfferCode       string
	OfferMode       models.SubscriptionOfferMode
	Duration        models.SubscriptionOfferDuration
	NumberOfPeriods int
	TargetPlanType  *models.SubscriptionPlanType
}

// SubscriptionPromotionalOfferPriceInput is one price to create: a territory,
// and the price point charged there, which a free offer leaves empty.
type SubscriptionPromotionalOfferPriceInput struct {
	TerritoryID  string
	PricePointID string
}

// inlinePromotionalOfferPrices turns new prices into the "included" members
// and the relationship linkage that names them, under placeholder IDs of the
// form "${price0}" that Apple replaces with real IDs on commit.
func inlinePromotionalOfferPrices(prices []SubscriptionPromotionalOfferPriceInput) ([]models.ResourceData, []models.SubscriptionPromotionalOfferPriceInlineCreate) {
	linkage := make([]models.ResourceData, 0, len(prices))
	included := make([]models.SubscriptionPromotionalOfferPriceInlineCreate, 0, len(prices))

	for i, price := range prices {
		placeholderID := fmt.Sprintf("${price%d}", i)

		relationships := models.SubscriptionPromotionalOfferPriceRelationships{}
		if price.TerritoryID != "" {
			relationships.Territory = &models.ResourceIdentifier{
				Data: models.ResourceData{Type: "territories", ID: price.TerritoryID},
			}
		}
		if price.PricePointID != "" {
			relationships.SubscriptionPricePoint = &models.ResourceIdentifier{
				Data: models.ResourceData{Type: "subscriptionPricePoints", ID: price.PricePointID},
			}
		}

		linkage = append(linkage, models.ResourceData{Type: "subscriptionPromotionalOfferPrices", ID: placeholderID})
		included = append(included, models.SubscriptionPromotionalOfferPriceInlineCreate{
			Type:          "subscriptionPromotionalOfferPrices",
			ID:            placeholderID,
			Relationships: relationships,
		})
	}

	return linkage, included
}

// CreateSubscriptionPromotionalOffer creates a promotional offer with its
// prices in one request. Apple requires at least the prices relationship, so
// an offer cannot be created first and priced afterwards.
func (c *Client) CreateSubscriptionPromotionalOffer(
	subscriptionID string,
	offer SubscriptionPromotionalOfferInput,
	prices []SubscriptionPromotionalOfferPriceInput,
	authToken *string,
) (*models.SubscriptionPromotionalOffer, error) {
	linkage, included := inlinePromotionalOfferPrices(prices)

	requestData := models.SubscriptionPromotionalOfferWriteRequest[models.SubscriptionPromotionalOfferCreateRequest]{
		Data: models.SubscriptionPromotionalOfferCreateRequest{
			Type: "subscriptionPromotionalOffers",
			Attributes: models.SubscriptionPromotionalOfferCreateAttributes{
				Name:                       offer.Name,
				OfferCode:                  offer.OfferCode,
				Duration:                   offer.Duration,
				OfferMode:                  offer.OfferMode,
				NumberOfPeriods:            offer.NumberOfPeriods,
				TargetSubscriptionPlanType: offer.TargetPlanType,
			},
			Relationships: models.SubscriptionPromotionalOfferCreateRelationships{
				Subscription: models.ResourceIdentifier{
					Data: models.ResourceData{Type: "subscriptions", ID: subscriptionID},
				},
				Prices: models.ResourceIdentifiers{Data: linkage},
			},
		},
		Included: included,
	}

	rb, err := json.Marshal(requestData)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/v1/subscriptionPromotionalOffers", c.HostURL), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, authToken)
	if err != nil {
		return nil, err
	}

	response := models.Response[models.SubscriptionPromotionalOffer]{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

// SetSubscriptionPromotionalOfferPrices replaces the prices of a promotional
// offer with the given set. A price left out is removed.
//
// The prices relationship is the whole of Apple's update request, so this is
// the only change a promotional offer accepts in place. Every price goes
// inline, kept ones included: Apple refuses a relationship that names an
// existing price by its ID with 409 "Missing a required include
// subscriptionPricePoint" (live API, 2026-11-29). Nothing is lost by it,
// because Apple derives a price's ID from the subscription, the offer code,
// the territory and the price point, so an unchanged price comes back under
// the ID it had.
func (c *Client) SetSubscriptionPromotionalOfferPrices(
	offerID string,
	prices []SubscriptionPromotionalOfferPriceInput,
	authToken *string,
) error {
	linkage, included := inlinePromotionalOfferPrices(prices)

	requestData := models.SubscriptionPromotionalOfferWriteRequest[models.SubscriptionPromotionalOfferUpdateRequest]{
		Data: models.SubscriptionPromotionalOfferUpdateRequest{
			Type: "subscriptionPromotionalOffers",
			ID:   offerID,
			Relationships: models.SubscriptionPromotionalOfferUpdateRelationships{
				Prices: models.ResourceIdentifiers{Data: linkage},
			},
		},
		Included: included,
	}

	rb, err := json.Marshal(requestData)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/v1/subscriptionPromotionalOffers/%s", c.HostURL, offerID), strings.NewReader(string(rb)))
	if err != nil {
		return err
	}

	_, err = c.doRequest(req, authToken)
	return err
}

// DeleteSubscriptionPromotionalOffer removes a promotional offer, prices and all.
func (c *Client) DeleteSubscriptionPromotionalOffer(offerID string, authToken *string) error {
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/v1/subscriptionPromotionalOffers/%s", c.HostURL, offerID), nil)
	if err != nil {
		return err
	}

	_, err = c.doRequest(req, authToken)
	return err
}
