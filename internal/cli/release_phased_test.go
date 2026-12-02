// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"strings"
	"testing"
)

func phasedFake(state string) *fakeConnect {
	fake := &fakeConnect{
		versions: map[string]string{"1.1.0": "READY_FOR_DISTRIBUTION"},
		phased:   map[string]string{},
	}
	if state != "" {
		fake.phased["V-1.1.0"] = state
	}
	return fake
}

func TestReleasePhasedChangesTheState(t *testing.T) {
	t.Parallel()

	tests := []struct{ command, from, want string }{
		{"pause", "ACTIVE", "PAUSED"},
		{"resume", "PAUSED", "ACTIVE"},
		{"complete", "ACTIVE", "COMPLETE"},
		{"complete", "PAUSED", "COMPLETE"},
	}
	for _, tt := range tests {
		t.Run(tt.command+"_"+tt.from, func(t *testing.T) {
			t.Parallel()
			fake := phasedFake(tt.from)
			h := newHarness(t, fake)
			if code := h.run("release", "phased", tt.command, "1.1.0", "--bundle-id", "com.example.app"); code != 0 {
				t.Fatalf("exit %d: %s", code, h.errOut)
			}
			if got := strings.Join(fake.phasedWrites, ","); got != "V-1.1.0 "+tt.want {
				t.Errorf("writes %q, want V-1.1.0 %s", got, tt.want)
			}
			if got := h.out.String(); got != tt.want+"\n" {
				t.Errorf("stdout = %q", got)
			}
		})
	}
}

// Asking for the state the rollout is already in writes nothing and exits 0,
// so a pipeline can run the command again.
func TestReleasePhasedIsIdempotent(t *testing.T) {
	t.Parallel()

	fake := phasedFake("PAUSED")
	h := newHarness(t, fake)
	if code := h.run("release", "phased", "pause", "1.1.0", "--bundle-id", "com.example.app", "--json"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	if len(fake.phasedWrites) != 0 {
		t.Errorf("writes %v, want none", fake.phasedWrites)
	}
	if !strings.Contains(h.out.String(), `"changed": false`) {
		t.Errorf("stdout = %q", h.out.String())
	}
}

func TestReleasePhasedRefusesAStateItCannotLeave(t *testing.T) {
	t.Parallel()

	tests := []struct{ command, from, want string }{
		// A rollout that has not started cannot be paused or completed.
		{"pause", "INACTIVE", "only one that is ACTIVE can be paused"},
		{"complete", "INACTIVE", "ACTIVE or PAUSED can be completed"},
		{"resume", "INACTIVE", "only one that is PAUSED can be resumed"},
		{"pause", "COMPLETE", "is COMPLETE"},
	}
	for _, tt := range tests {
		t.Run(tt.command+"_"+tt.from, func(t *testing.T) {
			t.Parallel()
			fake := phasedFake(tt.from)
			h := newHarness(t, fake)
			if code := h.run("release", "phased", tt.command, "1.1.0", "--bundle-id", "com.example.app"); code != 1 {
				t.Fatalf("exit %d, want 1", code)
			}
			if !strings.Contains(h.errOut.String(), tt.want) {
				t.Errorf("stderr = %q, want %q", h.errOut, tt.want)
			}
			if len(fake.phasedWrites) != 0 {
				t.Errorf("writes %v, want none", fake.phasedWrites)
			}
		})
	}
}

func TestReleasePhasedStatus(t *testing.T) {
	t.Parallel()

	fake := phasedFake("ACTIVE")
	h := newHarness(t, fake)
	if code := h.run("release", "phased", "status", "1.1.0", "--bundle-id", "com.example.app", "--json"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	for _, want := range []string{`"state": "ACTIVE"`, `"current_day_number": 3`, `"user_percent": 5`,
		`"start_date": "2026-12-01T08:00:00-08:00"`, `"total_pause_duration": 1`} {
		if !strings.Contains(h.out.String(), want) {
			t.Errorf("stdout = %q, want %s", h.out.String(), want)
		}
	}
	for _, want := range []string{"Started 2026-12-01T08:00:00-08:00", "Day 3 of 7 (5% of users with automatic updates)"} {
		if !strings.Contains(h.errOut.String(), want) {
			t.Errorf("stderr = %q, want %s", h.errOut.String(), want)
		}
	}
}

// TestUserPercent checks the share is read from Apple's schedule only while a
// rollout is running: Apple reports no share, and a finished or unstarted
// rollout has no day that means one.
func TestUserPercent(t *testing.T) {
	t.Parallel()

	day := func(n int) *int { return &n }
	tests := []struct {
		state string
		day   *int
		want  int // 0 for none
	}{
		{"ACTIVE", day(1), 1},
		{"ACTIVE", day(6), 50},
		{"ACTIVE", day(7), 100},
		{"PAUSED", day(4), 10},
		{"COMPLETE", day(7), 0},
		{"INACTIVE", day(0), 0},
		{"ACTIVE", day(8), 0},
		{"ACTIVE", nil, 0},
	}
	for _, tt := range tests {
		got := userPercent(tt.state, tt.day)
		switch {
		case tt.want == 0 && got != nil:
			t.Errorf("userPercent(%s, %v) = %d, want none", tt.state, tt.day, *got)
		case tt.want != 0 && (got == nil || *got != tt.want):
			t.Errorf("userPercent(%s, %v) = %v, want %d", tt.state, tt.day, got, tt.want)
		}
	}
}

func TestReleasePhasedNamesTheResourceWhenThereIsNone(t *testing.T) {
	t.Parallel()

	h := newHarness(t, phasedFake(""))
	if code := h.run("release", "phased", "status", "1.1.0", "--bundle-id", "com.example.app"); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.Contains(h.errOut.String(), "apple_app_store_version_phased_release") {
		t.Errorf("stderr = %q", h.errOut)
	}
}
