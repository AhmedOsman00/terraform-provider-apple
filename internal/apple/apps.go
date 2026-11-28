// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package apple

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"
)

// GetApps retrieves every app visible to the credentials.
func (c *Client) GetApps() ([]models.App, error) {
	return getAllPages[models.App](c, "/v1/apps", defaultPageSize)
}

// GetApp retrieves a specific app by its Apple ID.
func (c *Client) GetApp(appID string) (*models.App, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/v1/apps/%s", c.HostURL, appID), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, nil)
	if err != nil {
		return nil, err
	}

	response := models.Response[models.App]{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

// GetAppByBundleID finds an app by its bundle identifier.
//
// Unlike the Developer Portal collections this provider reads elsewhere,
// /v1/apps does support server-side filtering, so this asks Apple to do the
// matching rather than listing every app and scanning. filter[bundleId] is an
// exact match.
func (c *Client) GetAppByBundleID(bundleID string) (*models.App, error) {
	params := url.Values{}
	params.Set("filter[bundleId]", bundleID)

	apps, err := getAllPagesQuery[models.App](c, "/v1/apps", defaultPageSize, params)
	if err != nil {
		return nil, err
	}

	// filter[bundleId] is documented as exact, but confirm it rather than
	// trusting the first record: a silently ignored filter would otherwise
	// return an arbitrary app.
	for _, app := range apps {
		if app.Attributes.BundleID == bundleID {
			return &app, nil
		}
	}

	return nil, fmt.Errorf("app with bundle ID '%s' not found. The app record must be created in App Store Connect first -- Apple's API cannot create one", bundleID)
}

// UpdateApp patches the account-level settings on an app record.
//
// The app itself is never created or deleted here -- Apple's API cannot do
// either -- but the record it makes on the website does accept a PATCH, and
// that is where contentRightsDeclaration lives. App Store Connect blocks a
// submission until that question is answered, and answering it is the only
// thing the API offers for it.
//
// Apple's reads of an app record lag its writes: the PATCH answers with the new
// values, but a GET a second later can still return the old ones, settling in
// about four seconds (measured against the live API). Terraform refreshes from
// a GET, so a plan run right after an apply -- a CI drift check, or the
// acceptance suite's own refresh -- would show the write undone. UpdateApp
// therefore waits, bounded, until a read reflects what was sent. A record that
// has not settled when the wait gives up is not an error: the write succeeded,
// and the next refresh will see it.
func (c *Client) UpdateApp(appID string, attributes models.AppUpdateAttributes, authToken *string) (*models.App, error) {
	requestData := models.Request[models.AppUpdateRequest]{
		Data: models.AppUpdateRequest{
			Type:       "apps",
			ID:         appID,
			Attributes: attributes,
		},
	}

	rb, err := json.Marshal(requestData)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/v1/apps/%s", c.HostURL, appID), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, authToken)
	if err != nil {
		return nil, err
	}

	response := models.Response[models.App]{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	c.awaitAppSettled(appID, attributes)

	return &response.Data, nil
}

// The wait for an app record's reads to catch up with a write. Variables so
// tests need not wait.
var (
	appSettlePollInterval = 2 * time.Second
	appSettlePollAttempts = 10
)

// awaitAppSettled polls the app until a read reflects every attribute sent, or
// the attempts run out. A failed read ends the wait rather than the apply: it
// says nothing about whether the write landed.
func (c *Client) awaitAppSettled(appID string, sent models.AppUpdateAttributes) {
	for attempt := 0; attempt < appSettlePollAttempts; attempt++ {
		app, err := c.GetApp(appID)
		if err != nil || appReflects(app.Attributes, sent) {
			return
		}
		time.Sleep(appSettlePollInterval)
	}
}

// appReflects reports whether an app as read holds every attribute a PATCH
// sent. An attribute not sent is not compared, and a sent empty string matches
// Apple omitting the value, which is how it reports a cleared URL.
func appReflects(app models.AppAttributes, sent models.AppUpdateAttributes) bool {
	sameString := func(sent, held *string) bool {
		if sent == nil {
			return true
		}
		if held == nil {
			return *sent == ""
		}
		return *sent == *held
	}

	if sent.PrimaryLocale != nil && *sent.PrimaryLocale != app.PrimaryLocale {
		return false
	}
	if sent.StreamlinedPurchasingEnabled != nil &&
		(app.StreamlinedPurchasingEnabled == nil || *app.StreamlinedPurchasingEnabled != *sent.StreamlinedPurchasingEnabled) {
		return false
	}

	return sameString(sent.ContentRightsDeclaration, app.ContentRightsDeclaration) &&
		sameString(sent.AccessibilityURL, app.AccessibilityURL) &&
		sameString(sent.SubscriptionStatusURL, app.SubscriptionStatusURL) &&
		sameString(sent.SubscriptionStatusURLVersion, app.SubscriptionStatusURLVersion) &&
		sameString(sent.SubscriptionStatusURLForSandbox, app.SubscriptionStatusURLForSandbox) &&
		sameString(sent.SubscriptionStatusURLVersionForSandbox, app.SubscriptionStatusURLVersionForSandbox)
}
