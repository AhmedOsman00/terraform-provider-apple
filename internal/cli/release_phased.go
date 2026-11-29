// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"fmt"
	"strings"

	"github.com/AhmedOsman00/terraform-provider-apple/internal/apple/models"

	"github.com/spf13/cobra"
)

type phasedResult struct {
	Version            string `json:"version"`
	State              string `json:"state"`
	CurrentDayNumber   *int   `json:"current_day_number,omitempty"`
	TotalPauseDuration *int   `json:"total_pause_duration,omitempty"`
	Changed            bool   `json:"changed"`
}

// phasedAction is one of the rollout commands: the state it asks for, and the
// states it can be asked from.
type phasedAction struct {
	use, short, long string
	to               string
	from             []string
}

var phasedActions = []phasedAction{
	{
		use:   "pause",
		short: "Pause VERSION's phased release",
		long: "Pauses the phased release of VERSION: automatic updates stop until it is resumed. Anyone\n" +
			"can still download the version from the App Store. Apple allows a rollout to be paused for\n" +
			"30 days in total.",
		to:   models.PhasedReleaseStatePaused,
		from: []string{models.PhasedReleaseStateActive},
	},
	{
		use:   "resume",
		short: "Resume VERSION's paused phased release",
		long:  "Resumes the phased release of VERSION from the day it was paused on.",
		to:    models.PhasedReleaseStateActive,
		from:  []string{models.PhasedReleaseStatePaused},
	},
	{
		use:   "complete",
		short: "Release VERSION to every user now, ending its phased release",
		long: "Ends the phased release of VERSION early: every user with automatic updates gets it now.\n" +
			"This cannot be undone.",
		to:   models.PhasedReleaseStateComplete,
		from: []string{models.PhasedReleaseStateActive, models.PhasedReleaseStatePaused},
	},
}

func newReleasePhasedCommand(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "phased",
		Short: "Show, pause, resume or complete a version's phased release",
		Long: "The apple_app_store_version_phased_release resource turns a phased release on; these\n" +
			"commands act on the rollout once the version is live, which is an event rather than\n" +
			"state. Asking for the state a rollout is already in changes nothing and exits 0, so a\n" +
			"pipeline can run them again safely.",
	}
	cmd.AddCommand(newReleasePhasedStatusCommand(a))
	for _, action := range phasedActions {
		cmd.AddCommand(newReleasePhasedActionCommand(a, action))
	}
	return cmd
}

func newReleasePhasedStatusCommand(a *app) *cobra.Command {
	var app target

	cmd := &cobra.Command{
		Use:   "status VERSION",
		Short: "Show VERSION's phased release: its state, day and time spent paused",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			phased, err := findPhasedRelease(a, &app, args[0])
			if err != nil {
				return err
			}
			result := phasedResultOf(args[0], phased, false)
			logPhased(a, result)
			return a.emit(result, result.State)
		},
	}

	app.addFlags(cmd)
	return cmd
}

func newReleasePhasedActionCommand(a *app, action phasedAction) *cobra.Command {
	var app target

	cmd := &cobra.Command{
		Use:   action.use + " VERSION",
		Short: action.short,
		Long:  action.long,
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			version := args[0]
			phased, err := findPhasedRelease(a, &app, version)
			if err != nil {
				return err
			}

			current := orNone(stringValue(phased.Attributes.PhasedReleaseState))
			if current == action.to {
				a.logf("%s's phased release is already %s.", version, current)
				result := phasedResultOf(version, phased, false)
				return a.emit(result, result.State)
			}
			if !contains(action.from, current) {
				return fmt.Errorf("%s's phased release is %s, and only one that is %s can be %s",
					version, current, strings.Join(action.from, " or "), pastTense(action.use))
			}

			client, err := a.api()
			if err != nil {
				return err
			}
			updated, err := client.UpdateAppStoreVersionPhasedRelease(phased.ID, action.to, nil)
			if err != nil {
				return fmt.Errorf("could not %s %s's phased release: %w", action.use, version, err)
			}

			result := phasedResultOf(version, updated, true)
			logPhased(a, result)
			return a.emit(result, result.State)
		},
	}

	app.addFlags(cmd)
	return cmd
}

// findPhasedRelease reads the phased release of the app's VERSION.
func findPhasedRelease(a *app, app *target, version string) (*models.AppStoreVersionPhasedRelease, error) {
	if err := checkVersion(version); err != nil {
		return nil, err
	}
	appID, err := app.appID(a)
	if err != nil {
		return nil, err
	}
	versions, err := app.versions(a, appID)
	if err != nil {
		return nil, err
	}

	var found *models.AppStoreVersion
	for i := range versions {
		if compareVersions(versions[i].Attributes.VersionString, version) == 0 {
			found = &versions[i]
		}
	}
	if found == nil {
		return nil, fmt.Errorf("app has no %s version %s", app.platform, version)
	}

	client, err := a.api()
	if err != nil {
		return nil, err
	}
	phased, err := client.GetAppStoreVersionPhasedRelease(found.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return nil, fmt.Errorf("%s has no phased release; turn one on with apple_app_store_version_phased_release before it goes live", version)
		}
		return nil, err
	}
	return phased, nil
}

func phasedResultOf(version string, phased *models.AppStoreVersionPhasedRelease, changed bool) phasedResult {
	return phasedResult{
		Version:            version,
		State:              orNone(stringValue(phased.Attributes.PhasedReleaseState)),
		CurrentDayNumber:   phased.Attributes.CurrentDayNumber,
		TotalPauseDuration: phased.Attributes.TotalPauseDuration,
		Changed:            changed,
	}
}

func logPhased(a *app, result phasedResult) {
	a.logf("Phased release of %s: %s", result.Version, result.State)
	if result.CurrentDayNumber != nil {
		a.logf("  Day %d of 7", *result.CurrentDayNumber)
	}
	if result.TotalPauseDuration != nil && *result.TotalPauseDuration > 0 {
		a.logf("  Paused for %d day(s) so far", *result.TotalPauseDuration)
	}
}

func pastTense(verb string) string {
	if strings.HasSuffix(verb, "e") {
		return verb + "d"
	}
	return verb + "ed"
}

func stringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}
