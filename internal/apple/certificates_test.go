// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package apple

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// certificateListServer answers /v1/certificates with two certificates that
// share a display name, as every certificate on a team usually does.
func certificateListServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/certificates" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[
			{"type":"certificates","id":"A45P3K3D2H","attributes":{"serialNumber":"1A2B3C4D5E6F7081","displayName":"Ada Lovelace","name":"iOS Distribution: Ada Lovelace","certificateType":"DISTRIBUTION"}},
			{"type":"certificates","id":"Z9Y8X7W6V5","attributes":{"serialNumber":"7F6E5D4C3B2A1908","displayName":"Ada Lovelace","name":"iOS Development: Ada Lovelace","certificateType":"IOS_DEVELOPMENT"}}
		],"links":{}}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestFindCertificate pins what import accepts: Apple's ID (which is a short
// alphanumeric, not anything with a recognisable prefix), a serial number in
// either case, or a name only one certificate carries.
func TestFindCertificate(t *testing.T) {
	client := newTestClient(certificateListServer(t))

	for _, tc := range []struct {
		identifier string
		wantID     string
	}{
		{"Z9Y8X7W6V5", "Z9Y8X7W6V5"},
		{"1A2B3C4D5E6F7081", "A45P3K3D2H"},
		{"7f6e5d4c3b2a1908", "Z9Y8X7W6V5"},
		{"iOS Development: Ada Lovelace", "Z9Y8X7W6V5"},
	} {
		certificate, err := client.FindCertificate(tc.identifier)
		if err != nil {
			t.Errorf("FindCertificate(%q) returned error: %v", tc.identifier, err)
			continue
		}
		if certificate.ID != tc.wantID {
			t.Errorf("FindCertificate(%q) = %s, want %s", tc.identifier, certificate.ID, tc.wantID)
		}
	}
}

// TestFindCertificateRefusesASharedName is the bug the acceptance test found:
// importing by display name adopted whichever certificate Apple listed first.
func TestFindCertificateRefusesASharedName(t *testing.T) {
	client := newTestClient(certificateListServer(t))

	for _, lookup := range []func(string) error{
		func(name string) error { _, err := client.FindCertificate(name); return err },
		func(name string) error { _, err := client.GetCertificateByName(name); return err },
	} {
		err := lookup("Ada Lovelace")
		if err == nil {
			t.Fatal("a display name two certificates share was resolved to one of them")
		}
		for _, want := range []string{"2 certificates are named 'Ada Lovelace'", "1A2B3C4D5E6F7081", "7F6E5D4C3B2A1908"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not contain %q", err, want)
			}
		}
	}

	if _, err := client.FindCertificate("Grace Hopper"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("FindCertificate of an unknown name = %v, want a not found error", err)
	}
}
