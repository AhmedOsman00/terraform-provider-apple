// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package models

// Phased release states.
//
// A phased release is created INACTIVE and Apple moves it to ACTIVE when the
// version goes live, then to COMPLETE after day 7. PAUSED is the developer's,
// and so is COMPLETE when it is asked for early, which releases the version
// to everyone at once. ACTIVE is what resumes a paused release.
const (
	PhasedReleaseStateInactive = "INACTIVE"
	PhasedReleaseStateActive   = "ACTIVE"
	PhasedReleaseStatePaused   = "PAUSED"
	PhasedReleaseStateComplete = "COMPLETE"
)

// AppStoreVersionPhasedRelease releases a version over seven days to
// automatic-update users, rather than to all of them at once.
//
// A version has at most one, reachable only through the version.
type AppStoreVersionPhasedRelease struct {
	Type       string                                 `json:"type"`
	ID         string                                 `json:"id"`
	Attributes AppStoreVersionPhasedReleaseAttributes `json:"attributes"`
	Links      *ResourceLinks                         `json:"links,omitempty"`
}

// AppStoreVersionPhasedReleaseAttributes is what Apple reports. Only
// phasedReleaseState can be written.
type AppStoreVersionPhasedReleaseAttributes struct {
	PhasedReleaseState *string `json:"phasedReleaseState,omitempty"`
	StartDate          *string `json:"startDate,omitempty"`
	TotalPauseDuration *int    `json:"totalPauseDuration,omitempty"`
	CurrentDayNumber   *int    `json:"currentDayNumber,omitempty"`
}

// AppStoreVersionPhasedReleaseWriteAttributes is the one member a create or
// update request carries.
type AppStoreVersionPhasedReleaseWriteAttributes struct {
	PhasedReleaseState string `json:"phasedReleaseState"`
}

type AppStoreVersionPhasedReleaseCreateRequest struct {
	Type          string                                          `json:"type"`
	Attributes    AppStoreVersionPhasedReleaseWriteAttributes     `json:"attributes"`
	Relationships AppStoreVersionPhasedReleaseCreateRelationships `json:"relationships"`
}

type AppStoreVersionPhasedReleaseCreateRelationships struct {
	AppStoreVersion ResourceIdentifier `json:"appStoreVersion"`
}

type AppStoreVersionPhasedReleaseUpdateRequest struct {
	Type       string                                      `json:"type"`
	ID         string                                      `json:"id"`
	Attributes AppStoreVersionPhasedReleaseWriteAttributes `json:"attributes"`
}
