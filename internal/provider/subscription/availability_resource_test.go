// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package subscription

import (
	"errors"
	"strings"
	"testing"
)

// TestAvailabilityWriteError covers the refusals an availability write maps
// to a diagnostic of its own.
func TestAvailabilityWriteError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		err         string
		wantSummary string
		wantDetail  string
	}{
		{
			// Live API, 2026-12-01: dropping CHN from a subscription for sale.
			name: "removal needs the account holder",
			err: "API error (status 409): Subscription availability cannot be removed. - " +
				"Only account holder can remove availability for subscription with state " +
				"(IAP_STATE_READY_FOR_SALE).",
			wantSummary: "Territory Removal Needs the Account Holder",
			wantDetail:  "signed in as the Account Holder",
		},
		{
			name:        "unknown territory",
			err:         "API error (status 404): not found",
			wantSummary: "Subscription or Territory Not Found",
			wantDetail:  "three-letter Apple code",
		},
		{
			name:        "anything else",
			err:         "API error (status 500): boom",
			wantSummary: "Error Writing Subscription Availability",
			wantDetail:  "boom",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			summary, detail := availabilityWriteError("6812468465", errors.New(tc.err))
			if summary != tc.wantSummary {
				t.Errorf("summary = %q, want %q", summary, tc.wantSummary)
			}
			if !strings.Contains(detail, tc.wantDetail) || !strings.Contains(detail, "6812468465") {
				t.Errorf("detail = %q, want it to name the subscription and contain %q", detail, tc.wantDetail)
			}
		})
	}
}
