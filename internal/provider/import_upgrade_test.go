// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// Import upgrade tests are the upgrade tests for state written by an import
// rather than an apply. The profile import regression was of this kind: an
// import recorded the profile's relationships empty, so every imported profile
// planned a reissue, and nothing that only applied could have caught it.
//
// Each reuses an upgrade case and runs four steps:
//
//  1. Apply the configuration with the previous release, and record each
//     resource's import ID from the state it wrote.
//  2. Drop every resource from state with removed blocks, which leave the
//     records at Apple alone.
//  3. Import them all again with the previous release, through import blocks
//     whose IDs come from step 1. This step refuses a plan that destroys or
//     replaces anything: an import that the previous release cannot take back
//     cleanly is not an upgrade problem, and applying it would revoke a
//     certificate or reissue a profile.
//  4. Plan with the working tree and expect nothing to change.
//
// Run them with: make testacc-local RUN=TestAccUpgradeImport, or one with
// RUN=TestAccUpgradeImport/bundleID. They create what TestAccUpgrade creates.

// importID derives a resource's import ID from its state attributes. Most
// resources import by Apple's ID; these do not, or accept it only in a
// composite form.
var importID = map[string]func(attributes map[string]string) string{
	// Adopted records, imported by their parent.
	"apple_app_settings":                     attr("app_id"),
	"apple_app_info":                         attr("app_id"),
	"apple_app_age_rating_declaration":       attr("app_id"),
	"apple_app_price_schedule":               attr("app_id"),
	"apple_app_availability":                 attr("app_id"),
	"apple_beta_app_review_detail":           attr("app_id"),
	"apple_app_store_review_detail":          attr("app_store_version_id"),
	"apple_app_store_version_phased_release": attr("app_store_version_id"),

	// Singular records of a product, imported by the product.
	"apple_subscription_availability":                attr("subscription_id"),
	"apple_subscription_price_schedule":              attr("subscription_id"),
	"apple_subscription_introductory_offer_schedule": attr("subscription_id"),
	"apple_subscription_review_screenshot":           attr("subscription_id"),
	"apple_in_app_purchase_availability":             attr("in_app_purchase_id"),
	"apple_in_app_purchase_price_schedule":           attr("in_app_purchase_id"),
	"apple_in_app_purchase_review_screenshot":        attr("in_app_purchase_id"),

	// Composite forms: Apple publishes no read by the record's own ID, or the
	// record does not name its parent.
	"apple_subscription_group":              attr("app_id", "id"),
	"apple_in_app_purchase":                 attr("app_id", "id"),
	"apple_subscription_price":              attr("subscription_id", "id"),
	"apple_subscription_introductory_offer": attr("subscription_id", "id"),
	"apple_beta_tester":                     attr("group_id", "email"),
	"apple_beta_group_build": func(a map[string]string) string {
		return withPlatform(a, a["group_id"], a["pre_release_version"], a["build_number"])
	},
	"apple_beta_build_localization": func(a map[string]string) string {
		return withPlatform(a, a["app_id"], a["pre_release_version"], a["build_number"], a["locale"])
	},

	// Apple's ID is the import ID.
	"apple_bundle_id":                       attr("id"),
	"apple_bundle_id_capability":            attr("id"),
	"apple_merchant_id":                     attr("id"),
	"apple_pass_type_id":                    attr("id"),
	"apple_certificate":                     attr("id"),
	"apple_profile":                         attr("id"),
	"apple_app_info_localization":           attr("id"),
	"apple_app_store_version":               attr("id"),
	"apple_app_store_version_localization":  attr("id"),
	"apple_app_screenshot_set":              attr("id"),
	"apple_subscription":                    attr("id"),
	"apple_subscription_group_localization": attr("id"),
	"apple_subscription_localization":       attr("id"),
	"apple_subscription_promotional_offer":  attr("id"),
	"apple_in_app_purchase_localization":    attr("id"),
	"apple_beta_group":                      attr("id"),
	"apple_beta_app_localization":           attr("id"),
	"apple_user":                            attr("id"),
	"apple_user_invitation":                 attr("id"),
}

// attr joins attributes with "/".
func attr(names ...string) func(map[string]string) string {
	return func(attributes map[string]string) string {
		parts := make([]string, len(names))
		for i, name := range names {
			parts[i] = attributes[name]
		}
		return strings.Join(parts, "/")
	}
}

// withPlatform builds a build-coordinate import ID, with the platform second
// when state holds one.
func withPlatform(attributes map[string]string, parts ...string) string {
	if platform := attributes["platform"]; platform != "" {
		parts = append([]string{parts[0], platform}, parts[1:]...)
	}
	return strings.Join(parts, "/")
}

var resourceAddress = regexp.MustCompile(`(?m)^resource\s+"(apple_[a-z_]+)"\s+"([A-Za-z0-9_-]+)"`)

// managedResources lists the resource addresses a configuration declares, in
// order, with their types.
func managedResources(config string) (addresses []string, types map[string]string) {
	types = map[string]string{}
	for _, m := range resourceAddress.FindAllStringSubmatch(config, -1) {
		address := m[1] + "." + m[2]
		addresses = append(addresses, address)
		types[address] = m[1]
	}
	return addresses, types
}

// lazyImportIDs is a config variable whose value is read when the step that
// uses it runs, not when the test case is built: the IDs exist only once
// step 1 has applied.
type lazyImportIDs struct{ ids map[string]string }

func (l lazyImportIDs) MarshalJSON() ([]byte, error) { return json.Marshal(l.ids) }

// importsCleanly checks the import step's plan: every address is being
// imported, so the test is not passing on state left over from step 1, and
// nothing is deleted or replaced.
type importsCleanly struct{ addresses []string }

func (c importsCleanly) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	imported := map[string]bool{}
	var destroyed []string
	for _, change := range req.Plan.ResourceChanges {
		if change.Change == nil {
			continue
		}
		if change.Change.Importing != nil {
			imported[change.Address] = true
		}
		if change.Change.Actions.Delete() || change.Change.Actions.Replace() {
			destroyed = append(destroyed, change.Address)
		}
	}

	var missing []string
	for _, address := range c.addresses {
		if !imported[address] {
			missing = append(missing, address)
		}
	}
	switch {
	case len(missing) > 0:
		resp.Error = fmt.Errorf("the import step does not import %s", strings.Join(missing, ", "))
	case len(destroyed) > 0:
		resp.Error = fmt.Errorf("the previous release does not import %s cleanly: its plan after the import destroys or replaces them, which is not something an upgrade test should apply", strings.Join(destroyed, ", "))
	}
}

func testAccUpgradeImport(t *testing.T, c upgradeCase) {
	t.Helper()
	c.preCheck(t)

	from := testAccUpgradeFrom(t)
	if c.since != "" && compareReleases(c.since, from) > 0 {
		t.Skipf("skipping import upgrade test: the configuration needs provider %s, newer than %s", c.since, from)
	}
	cfg := c.config(t)
	addresses, types := managedResources(cfg)

	previous := map[string]resource.ExternalProvider{
		"apple": {Source: "registry.terraform.io/ahmedosman00/apple", VersionConstraint: "= " + from},
	}

	ids := map[string]string{}
	recordImportIDs := func(s *terraform.State) error {
		for _, address := range addresses {
			rs, ok := s.RootModule().Resources[address]
			if !ok {
				return fmt.Errorf("%s is not in state after the apply", address)
			}
			id := importID[types[address]](rs.Primary.Attributes)
			if strings.Contains(id, "//") || strings.HasPrefix(id, "/") || strings.HasSuffix(id, "/") || id == "" {
				return fmt.Errorf("%s: import ID %q is missing a part; check importID for %s", address, id, types[address])
			}
			ids[address] = id
		}
		return nil
	}

	var removed, imports strings.Builder
	removed.WriteString(testAccProviderConfig)
	imports.WriteString("\nvariable \"import_ids\" {\n  type = map(string)\n}\n")
	for _, address := range addresses {
		fmt.Fprintf(&removed, "\nremoved {\n  from = %s\n\n  lifecycle {\n    destroy = false\n  }\n}\n", address)
		fmt.Fprintf(&imports, "\nimport {\n  to = %s\n  id = var.import_ids[%q]\n}\n", address, address)
	}

	resource.Test(t, resource.TestCase{
		// removed blocks need Terraform 1.7.
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_7_0)},
		CheckDestroy:           c.checkDestroy,
		Steps: []resource.TestStep{
			{
				ExternalProviders: previous,
				Config:            cfg,
				Check:             recordImportIDs,
			},
			{
				ExternalProviders: previous,
				Config:            removed.String(),
			},
			{
				ExternalProviders: previous,
				Config:            cfg + imports.String(),
				ConfigVariables:   config.Variables{"import_ids": lazyImportIDs{ids: ids}},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{importsCleanly{addresses: addresses}},
				},
			},
			{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Config:                   cfg,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestAccUpgradeImport runs every upgrade case as an import upgrade test, one
// after another, for the reason TestAccUpgrade does.
func TestAccUpgradeImport(t *testing.T) {
	cases := upgradeCases()
	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) { testAccUpgradeImport(t, cases[name]) })
	}
}

// TestImportUpgradeCasesKnowEveryImportID builds every upgrade case, which
// needs no credentials, and checks that each resource type they declare has
// an importID entry, so a new resource has to decide its import ID here, and
// that no configuration uses count or for_each, which the address scan does
// not follow.
func TestImportUpgradeCasesKnowEveryImportID(t *testing.T) {
	countOrForEach := regexp.MustCompile(`(?m)^\s*(count|for_each)\s*=`)
	for name, c := range upgradeCases() {
		cfg := c.config(t)
		if countOrForEach.MatchString(cfg) {
			t.Errorf("upgrade case %s uses count or for_each, which the import upgrade test cannot address", name)
		}
		_, types := managedResources(cfg)
		for address, typeName := range types {
			if _, ok := importID[typeName]; !ok {
				t.Errorf("upgrade case %s declares %s, and importID has no entry for %s", name, address, typeName)
			}
		}
	}
}

func TestImportIDForms(t *testing.T) {
	cases := []struct {
		typeName   string
		attributes map[string]string
		want       string
	}{
		{"apple_bundle_id", map[string]string{"id": "ABC123"}, "ABC123"},
		{"apple_subscription_price", map[string]string{"id": "p1", "subscription_id": "6740"}, "6740/p1"},
		{"apple_beta_tester", map[string]string{"id": "t1", "group_id": "g1", "email": "a@example.com"}, "g1/a@example.com"},
		{"apple_beta_group_build", map[string]string{"group_id": "g1", "pre_release_version": "1.4.0", "build_number": "42"}, "g1/1.4.0/42"},
		{"apple_beta_group_build", map[string]string{"group_id": "g1", "platform": "IOS", "pre_release_version": "1.4.0", "build_number": "42"}, "g1/IOS/1.4.0/42"},
		{"apple_beta_build_localization", map[string]string{"app_id": "a1", "pre_release_version": "1.4.0", "build_number": "42", "locale": "de-DE"}, "a1/1.4.0/42/de-DE"},
		{"apple_app_settings", map[string]string{"id": "x", "app_id": "6478"}, "6478"},
	}
	for _, tc := range cases {
		if got := importID[tc.typeName](tc.attributes); got != tc.want {
			t.Errorf("%s: import ID = %q, want %q", tc.typeName, got, tc.want)
		}
	}
}
