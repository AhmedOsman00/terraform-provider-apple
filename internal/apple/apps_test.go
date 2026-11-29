// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package apple

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"
)

// laggingAppServer answers a PATCH with the new declaration, as Apple does, and
// keeps reporting the old one to the next staleReads GETs, as Apple's reads do
// for a few seconds after a write.
func laggingAppServer(t *testing.T, staleReads int) (*httptest.Server, *int) {
	t.Helper()

	held := "DOES_NOT_USE_THIRD_PARTY_CONTENT"
	written := ""
	gets := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		value := held
		switch r.Method {
		case http.MethodPatch:
			written = "USES_THIRD_PARTY_CONTENT"
			value = written
		case http.MethodGet:
			gets++
			if written != "" && gets > staleReads {
				value = written
			}
		}
		fmt.Fprintf(w, `{"data":{"type":"apps","id":"app1","attributes":{"contentRightsDeclaration":%q}}}`, value)
	}))
	t.Cleanup(srv.Close)

	return srv, &gets
}

func shortenAppSettle(t *testing.T, attempts int) {
	t.Helper()

	interval, attemptsBefore := appSettlePollInterval, appSettlePollAttempts
	appSettlePollInterval, appSettlePollAttempts = time.Millisecond, attempts
	t.Cleanup(func() { appSettlePollInterval, appSettlePollAttempts = interval, attemptsBefore })
}

// TestUpdateAppWaitsForReadsToCatchUp checks that UpdateApp does not return
// while a read would still show the old value: a refresh straight after an
// apply would otherwise plan the write undone.
func TestUpdateAppWaitsForReadsToCatchUp(t *testing.T) {
	shortenAppSettle(t, 10)
	srv, gets := laggingAppServer(t, 2)

	declaration := "USES_THIRD_PARTY_CONTENT"
	app, err := newTestClient(srv).UpdateApp("app1", models.AppUpdateAttributes{ContentRightsDeclaration: &declaration}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := *app.Attributes.ContentRightsDeclaration; got != declaration {
		t.Errorf("returned declaration = %q, want %q", got, declaration)
	}
	// Two stale reads, then the one that reflects the write.
	if *gets != 3 {
		t.Errorf("%d reads, want 3", *gets)
	}
}

// TestUpdateAppGivesUpWithoutFailing checks that a record which never settles
// within the wait is still a successful write.
func TestUpdateAppGivesUpWithoutFailing(t *testing.T) {
	shortenAppSettle(t, 3)
	srv, gets := laggingAppServer(t, 100)

	declaration := "USES_THIRD_PARTY_CONTENT"
	if _, err := newTestClient(srv).UpdateApp("app1", models.AppUpdateAttributes{ContentRightsDeclaration: &declaration}, nil); err != nil {
		t.Fatalf("a write Apple accepted was reported as an error: %v", err)
	}
	if *gets != 3 {
		t.Errorf("%d reads, want the 3 attempts", *gets)
	}
}

func TestAppReflects(t *testing.T) {
	str := func(s string) *string { return &s }
	yes, no := true, false

	tests := []struct {
		name string
		held models.AppAttributes
		sent models.AppUpdateAttributes
		want bool
	}{
		{
			name: "nothing sent is trivially reflected",
			held: models.AppAttributes{ContentRightsDeclaration: str("DOES_NOT_USE_THIRD_PARTY_CONTENT")},
			want: true,
		},
		{
			name: "a stale declaration is not reflected",
			held: models.AppAttributes{ContentRightsDeclaration: str("DOES_NOT_USE_THIRD_PARTY_CONTENT")},
			sent: models.AppUpdateAttributes{ContentRightsDeclaration: str("USES_THIRD_PARTY_CONTENT")},
			want: false,
		},
		{
			name: "every sent attribute must match",
			held: models.AppAttributes{
				ContentRightsDeclaration: str("USES_THIRD_PARTY_CONTENT"),
				PrimaryLocale:            "en-US",
			},
			sent: models.AppUpdateAttributes{
				ContentRightsDeclaration: str("USES_THIRD_PARTY_CONTENT"),
				PrimaryLocale:            str("en-GB"),
			},
			want: false,
		},
		{
			name: "a cleared URL matches Apple omitting it",
			held: models.AppAttributes{},
			sent: models.AppUpdateAttributes{AccessibilityURL: str("")},
			want: true,
		},
		{
			name: "a URL Apple has not picked up yet is not reflected",
			held: models.AppAttributes{},
			sent: models.AppUpdateAttributes{AccessibilityURL: str("https://example.com/a11y")},
			want: false,
		},
		{
			name: "a boolean must be held and equal",
			held: models.AppAttributes{StreamlinedPurchasingEnabled: &no},
			sent: models.AppUpdateAttributes{StreamlinedPurchasingEnabled: &yes},
			want: false,
		},
		{
			name: "a matching boolean is reflected",
			held: models.AppAttributes{StreamlinedPurchasingEnabled: &yes},
			sent: models.AppUpdateAttributes{StreamlinedPurchasingEnabled: &yes},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := appReflects(tt.held, tt.sent); got != tt.want {
				t.Errorf("appReflects = %v, want %v", got, tt.want)
			}
		})
	}
}
