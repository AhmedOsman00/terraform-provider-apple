// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package apple

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"
)

// GetAppStoreVersionPhasedRelease reads a version's phased release.
//
// Apple publishes no GET /v1/appStoreVersionPhasedReleases/{id}, so it is read
// through the version. A version without one answers 200 with a null data
// member, which is reported as not found.
func (c *Client) GetAppStoreVersionPhasedRelease(versionID string) (*models.AppStoreVersionPhasedRelease, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/v1/appStoreVersions/%s/appStoreVersionPhasedRelease", c.HostURL, versionID), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, nil)
	if err != nil {
		return nil, err
	}

	response := models.Response[models.AppStoreVersionPhasedRelease]{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	if response.Data.ID == "" {
		return nil, fmt.Errorf("phased release not found for version '%s'", versionID)
	}

	return &response.Data, nil
}

// CreateAppStoreVersionPhasedRelease turns on phased release for a version,
// in the given state (INACTIVE for a version not yet live).
func (c *Client) CreateAppStoreVersionPhasedRelease(versionID, state string, authToken *string) (*models.AppStoreVersionPhasedRelease, error) {
	requestData := models.Request[models.AppStoreVersionPhasedReleaseCreateRequest]{
		Data: models.AppStoreVersionPhasedReleaseCreateRequest{
			Type:       "appStoreVersionPhasedReleases",
			Attributes: models.AppStoreVersionPhasedReleaseWriteAttributes{PhasedReleaseState: state},
			Relationships: models.AppStoreVersionPhasedReleaseCreateRelationships{
				AppStoreVersion: models.ResourceIdentifier{
					Data: models.ResourceData{Type: "appStoreVersions", ID: versionID},
				},
			},
		},
	}

	return c.writePhasedRelease("POST", fmt.Sprintf("%s/v1/appStoreVersionPhasedReleases", c.HostURL), requestData, authToken)
}

// UpdateAppStoreVersionPhasedRelease sets a phased release's state: PAUSED to
// pause it, ACTIVE to resume it, COMPLETE to release to everyone now.
func (c *Client) UpdateAppStoreVersionPhasedRelease(phasedReleaseID, state string, authToken *string) (*models.AppStoreVersionPhasedRelease, error) {
	requestData := models.Request[models.AppStoreVersionPhasedReleaseUpdateRequest]{
		Data: models.AppStoreVersionPhasedReleaseUpdateRequest{
			Type:       "appStoreVersionPhasedReleases",
			ID:         phasedReleaseID,
			Attributes: models.AppStoreVersionPhasedReleaseWriteAttributes{PhasedReleaseState: state},
		},
	}

	return c.writePhasedRelease("PATCH", fmt.Sprintf("%s/v1/appStoreVersionPhasedReleases/%s", c.HostURL, phasedReleaseID), requestData, authToken)
}

// DeleteAppStoreVersionPhasedRelease turns phased release off, so the version
// releases to everyone at once.
func (c *Client) DeleteAppStoreVersionPhasedRelease(phasedReleaseID string, authToken *string) error {
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/v1/appStoreVersionPhasedReleases/%s", c.HostURL, phasedReleaseID), nil)
	if err != nil {
		return err
	}

	_, err = c.doRequest(req, authToken)
	return err
}

func (c *Client) writePhasedRelease(method, url string, payload any, authToken *string) (*models.AppStoreVersionPhasedRelease, error) {
	rb, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, url, strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req, authToken)
	if err != nil {
		return nil, err
	}

	response := models.Response[models.AppStoreVersionPhasedRelease]{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}
