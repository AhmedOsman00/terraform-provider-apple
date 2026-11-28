// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package bundle

import "testing"

// TestBundleIDImportIsAppleID pins how import tells Apple's record ID from a
// bundle identifier. It used to require a "bundle-" prefix or more than fifty
// characters, which no Apple ID has, so importing by Apple's ID never worked.
func TestBundleIDImportIsAppleID(t *testing.T) {
	for id, want := range map[string]bool{
		"Q7XP9R2K4M":            true,
		"com.example.app":       false,
		"com.example.app-tests": false,
		"io.app":                false,
	} {
		if got := bundleIDImportIsAppleID(id); got != want {
			t.Errorf("bundleIDImportIsAppleID(%q) = %v, want %v", id, got, want)
		}
	}
}
