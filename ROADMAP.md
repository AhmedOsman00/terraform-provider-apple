# Road to 1.0

What stands between today's provider (0.13.0) and CLI (0.6.0) and a 1.0 of each.
Ordered by priority: correctness first, then proof, then the promise, then reach.

A 1.0 means: every resource and CLI command has run against the live API,
state written by any 1.x plans cleanly on any later 1.x, and the schema, CLI
flags, exit codes and `--json` output change only through a deprecation cycle.

## Already verified

- **`apple build upload`**: an `ASSET`-only reservation is enough. fenn-money's
  release pipeline (CLI 0.3.0, 2026-10-22) uploaded to `COMPLETE`, processed to
  `VALID` and attached the build to an App Store version.
- **The 0.7.0 surface used by fenn-money**: about 35 of the 41 resources (signing,
  the full App Store listing, screenshots, all pricing and availability,
  subscriptions and in-app purchases with review screenshots, TestFlight groups,
  testers and pages, users and invitations), plus `version`, `release preflight`,
  `signing install/clean`, `build verify/upload/wait` and `testflight notes`.
- **`apple release submit`**: submitted fenn-money for App Review by hand
  (CLI 0.3.0, 2026-11-27).

## 1. Fix: changing the price of an approved subscription (0.8.1)

`apple_subscription_price_schedule` always sends the replace-all
`PATCH /v1/subscriptions/{id}`. Apple reads undated prices there as an
*initial* price and accepts that only in `MISSING_METADATA`, `READY_TO_SUBMIT`
and `DEVELOPER_ACTION_NEEDED`. For an approved subscription it answers 409
"Initial price cannot be created again after subscription is approved", so the
resource can set a first price but never change it.

- [x] `write` reads the subscription's state first. In the three states above it
      keeps the `PATCH`. In any other state it sends one
      `POST /v1/subscriptionPrices` for each territory whose price point differs
      from the one in effect, carrying `start_date` and `preserve_current_price`.
      A territory absent from the configuration is left alone, since a live price
      can't be withdrawn. The decision is a pure function
      (`planPriceChanges`), tested without HTTP.
- [x] A price change is always dated. A `POST` with no `startDate` is an initial
      price and gets the same 409, so an unset `start_date` sends three days from
      today (UTC). That's past the one-to-two-day minimum Apple gives for every
      time zone.
- [x] On read, Apple lists ended and preserved records beside the current price.
      Drop `preserved` records and keep the latest-starting record per territory,
      so a change scheduled by hand in App Store Connect reads back equal to a
      configuration asking for it.
- [x] An unset `plan_type` is `UPFRONT`, which is what Apple reports for the
      ordinary price. An adopted price keeps the form of the one it replaced
      (unset stays unset), or else the read plans an update forever. Fix the
      `plan_type` descriptions on both price resources: they call `MONTHLY` the
      ordinary price, but `MONTHLY` is the monthly-payment plan on a longer
      commitment.
- [x] `preserve_current_price` is an instruction, never read from Apple. An
      adopted price keeps the value of the state price it replaced, or null.
- [x] Error text names the subscription's state instead of always saying
      "in review".
- [x] `httptest` tests for each case above.
- [x] One live run that changes the price of an approved subscription
      (fenn-money, 2026-11-27).

## 2. Adopting an existing account

Three changes that make `apple terraform export` and certificate adoption
usable on a real account. The certificate fix lands first, so the export note
can point to it.

### 2a. Fix: adopt a certificate by giving its CSR (0.8.2)

An imported `apple_certificate` records `csr_content` as null, since Apple
returns it null. Setting it in configuration then plans null → value, and
because the attribute is `RequiresReplace`, the next apply reissues the
certificate and revokes the original.

- [x] Make `csr_content` `RequiresReplaceIf`: skip the replacement when prior
      state holds no CSR and the CSR's public key equals the key in
      `certificate_content` (`x509.ParseCertificateRequest` against
      `x509.ParseCertificate`, comparing the public key info). The change is
      then recorded in place, and `Update` already carries the issued
      certificate forward.
- [x] A CSR generated later from the same private key matches too, since only
      the public key is compared.
- [x] A key mismatch still replaces, but the plan warns that the CSR comes
      from a different key (from `csrRequiresReplace`), so it isn't mistaken for
      the old bug.
- [x] After adoption, `early_renewal_hours` renews as usual. The successor is
      issued from the stored CSR, so it reuses the same key; say so in the
      code-signing guide.
- [x] Unit tests for the key comparison and the replacement rule, and
      `TestAccCertificateResource_adoptByCSR`.
- [x] Run `TestAccCertificateResource_adoptByCSR` against the live API
      (2026-11-25, passed).

### 2b. Clearer certificate note in the export (CLI 0.3.3)

- [x] Reword the `EXPORT_NOTES.md` note on each certificate: it is read through
      a data source, so Terraform won't renew it, and `early_renewal_hours`
      acts only on an `apple_certificate` Terraform owns. To hand it over,
      import it as `apple_certificate` with `csr_content` from the same private
      key (2a), then point profiles at the resource's `id`.

### 2c. Per-app scoping for `--app` (CLI 0.4.0)

Today `--app` filters only the listing, products and TestFlight. Signing and
team are always exported for the whole account, so `--app com.acme` still
writes every Bundle ID, device, merchant ID and user.

Shape:

```
apple terraform export --out DIR [--app APP]... [--only PART]... [--list] [--force] [--json]
```

| Part (`--only`) | Scope | Written as | Under `--app` |
|---|---|---|---|
| `listing` | app | resources | yes |
| `products` | app | resources | yes |
| `testflight` | app | resources | yes |
| `bundle-ids` (with capabilities) | app | resources | yes |
| `profiles` | app | resources | yes |
| `certificates` | referenced | data sources, always | only those the profiles use |
| `devices` | account | resources | data sources, only those the profiles use |
| `merchant-ids`, `pass-type-ids` | account | resources | only when named in `--only` |
| `users`, `invitations` | account | resources | only when named in `--only` |

Aliases keep today's commands working: `signing` = bundle-ids, profiles,
certificates, devices, merchant-ids, pass-type-ids; `team` = users,
invitations; `app` = listing.

- [x] An app owns its own Bundle ID and every one under it (`com.acme.*`),
      except one that is another app record's own Bundle ID
      (`com.acme.staging` goes with that app, not as an extension). This needs
      one `GetApps` call even under `--app`.
- [x] Bundle IDs that look related but sit outside the prefix
      (`com-acme-widget`) are listed in `EXPORT_NOTES.md` as unclaimed, not
      guessed at.
- [x] Profiles are matched through `GetProfileLinkages`, which the export
      already calls per profile.
- [x] Referenced devices are written as `data.apple_devices` with
      `udid_pattern = "^<udid>$"`. When `devices` is named in `--only`,
      profiles refer to the `apple_device` resources instead.
- [x] Defaults: without `--app` and `--only`, the whole account, unchanged.
      With `--app` alone, the app parts plus referenced certificates and
      devices. An explicit `--only` always wins, so
      `--app com.acme --only users` exports only users.
- [x] Files: under `--app`, signing goes in `<bundle_id>_signing.tf` beside
      `<bundle_id>.tf`, `_products.tf` and `_testflight.tf`. A certificate
      shared by two apps is written once. A whole-account export keeps
      `signing.tf` and `team.tf` as they are, so the golden output only grows.
- [x] `--list` reads the account and prints what would be written, by app and
      part, plus referenced and unclaimed records, without writing anything
      (`--out` not required; `--json` gives the same as data).
- [x] `--help` and the generated CLI reference carry the full list of resource
      types per part, so what an export can contain is fixed and documented.
- [x] Golden output for a fake account with an extension, a staging app and a
      shared certificate; `make validate-examples` over it.

## 3. Verify everything against the live API

- [x] Move fenn-money to provider 0.9.0 and CLI 0.4.1 (2026-11-27). Its CI
      still installs CLI 0.3.3 through `setup-apple`'s default.
- [x] **`apple release submit`**: run by hand on fenn-money (CLI 0.3.0,
      2026-11-27) and the submission went through.
- [x] Run these on a scratch app, since fenn-money doesn't use them:
      `apple_bundle_id`, `apple_merchant_id`, `apple_pass_type_id`,
      `apple_beta_group_build`, `apple_beta_build_localization`,
      `apple_subscription_price`, `apple_subscription_introductory_offer(_schedule)`,
      `apple_ci_workflow` and its four data sources,
      `apple terraform export` (`TestAccExport_firstPlanChangesNothing`).
  - [x] 2026-11-29, provider 0.13.0, on the test app: every Bundle ID, Merchant
        ID and Pass Type ID test, `TestAccSubscriptionResource_completesMetadata`
        (the single price), every introductory offer test including the listing,
        the subscription group localization tests, `TestAccCiDataSources` and
        `TestAccExport_firstPlanChangesNothing`: 43 passed. The one failure,
        `TestAccMerchantIDResource_validation`, was the test expecting the old
        byte-count message after the switch to character counts; fixed and
        passing.
  - [x] `apple_app_store_version_phased_release` (2026-12-03): the test is
        blocked on the test app, which holds an unreleased 1.0, so Apple
        refuses a second version. fenn-money's 1.4.0 release on 1.0.0-rc.1 ran
        with it on instead, and `apple release phased status 1.4.0` on day 1
        of the rollout reported `ACTIVE`, day 1, no pause.
  - [x] `apple_ci_workflow` (2026-11-30): `TestAccCiWorkflowResource_basic`
        passed against fenn-money's staging app, connected to Xcode Cloud for
        it, with its default workflow disabled.
  - [x] `apple_beta_group_build` (2026-11-30): `TestAccBetaGroupBuildResource_basic`
        passed on Fenn Staging's build 2 (1.1.0), run once with
        `APPLE_TEST_APP_ID` and the build variables overridden. The test uses
        its own internal group with nobody in it.
  - [x] `apple_beta_build_localization`: covered by fenn-money's staging and
        production pipelines, whose `apple build wait --what-to-test` writes a
        note on every build through the same API calls. Its test is not run,
        because on a fenn build it would delete the German note.
  - [x] `apple screenshots capture`: removed for CLI 1.0.0 instead (2026-11-30).
        It only drove `xcrun simctl`, which a script does as well.
- [x] Every new resource from section 6 before it ships. Promotional offers
      and the introductory offers listing ran live on 2026-11-29, phased release
      on fenn-money's 1.4.0 rollout on 2026-12-03.
- [x] Settle the one remaining code-level unknown: whether Apple ever answers
      "last localization" 409 when deleting a subscription group localization.
      It does not for a group never submitted (2026-11-30): the only
      localization deletes cleanly, with or without a subscription in the
      group. `Delete` keeps tolerating the 409 in case an approved group
      differs, which would take a group through App Review to check.
- [x] Run `acceptance.yml` once per release. Last run: 2026-12-03 on the
      1.0.0 candidate (`main` plus the version-test skip, run 47067456721):
      162 passed, none failed, upgrade and import upgrade cases included. The
      App Store version tests and their upgrade cases now skip, naming the
      test app's unreleased 1.0 that makes Apple refuse a new version, rather
      than failing on its 409; fenn-money's releases cover those resources.
      The other skips are the tests guarded behind variables only the Keychain
      holds (builds, app pricing, testers, team members).
- [x] A "Last live run" column in `ACCEPTANCE_TESTING.md`, copied from the
      recorded runs (2026-11-27 to 2026-11-29). It found three failures whose
      fixes shipped in 0.11.0 without a passing run since
      (`TestAccAppPricePointsDataSource_basic`,
      `TestAccAppSettingsResource_contentRights`,
      `TestAccCertificateResource_basic`), and one open failure, fixed below.
- [x] Fix `TestAccSubscriptionPriceScheduleResource_basic` (2026-11-30). Before
      approval Apple refuses the initial-price `PATCH` when any price in it is
      dated, and accepts a dated price as its own `POST` once an initial price
      exists. The resource now sends dated prices that way.
- [x] Re-run the three tests fixed in 0.11.0 (2026-11-30): all passed.

## 4. Build what makes stability checkable

- [x] **Upgrade tests**: for each resource, apply with the previous release
      (`ExternalProviders`), then plan with the working tree, expecting an empty
      plan. Past regressions (profile import, `platform`,
      `has_access_to_all_builds`) were all of this kind. `TestAccUpgrade`
      covers every resource except `apple_device` and `apple_ci_workflow`,
      and a unit test keeps it that way.
- [x] Run `TestAccUpgrade` against the live API (November 27, 2026, from
      0.8.2): every case that applied planned nothing. The run found two bugs,
      fixed in 0.8.3: the in-app purchase version 500 and the age rating
      questions Apple requires on a new app. Repeat once per release.
- [x] The App Store version resources: no live test app needed. Their tests
      and upgrade cases need a test app that has shipped a release, because
      Apple will not create a second version while an unreleased first one is
      being prepared. Instead, fenn-money's releases 1.0.0 to 1.3.0 (October to
      November 2026, provider up to 0.9.0) created each version and its
      product page, review details and screenshots, attached the build and
      submitted it. None of those four resources has changed since 0.9.0.
      Phased release, the fifth, is covered by fenn-money's next release.
- [x] Upgrade tests for imports: import with the previous release, then plan
      with the working tree. The profile import regression was of this kind,
      and `TestAccUpgrade` only covers state written by an apply.
      `TestAccUpgradeImport` reuses every upgrade case. First run (2026-11-29,
      from 0.13.0): 23 passed and none found a regression; the five App Store
      version cases wait on the shipped test app, and eight skipped for want
      of their guard variables.
- [x] **Unit tests for create/read/update/delete code** that runs only against the
      live API today, through `httptest`, for the riskiest reconcilers:
  - [x] the subscription price schedule (read, import, delete, the error
        mapping) and the introductory offer schedule (every path, against a
        fake that keeps its offers between requests).
  - [x] the screenshot set (against a fake with the upload flow and the
        ten-screenshot limit), `apple_beta_tester` and `apple_user_invitation`.
- [x] **Schema audit before freezing** (0.10.0): one pass over all 64 types
      for naming, plan modifiers, defaults and descriptions. Fixed: the
      device ID that reissued profiles, the defaults that overwrote adopted
      values, the ignored `apple_profiles` `bundle_id` filter, the refused
      `DISABLED` device status, the exclusive filters, the Xcode Cloud data
      sources' missing standard attributes, and thin or incomplete
      descriptions. One rename: `in_app_purchase_version_id`. Kept on
      purpose: `apple_app_availability`'s `territory` and the three meanings
      of `bundle_id`, both following Apple's names, with descriptions that now
      say which is meant.
- [x] Check every `RequiresReplace` against Apple's update requests in the
      OpenAPI spec (4.6.1, 2026-11-29). All 92 replacing attributes are absent
      from their update request, or the resource has none, except
      `apple_bundle_id_capability.capability_type`, kept because Apple composes
      the capability's ID from its type. Every in-place attribute is a member of
      its update request and is sent, `false` and `0` included. Nothing to
      rename. Unmodelled update members, all additive: `gracRatingClassificationNumber`,
      `groupPurchaseInvitationMode`, `downloadable`, `multiSeatStatus`,
      `marketSettings`, `isLockedForEditing`. The spec cannot show rules Apple
      applies by state, such as a field frozen after approval.
- [x] **Compatibility policy** (`COMPATIBILITY.md`), covering the provider
      schema and import IDs, the CLI's flags, `APPLE_*` variables, exit codes and
      `--json` shapes, and the export's version-pin contract. State how long a
      deprecation lasts and how it is announced.
- [x] Bring `CLAUDE.md` up to date: the `ci` package (Xcode Cloud) and the
      `releasing` guide aren't described.

## 5. Distribution and project hygiene

- [x] **Publish to the OpenTofu Registry** as `ahmedosman00/apple`. OpenTofu
      resolves the address against `registry.opentofu.org`, where the provider
      wasn't listed. The signing key (opentofu/registry#6756) and the provider
      (opentofu/registry#6758) merged 2026-11-30, and the registry serves
      0.13.0. Later `v*` tags are picked up without another submission.
- [x] **Release as a draft and publish once every asset is attached**
      (`release.draft: true` in `.goreleaser.yml`, then `gh release edit
      --draft=false`), so neither registry ingests half a release.
- [x] Run the release job in a GitHub `release` environment that admits only
      `v*` / `cli-v*` tags (2026-11-29). The signing secrets stay repository
      secrets: the GPG key's passphrase is held only by `PASSPHRASE`, which
      can't be read back, so moving them waits for a new signing key.
- [x] `SECURITY.md` with a contact, and `CODEOWNERS`. Private vulnerability
      reporting, which `SECURITY.md` points to, enabled 2026-11-29.

## 6. Features that make it complete

Every 1.0 item here shipped in a 0.x release (the last in 0.13.0). Each new
resource came with a listing data source, an exporter or a recorded reason to
leave it out, an `introducedIn` entry and an example.

For 1.0, subscription offers:

- [x] **Promotional offers** (`apple_subscription_promotional_offer(s)`): the
      discounts an app presents to existing and lapsed subscribers, requested by
      `offer_code` with a server-computed signature. Apple's update request
      carries only the prices, so `prices` changes in place and everything else
      replaces. Read prices from the offer's own collection, since the include is
      capped at 50 and an offer priced everywhere would be truncated. Import by
      `<subscription_id>/<offer_code>` as well as the offer ID.
  - [x] Resource, listing data source, exporter (`introducedIn` 0.13.0),
        examples, `httptest` CRUD tests and an upgrade case.
  - [x] Run `TestAccSubscriptionPromotionalOfferResource_basic` against the live
        API (2026-11-29, passed). It found two things: an offer code takes only
        letters, digits, underscores and periods, and a price update must send
        every price inline, since Apple refuses one named by ID. A free offer's
        prices take a territory alone, and an offer needs an availability but
        no subscription price.
  - [x] A live run of a paid offer: `TestAccSubscriptionPromotionalOfferResource_paid`
        (2026-11-29, passed), a `PAY_AS_YOU_GO` offer in USA and GBR whose
        prices then change in place.
- [x] An `apple_subscription_introductory_offers` listing data source, the one
      piece of introductory offer coverage still missing. An implementation
      already exists under MPL-2.0 and can be ported rather than written: a
      required `subscription_id`, a `territories` filter sent to Apple as
      `filter[territory]`, an `offer_mode` filter applied in memory, and one
      record per territory (`id`, `territory_id`, `offer_mode`, `duration`,
      `number_of_periods`, `price_point_id`, `start_date`, `end_date`,
      `target_subscription_plan_type`), ordered by territory then start date.
      Read it through the existing `GetSubscriptionIntroductoryOffers`. Bring it
      in line with the other listing data sources on the way in: the filters
      in `filters.go` with table tests, `limit` / `sort_by` / `sort_order`,
      `total_count` / `filtered_count`, and no `last_updated`.

Also for 1.0:
- [x] Phased release (`appStoreVersionPhasedReleases`): a setting on most
      releases.
- [x] Price point equalizations for apps and in-app purchases
      (`/v3/appPricePoints/{id}/equalizations`,
      `/v1/inAppPurchasePricePoints/{id}/equalizations`):
      `apple_app_price_point_equalizations` and
      `apple_in_app_purchase_price_point_equalizations`. Both price schedules
      already equalize their base territory, so these report what that charges
      and give the IDs to pin as manual prices.

After 1.0 (additive, so they don't block it). Win-back offers, offer codes and
export compliance were 1.0 items until 2026-11-29, when the next release was
set to be 1.0: shipping them first would have meant another 0.x release, and
shipping them in 1.0 would have put untried code under the compatibility
promise.

- **Win-back offers** (`apple_subscription_win_back_offer(s)`): eligibility
  (paid tenure, months since lapsing, wait between redemptions), dates,
  priority and promotion change in place; prices, mode, duration and
  identifiers replace, with a new offer ID, since Apple treats one as used
  once it has been. Apple creates them only for an approved subscription, so
  the live test needs one.
- **Offer codes** (`apple_subscription_offer_code`, `_custom_code`,
  `_one_time_use_code`, and data sources for the codes and the one-time-use
  code values).
- Export compliance in the CLI: `build verify` checks
  `ITSAppUsesNonExemptEncryption`, or a command sets
  `usesNonExemptEncryption` on a build. Today it is a manual step that parks
  the version in `WAITING_FOR_EXPORT_COMPLIANCE`.
- Custom product pages, in-app events, app preview videos, sandbox testers,
  Game Center, App Clips.

## 7. Redesign the documentation

The current docs are generated from schema descriptions plus three guides
(`getting-started`, `code-signing`, `releasing`). That makes them a reference
of 65 pages that vary from 62 to 499 lines, without a path through them.
Problems:

- **No index template.** `docs/index.md` is the provider's `MarkdownDescription`.
- **The CLI isn't on the Registry.** Its reference lives in `cli/docs/` as
  cobra output, and nothing on the Registry ties a resource to the CLI command
  that completes it (build upload, submit, signing install).
- **The "why" is scattered.** Apple's behaviour (adopt-on-create, prerequisites
  such as availability before price, irreversible deletes) is spread across
  long attribute descriptions instead of a consistent place on each page.
- **No task-oriented guides** for most of what the provider is for.

Plan:

- [x] `templates/index.md.tmpl`: what it manages, what it deliberately doesn't
      (no `apple_app`, App Privacy, submission as an event), and a map of
      guides.
- [x] Guides organised by job: Getting started · Code signing (match replacement) ·
      App Store listing (deliver replacement) · Pricing in every storefront ·
      Subscriptions and offers · TestFlight (pilot replacement) · Team and
      access · Releasing with the CLI · Adopting an existing account
      (`terraform export`) · Migrating from fastlane · Using with OpenTofu ·
      Troubleshooting (Apple error text → cause → fix, starting with the 409s
      already mapped). Written: Getting started, Code signing, App Store
      listing, Pricing in every storefront, Subscriptions and offers,
      TestFlight, Team and access, Releasing, Adopting an existing account,
      Migrating from fastlane, Using with OpenTofu, Troubleshooting. EAS is out
      of scope for the migration guide.
- [x] A fixed structure for every resource page, via `templates/resources/`
      where the generated page isn't enough: what it is at Apple · lifecycle
      (real create/delete, or adopts and drops) · prerequisites · example ·
      schema · import · pitfalls. Move the long Apple explanations out of
      attribute descriptions and into that structure. All 43 resources have
      one, `docs_test.go` keeps it that way, and resources and data sources are
      grouped by area in the Registry's sidebar. Resource descriptions are now
      one paragraph; the attribute descriptions that repeated the page or
      recorded implementation history were trimmed.
- [x] A CLI reference landing page with one page per command group, linked
      from the guides: `guides/cli` and six `guides/cli-<group>` pages,
      generated from the commands by `gen-docs --registry`.
- [x] A rewritten README: a short pitch, a 60-second example, links to the
      guides.
- [x] Decide whether the Registry is enough or the project wants a docs site
      (2026-12-01): the Registry is enough. It renders the guides, the CLI
      reference and every resource page from one source, and both registries
      pick them up with each release. A site would add hosting and a second
      render to keep in step. Revisit if the docs outgrow the Registry's
      layout.

## 8. Release 1.0

- [x] Sections 1–5 done.
- [x] Section 6's 1.0 items shipped in a 0.x release first (0.13.0,
      2026-11-29). The next release is 1.0.
- [x] One release candidate used by fenn-money for a full release cycle (TestFlight
      → submit → live) with no manual fixes, with
      `apple_app_store_version_phased_release` turned on and `apple release
      phased status` run during the rollout. Done with fenn-money 1.4.0 on
      1.0.0-rc.1 (2026-12-03): rolling out, `phased status` reported `ACTIVE`
      on day 1. Its one problem, a perpetual CHN price diff, is fixed for
      1.0.0 without an rc.2.
- [ ] Release provider 1.0.0 and CLI 1.0.0 together, with `MinProviderVersion`
      and the export pin moved to `>= 1.0.0, < 2.0.0`.
