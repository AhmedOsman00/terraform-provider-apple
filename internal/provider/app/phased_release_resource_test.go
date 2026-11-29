// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple"
	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// phasedServer is an App Store Connect holding version ver-1, with or without
// a phased release, and the requests it was sent.
type phasedServer struct {
	phased   *models.AppStoreVersionPhasedRelease
	requests []string
}

func newPhasedServer(t *testing.T, state string) (*phasedServer, *phasedReleaseResource) {
	t.Helper()
	ps := &phasedServer{}
	if state != "" {
		ps.phased = &models.AppStoreVersionPhasedRelease{
			Type: "appStoreVersionPhasedReleases", ID: "phased-1",
			Attributes: models.AppStoreVersionPhasedReleaseAttributes{PhasedReleaseState: &state},
		}
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		ps.requests = append(ps.requests, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/appStoreVersions/ver-1/appStoreVersionPhasedRelease":
			if ps.phased == nil {
				fmt.Fprint(w, `{"data":null}`)
				return
			}
			data, _ := json.Marshal(ps.phased)
			fmt.Fprintf(w, `{"data":%s}`, data)

		case r.Method == http.MethodPost && r.URL.Path == "/v1/appStoreVersionPhasedReleases":
			var create models.Request[models.AppStoreVersionPhasedReleaseCreateRequest]
			_ = json.Unmarshal(body, &create)
			if create.Data.Relationships.AppStoreVersion.Data.ID != "ver-1" {
				t.Errorf("created for version %q", create.Data.Relationships.AppStoreVersion.Data.ID)
			}
			s := create.Data.Attributes.PhasedReleaseState
			ps.phased = &models.AppStoreVersionPhasedRelease{
				Type: "appStoreVersionPhasedReleases", ID: "phased-new",
				Attributes: models.AppStoreVersionPhasedReleaseAttributes{PhasedReleaseState: &s},
			}
			data, _ := json.Marshal(ps.phased)
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, `{"data":%s}`, data)

		case r.Method == http.MethodDelete && ps.phased != nil && r.URL.Path == "/v1/appStoreVersionPhasedReleases/"+ps.phased.ID:
			ps.phased = nil
			w.WriteHeader(http.StatusNoContent)

		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"errors":[{"status":"404","title":"Not found","detail":"not found"}]}`)
		}
	}))
	t.Cleanup(srv.Close)

	client := &apple.Client{HostURL: srv.URL, HTTPClient: srv.Client(), Token: "test"}
	return ps, &phasedReleaseResource{client: client}
}

func (ps *phasedServer) sent(method string) int {
	n := 0
	for _, r := range ps.requests {
		if strings.HasPrefix(r, method+" ") {
			n++
		}
	}
	return n
}

func phasedState(t *testing.T, model *phasedReleaseModel) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	var sresp resource.SchemaResponse
	(&phasedReleaseResource{}).Schema(ctx, resource.SchemaRequest{}, &sresp)
	state := tfsdk.State{Schema: sresp.Schema, Raw: tftypes.NewValue(sresp.Schema.Type().TerraformType(ctx), nil)}
	if model != nil {
		if diags := state.Set(ctx, model); diags.HasError() {
			t.Fatalf("building state: %v", diags)
		}
	}
	return state
}

func plannedPhasedRelease() *phasedReleaseModel {
	return &phasedReleaseModel{
		ID:                 types.StringUnknown(),
		AppStoreVersionID:  types.StringValue("ver-1"),
		State:              types.StringUnknown(),
		StartDate:          types.StringUnknown(),
		CurrentDayNumber:   types.Int64Unknown(),
		TotalPauseDuration: types.Int64Unknown(),
	}
}

func createPhasedRelease(t *testing.T, r *phasedReleaseResource) phasedReleaseModel {
	t.Helper()
	ctx := context.Background()
	planned := phasedState(t, plannedPhasedRelease())
	resp := resource.CreateResponse{State: phasedState(t, nil)}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan(planned)}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create: %v", resp.Diagnostics)
	}
	var got phasedReleaseModel
	resp.State.Get(ctx, &got)
	return got
}

func TestPhasedReleaseCreateCreatesItInactive(t *testing.T) {
	ps, r := newPhasedServer(t, "")

	got := createPhasedRelease(t, r)

	if got.ID.ValueString() != "phased-new" || got.State.ValueString() != models.PhasedReleaseStateInactive {
		t.Errorf("state %+v, want phased-new INACTIVE", got)
	}
	// Nothing Apple left out may stay unknown.
	if !got.StartDate.IsNull() || !got.CurrentDayNumber.IsNull() || !got.TotalPauseDuration.IsNull() {
		t.Errorf("unreported attributes %+v, want null", got)
	}
	if ps.sent("POST") != 1 {
		t.Errorf("requests %v, want one POST", ps.requests)
	}
}

func TestPhasedReleaseCreateAdoptsAnExistingOne(t *testing.T) {
	ps, r := newPhasedServer(t, models.PhasedReleaseStateInactive)

	got := createPhasedRelease(t, r)

	if got.ID.ValueString() != "phased-1" {
		t.Errorf("id %s, want the existing phased-1", got.ID)
	}
	if ps.sent("POST") != 0 {
		t.Errorf("requests %v, want no POST", ps.requests)
	}
}

func TestPhasedReleaseDelete(t *testing.T) {
	tests := []struct {
		state      string
		wantDelete bool
		wantWarn   bool
	}{
		// Before the rollout starts, destroy turns phased release off.
		{models.PhasedReleaseStateInactive, true, false},
		// After, the rollout is left alone.
		{models.PhasedReleaseStateActive, false, true},
		{models.PhasedReleaseStatePaused, false, true},
		{models.PhasedReleaseStateComplete, false, true},
		// Already gone.
		{"", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			ps, r := newPhasedServer(t, tt.state)
			prior := phasedState(t, &phasedReleaseModel{
				ID:                 types.StringValue("phased-1"),
				AppStoreVersionID:  types.StringValue("ver-1"),
				State:              types.StringValue(tt.state),
				StartDate:          types.StringNull(),
				CurrentDayNumber:   types.Int64Null(),
				TotalPauseDuration: types.Int64Null(),
			})

			resp := resource.DeleteResponse{State: prior}
			r.Delete(context.Background(), resource.DeleteRequest{State: prior}, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("Delete: %v", resp.Diagnostics)
			}
			if got := ps.sent("DELETE") == 1; got != tt.wantDelete {
				t.Errorf("requests %v, want DELETE sent: %v", ps.requests, tt.wantDelete)
			}
			if got := resp.Diagnostics.WarningsCount() > 0; got != tt.wantWarn {
				t.Errorf("warnings %v, want a warning: %v", resp.Diagnostics, tt.wantWarn)
			}
		})
	}
}

func TestPhasedReleaseReadDropsStateWhenTurnedOff(t *testing.T) {
	_, r := newPhasedServer(t, "")
	prior := phasedState(t, &phasedReleaseModel{
		ID:                 types.StringValue("phased-1"),
		AppStoreVersionID:  types.StringValue("ver-1"),
		State:              types.StringValue(models.PhasedReleaseStateInactive),
		StartDate:          types.StringNull(),
		CurrentDayNumber:   types.Int64Null(),
		TotalPauseDuration: types.Int64Null(),
	})

	resp := resource.ReadResponse{State: prior}
	r.Read(context.Background(), resource.ReadRequest{State: prior}, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Error("state kept for a phased release Apple no longer holds")
	}
}
