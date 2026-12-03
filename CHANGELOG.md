## 1.0.0 (December 3, 2026)

The first stable release. The schema is the one 0.13.0 shipped, and from here
on [`COMPATIBILITY.md`](COMPATIBILITY.md) holds for every 1.x release: nothing it lists is
removed before 2.0.0, and anything deprecated in 1.x keeps working until then. The changes since 0.13.0 are below; they include the one
fix 1.0.0-rc.1 already carried.

1.0.0-rc.1 went through a full App Store release cycle on a production app
first, with phased release on. The one bug it found, a price diff on
`apple_subscription_price_schedule` that no configuration could clear, is
fixed here.

NOTES:

* **Examples and guides pin `~> 1.0`**, and `apple terraform export` (CLI
  1.0.0) pins `>= 1.0.0, < 2.0.0`. A configuration pinning `~> 0.1` does not
  install 1.0.0: change the constraint to `~> 1.0`.

DOCUMENTATION:

* **`apple_app_store_version_phased_release` gives Apple's rollout schedule**:
  the share of users with automatic updates each of the seven days reaches,
  and the 30-day limit on pausing.

BUG FIXES:

* **`apple_subscription_price_schedule` no longer plans to remove a price
  it cannot remove.** After approval, a price in a territory the
  configuration does not name stays at Apple, since a live price can only be
  superseded. The refresh still read it into state, so every plan showed it
  being removed and every apply warned "Prices Left In Place". That included a
  territory taken off the subscription's availability, which Apple keeps a
  price for anyway. A refresh after approval now reads only the territories
  the configuration names. Before approval, when the next write would remove
  such a price, the plan still shows it.
* **`apple_app_store_version` no longer asks Apple to delete a released
  version.** Changing `version_string` after a release replaces the version,
  and the destroy half sent a `DELETE` Apple refused with four reasons, which
  the provider then reported as a long warning. It now reads the version's
  state first and keeps a released version with a one-line warning, "Released
  App Store Version Kept". A version still being prepared is deleted as
  before.
* **`apple_subscription_availability` explains a refused territory
  removal.** Apple lets only the Account Holder remove a territory from a
  subscription that is for sale, and answers an API key with a 409. The
  error is now "Territory Removal Needs the Account Holder", saying to remove
  it in App Store Connect as the Account Holder or keep it in
  `available_territories`.
* **`apple_subscription_price_schedule` can schedule a price change before
  the subscription is approved.** A price with a `start_date` on a
  subscription not yet approved failed with HTTP 409 "An error occurred while
  processing the pricing information", because the prices went out in one
  request that Apple refuses whenever any of them is dated. The undated
  prices still go out together. Each dated price is now sent on its own
  afterwards, and a dated price removed from the configuration is deleted.

## 1.0.0-rc.1 (December 1, 2026)

The release candidate for 1.0.0, to be run through one full App Store release
cycle before the stable release. The schema is the one 1.0.0 will freeze, and
it is unchanged since 0.13.0. Terraform only installs a pre-release when the
version is named exactly: `version = "1.0.0-rc.1"`.

BUG FIXES:

* **`apple_subscription_price_schedule` can schedule a price change before
  the subscription is approved.** A price with a `start_date` on a
  subscription not yet approved failed with HTTP 409 "An error occurred while
  processing the pricing information", because the prices went out in one
  request that Apple refuses whenever any of them is dated. The undated
  prices still go out together. Each dated price is now sent on its own
  afterwards, and a dated price removed from the configuration is deleted.

## 0.13.0 (November 29, 2026)

FEATURES:

* **New resource: `apple_subscription_promotional_offer`.** A discount an app
  presents to existing or lapsed subscribers, requested by `offer_code`. One
  offer covers every territory in `prices`, each with its own price point, or
  none for a free offer. `offer_code` takes letters, digits, underscores and
  periods, which Apple enforces and the plan now checks. `prices` changes in
  place; every other attribute forces replacement, because Apple's update
  request carries only the prices. Prices are read from the offer's own collection, so an offer sold
  in every storefront is not cut off at 50. Import by the offer ID or by
  `<subscription_id>/<offer_code>`.
* **New data source: `apple_subscription_promotional_offers`.** Lists a
  subscription's promotional offers with their prices. `territories` is sent to
  Apple as a filter, `name_pattern`, `offer_code` and `offer_mode` are applied
  in memory, and the usual `limit`, `sort_by` and `sort_order` apply.

## 0.12.0 (November 29, 2026)

FEATURES:

* **New data source: `apple_subscription_introductory_offers`.** Lists a
  subscription's introductory offers, one record per offer with its territory,
  mode, duration, periods, price point and dates. `territories` is sent to
  Apple as a filter, `offer_mode` is applied in memory, and the usual `limit`,
  `sort_by` and `sort_order` apply, ordered by territory then start date by
  default.
* **New resource: `apple_app_store_version_phased_release`.** Releases a
  version over seven days to users with automatic updates. The resource's
  presence is the setting; Apple's rollout `state`, `start_date`,
  `current_day_number` and `total_pause_duration` are read-only, so Apple
  moving the rollout on is never a diff. Destroy turns phased release off
  before the rollout starts and leaves a started one alone. Import by the
  version ID. `examples/app-listing` gains a `phased_release` variable.

## 0.11.0 (November 29, 2026)

FEATURES:

* **New data sources: `apple_in_app_purchase_price_point_equalizations` and
  `apple_app_price_point_equalizations`.** Given one base price point, each
  reads the price point Apple considers equivalent in every other territory,
  as `apple_subscription_price_point_equalizations` already did for
  subscriptions, with a `price_point_ids` map from territory code to price
  point ID. An in-app purchase or app price schedule already equalizes its base
  territory by itself, so these are for seeing what that charges, and for
  pinning those prices as manual ones, which stay put when Apple adjusts
  equalized prices for exchange rates or taxes.

BUG FIXES:

* **A plan straight after changing `apple_app_settings` no longer shows the
  change undone.** Apple's reads of an app record lag its writes by a few
  seconds, so a refresh right after an apply, such as a CI drift check, read
  the old `content_rights_declaration` and planned to set it again. The write
  now waits briefly until Apple's reads catch up.
* **Importing an `apple_certificate` by display name no longer adopts the
  wrong certificate.** Apple derives the display name from whoever the
  certificate was issued to, so a team's certificates usually share one, and
  import took whichever Apple listed first. A name that several certificates
  carry is now refused, with their serial numbers.
* **`apple_certificate` and `apple_bundle_id` can be imported by Apple's ID.**
  Import recognised Apple's ID only by a `cert-` or `bundle-` prefix or a
  length over fifty characters, which no Apple ID has, so the documented ID
  form failed with "not found".
* **`apple_user_invitation` no longer resends an imported invitation that
  allows provisioning.** `provisioning_allowed` defaulted to `false` and forces
  replacement, so a configuration that left it out cancelled the invitation and
  emailed the person a new one. Leaving it unset now keeps the answer Apple
  holds; a new invitation still starts at `false`.
* **The three availability resources keep Apple's
  `available_in_new_territories` when it is left unset.** It defaulted to
  `true` on `apple_app_availability`, `apple_subscription_availability` and
  `apple_in_app_purchase_availability`, so an imported availability holding
  `false` planned an update that posts a new record. A new availability is still
  created with `true`. A test now fails on any default on a resource that can
  be imported, which is how these four were found.
* **Device names and Merchant ID display names are limited to 64 characters,
  not 64 bytes.** A name with a curly apostrophe, as iPhones name themselves,
  or an accented letter was refused before reaching the limit.
* **`customer_price` finds the free app price point again.** The filter on
  `apple_app_price_points`, `apple_in_app_purchase_price_points` and
  `apple_subscription_price_points` compared strings exactly, and Apple now
  reports the free point as `0.0`, so `customer_price = "0"` matched nothing
  and a free app could not be priced as documented. Prices are now compared as
  numbers, so `0`, `0.0` and `9.90` match however Apple formats them, while
  `9.9` still never matches `9.99`.

## 0.10.0 (November 27, 2026)

BREAKING CHANGES:

* **`apple_in_app_purchase_localization.version_id` is now
  `in_app_purchase_version_id`.** It is the in-app purchase version the
  localization was written into, and `version_id` read as though it were an
  App Store version, which every other resource calls `app_store_version_id`.
  The attribute is computed, so only a configuration that references it needs
  changing. Existing state upgrades without an error, and the next refresh
  fills in the new attribute.

BUG FIXES:

* **Renaming an `apple_device` no longer reissues the profiles that list it.**
  The device's `id` was planned as unknown on any update, and
  `apple_profile.devices` forces replacement, so every profile listing the
  device planned a reissue. A test now checks that every resource's `id`
  keeps its state on an update, apart from the few whose ID Apple changes on
  every write.
* **`apple_user` no longer revokes provisioning access nobody configured.**
  `provisioning_allowed` defaulted to `false`, and the resource adopts a
  member already on the team, so a configuration that left it out turned
  provisioning off for anyone who had it. Leaving it unset now keeps the
  member's current answer.
* **`apple_subscription` and `apple_in_app_purchase` keep Apple's
  `family_sharable` when it is left unset.** It defaulted to `false`, so an
  imported product that Apple shares with families planned a change Apple
  refuses, since family sharing cannot be turned off once on. A new product
  still starts at `false`, Apple's own default.
* **`apple_profiles` applies its `bundle_id` filter.** It was accepted and
  ignored, so every profile in the account came back, and each reported an
  empty `bundle_id`. The filter now takes Apple's ID or the identifier, such as
  `com.example.app`, and each profile reports the Bundle ID it was issued for.
  Both cost one request per profile. `certificates` and `devices` are still not
  read, and their descriptions now say so.
* **`apple_devices` accepts `status = "DISABLED"`**, the status every
  destroyed `apple_device` is left in. The filter refused it, so disabled
  devices could not be listed.
* **`apple_bundle_ids` and `apple_certificates` refuse a singular filter
  beside its plural.** Their descriptions have always said `platform` and
  `platforms`, and `certificate_type` and `certificate_types`, cannot be used
  together, but nothing enforced it: both were applied, so a Bundle ID or
  certificate had to match each. Setting both is now an error at plan time
  naming the two attributes. A value not known until apply is checked once it
  is known.

ENHANCEMENTS:

* **The Xcode Cloud listing data sources take `name_pattern`, `sort_by`,
  `sort_order` and `limit`, and report `total_count` and `filtered_count`**,
  like every other listing data source. On `apple_ci_xcode_versions` and
  `apple_ci_mac_os_versions`, `sort_by = "version"` compares numerically, so
  `sort_order = "desc"` with `limit = 1` returns the newest version. Without
  `sort_by`, records keep Apple's order, as before.
* Fuller descriptions for `apple_ci_workflow`, the Xcode Cloud data sources,
  `apple_devices` and `apple_profiles`. Every valid capability type and App
  Store version state is now listed, generated from the same lists the
  validators use. The `bundle_id` attributes say whether they take Apple's ID
  or the `com.example.app` identifier.

## 0.9.0 (November 27, 2026)

ENHANCEMENTS:

* **`apple_app_age_rating_declaration`: `shared_location` and
  `dating_and_relationships`.** Apple added both questions to the age rating
  questionnaire, and App Store Connect asks every app to answer them by
  January 15, 2027, or sooner when another answer in that section changes.
  Like the other answers they are optional and computed, so leaving them out
  keeps whatever Apple holds. `apple terraform export` writes them when
  Apple has an answer.

## 0.8.3 (November 27, 2026)

BUG FIXES:

* **`apple_in_app_purchase_localization` no longer fails when it is created
  alongside the purchase's price schedule and availability.** Terraform applies
  the three together, and Apple answers the in-app purchase version the
  localization needs with HTTP 500 "An unexpected error occurred" when its
  create overlaps the other two writes. It creates nothing when it does. The
  provider now looks for an editable version and retries the create, up to
  three attempts, so a version Apple did create is adopted rather than
  duplicated.

* **`apple_app_age_rating_declaration` says which questions are missing on a
  new app.** Apple now refuses a write to a declaration that has never been
  answered unless it answers every question, with one HTTP 409 per question
  in Apple's own attribute names. The provider now reports this as one error
  that lists the Terraform attributes to set. If Apple asks for a question
  this provider version has no attribute for, the error says to answer it in
  App Store Connect. Once a question has been answered, leaving it out of the
  configuration still keeps Apple's answer.

## 0.8.2 (November 25, 2026)

BUG FIXES:

* **An imported `apple_certificate` can be given its CSR without being
  reissued.** Apple does not return the CSR a certificate was issued from, so
  an import records `csr_content` as null. Setting it in configuration then
  planned a replacement, which revokes the certificate. Now a CSR whose public
  key matches the certificate's is recorded in place, the original or one
  generated later from the same private key. A CSR from a different key still
  replaces the certificate, and the plan warns that the keys differ. Once
  adopted, `early_renewal_hours` renews the certificate from that CSR, so the
  successor keeps the same key.

## 0.8.1 (November 25, 2026)

BUG FIXES:

* **`apple_subscription_price_schedule` can change the price of an approved
  subscription.** It always sent the replace-all `PATCH /v1/subscriptions/{id}`,
  which Apple reads as an initial price and refuses once the subscription is
  approved, with HTTP 409 "Initial price cannot be created again after
  subscription is approved". The resource now reads the subscription's state
  first. Before approval it still sends the `PATCH`. After approval it sends one
  dated `POST /v1/subscriptionPrices` for each territory whose price differs
  from the one in effect, and deletes a scheduled change the configuration no
  longer names. A territory left out of the configuration keeps its price,
  since a live price can't be withdrawn, and the apply warns about it.
  An unset `start_date` on a change is sent as three days from today (UTC),
  because Apple refuses an undated change and needs one to two days' notice.
  A new price point needs `territory_id`, unless Apple already lists a price at
  it.
* **`apple_subscription_price_schedule` reads the price, not its history.**
  Apple lists ended and preserved price records beside the current one. Only
  the latest-starting record of each territory that isn't preserved is adopted
  now, and a price changed in App Store Connect takes the form of the price it
  replaced, so the plan shows only the change of price point.
* **An unset `plan_type` no longer plans an update forever.** Apple reports
  `UPFRONT` on the ordinary price, and a price adopted from Apple was recorded
  as `plan_type = "UPFRONT"` against a configuration that left it unset.
* The `plan_type` descriptions of `apple_subscription_price_schedule` and
  `apple_subscription_price` called `MONTHLY` the recurring price. The ordinary
  price is `UPFRONT` (leave `plan_type` unset). `MONTHLY` is Apple's
  monthly-payment plan on a longer commitment.

## 0.8.0 (November 12, 2026)

FEATURES:

* **Xcode Cloud workflows: `apple_ci_workflow`.** Manages a workflow's
  actions, start conditions and Xcode and macOS versions (#11). The product
  and its repository connection have to exist in Xcode Cloud already. Four
  data sources supply the IDs a workflow refers to:
  `apple_ci_products`, `apple_scm_repositories`, `apple_ci_xcode_versions`
  and `apple_ci_mac_os_versions`. Post-actions and environment variables are
  not managed, because Apple's API does not expose them: TestFlight
  distribution, notifications and environment variables stay in Xcode or App
  Store Connect. Import is the workflow ID.

* **`apple_subscription_introductory_offer`.** Introductory offers on an
  auto-renewable subscription: a free trial, a reduced price per period, or a
  reduced price paid once, one territory per resource (#14).

  ```terraform
  resource "apple_subscription_introductory_offer" "trial" {
    subscription_id   = apple_subscription.pro_monthly.id
    territory_id      = "USA"
    offer_mode        = "FREE_TRIAL"
    duration          = "ONE_WEEK"
    number_of_periods = 1
  }
  ```

  Apple keeps one offer per territory, so an offer in every storefront is a
  `for_each` over `data.apple_territories.all.ids`. The subscription needs an
  `apple_subscription_availability` first, though it doesn't have to list the
  offer's territory. `price_point_id` is required for the two paid modes and
  rejected for a free trial, at plan time.
  Only `end_date` changes in place; any other change replaces the offer.
  Import is `<subscription_id>/<offer_id>`.

* **`apple_subscription_introductory_offer_schedule`.** Every introductory
  offer of a subscription in one resource, the way
  `apple_subscription_price_schedule` holds every price. New offers are created
  in a single request, which is the practical way to offer a trial in all 175
  storefronts. Removing an offer deletes it, and changing an `end_date` updates
  it in place. Import is the subscription ID, and a subscription that already
  has offers has to be imported: creating the resource over them is refused,
  because the write would delete the ones the configuration doesn't match. Do
  not manage the same subscription with both offer resources: the schedule
  removes any offer it does not list. `apple terraform export` writes a
  schedule for every subscription that has offers.

ENHANCEMENTS:

* **Provider: `max_retries` and `request_timeout`.** `max_retries` (default
  `4`, `0` to turn retries off) and `request_timeout` (default `30s`, per
  attempt) can be set in the provider block or through
  `APPLE_APP_STORE_CONNECT_MAX_RETRIES` and
  `APPLE_APP_STORE_CONNECT_REQUEST_TIMEOUT`.

BUG FIXES:

* **The provider is built with Go 1.26.11.** Go 1.26.10's `net/http` carries
  GO-2026-6859, and every request the provider makes to App Store Connect and
  Apple's upload hosts goes through it. Building from source now needs Go
  1.26.11 or later.

* **`apple_subscription_localization` accepts App Store Connect's own
  limits.** `name` was capped at 30 characters and `description` at 45, but
  App Store Connect allows 35 and 55 for a subscription's display name and
  description, so a configuration holding a localization made in the web UI
  failed validation at plan time, including the first plan after an import.
  The 45-character limit is the in-app purchase
  one; `apple_in_app_purchase_localization` keeps it.

* **Transient App Store Connect failures no longer fail the run.** Apple
  answers an occasional request with a 500, or stalls it past the 30-second
  timeout, and every such failure failed the whole plan or apply — on a
  configuration of a dozen or more resources, most runs, and an initial import
  worst of all. Reads, updates and deletes are now retried with backoff on
  `429`, `500`, `502`, `503`, `504`, a timeout or a dropped connection, and
  `Retry-After` is honoured. A request that creates something is retried on
  `429` only, because a 500 or a timeout may arrive after Apple created the
  record and repeating it would create a second one. `401` and other client
  errors are never retried.
  
* **Importing an external `apple_beta_group` no longer plans its replacement.**
  Apple ignores `has_access_to_all_builds` on an external group and reports it
  as null, whatever the group was created with, so an imported external group
  held null against a configuration saying `true` -- and the attribute forced
  replacement, which would delete the group, its testers' access and its
  public link. It now replaces only an internal group; on an external one the
  change is recorded in place.

* **An `apple_profile` import reports why it failed.** The import looked a
  profile up by ID and, on any error, tried the import ID as a name instead,
  so a 500 or a credentials failure was reported as "profile with name ...
  not found" -- blaming an ID that was correct. It now tries the name only
  when Apple answers the ID with a 404, which is how it answers a name.

* **`apple_app_availability` updates storefronts in place.** A change was
  sent as a new availability record meant to supersede the old one. Existing
  storefronts are now updated through
  `PATCH /v1/territoryAvailabilities/{id}` (#12). Apple's API cannot change
  `available_in_new_territories` on an existing record, so change that setting
  in App Store Connect before applying.

* **`apple_app_availability` can be created on an app that never had one.**
  Apple answers such an app with a 404 rather than an empty record, and the
  first apply failed instead of creating the availability (#17).

* **`apple_app_info_localization` adopts a locale Apple already added.**
  Creating a version localization in a new language can make Apple add the
  same language to the editable AppInfo, so the first apply with a new language
  failed with "App Info Localization Already Exists" and asked for an import.
  Create now updates the existing record to match the configuration instead,
  as `apple_app_store_version_localization` does, and an update clears an
  attribute removed from the configuration rather than leaving Apple's value.

* **Importing an `apple_profile` no longer plans its reissue.** The import
  recorded an empty `bundle_id`, `certificates` and `devices`, all of which
  force replacement, so the first plan after any profile import destroyed it
  and issued a new one. They are now read from the profile's relationships.

* **Importing `apple_app_settings` keeps the app's URLs.** `accessibility_url`
  and the four `subscription_status_url*` attributes were left null on
  import, so the first plan proposed writing back values Apple already held.

* **Importing an `apple_subscription` keeps its `review_note`**, as importing an
  `apple_in_app_purchase` already did.

## 0.7.0 (October 19, 2026)

FEATURES:

* **`apple_beta_group_build`.** Gives one TestFlight group one build — what a
  group without `has_access_to_all_builds` needs before its testers can install
  anything.

  ```terraform
  resource "apple_beta_group_build" "release_candidate" {
    group_id            = apple_beta_group.release_candidates.id
    build_number        = var.build_number
    pre_release_version = var.marketing_version
  }
  ```

  The build is named by the numbers a pipeline already has, and the app is read
  from the group. Like `apple_beta_tester` it is a linkage: destroying it takes
  the build off the group and leaves the build alone, and changing
  `build_number` swaps one build for the next. Apple refuses a build that is
  still processing, and the error says which state it is in. For an external
  group, beta review submission is still done in App Store Connect.

  Import is `<group_id>/<pre_release_version>/<build_number>`.

## 0.6.0 (October 18, 2026)

ENHANCEMENTS:

* **Cutting the next version is a plain `terraform apply`.** Changing
  `version_string` on a released `apple_app_store_version` used to fail, since
  Apple will not rename a shipped version, and releasing again needed a
  `terraform state rm` of the version, its localizations, review detail and
  screenshot sets. A released version is now replaced instead: the shipped one
  is dropped from state and left untouched at Apple, and the next is created.
  `apple_app_store_version_localization` and `apple_app_screenshot_set` check
  the version before deleting, and drop a released version's records from
  state without trying; with the review detail, they adopt the copies Apple
  starts the new version with. A version still being prepared, or rejected, is
  renamed in place as before, and one in review still fails until it is
  withdrawn.

BUG FIXES:

* **`apple_app_store_version_localization` adopts the copy Apple starts a new
  version with.** Every version after the first begins with the previous
  version's localizations, so creating one failed with "already has a
  localization" and the release stopped halfway, needing a `terraform import`
  per locale. `Create` now finds the existing localization for `locale` and
  updates it to match the configuration, the way `apple_app_screenshot_set`
  adopts its set.

* **Removing an attribute from `apple_app_store_version_localization` clears
  it.** An attribute left out of the configuration was omitted from the
  `PATCH`, so Apple kept the old text and the apply failed with an
  inconsistent result. It is now sent as `null`, on update and when adopting.

* **`apple_beta_tester` can put someone who tests one app in another app's
  group.** Apple keeps a separate tester record per app for the same address,
  and the provider looked the address up across the whole account, so it could
  link another app's record, which Apple refuses with a 409, "Tester(s) cannot
  be assigned". The lookup now asks for the group's app only, and creates that
  app's record when there is none.

* **Importing an `apple_bundle_id` no longer plans its replacement.** Import
  records the platform Apple reports, which is `UNIVERSAL` for every Bundle ID,
  so a configuration saying `IOS` planned to destroy and recreate the App ID.
  `platform` now replaces only when state holds something other than
  `UNIVERSAL`; from `UNIVERSAL` the configured value is recorded in place, and
  `Update` makes no API call when nothing but the platform changed.

NOTES:

* **The capability examples only use settings Apple accepts.** Apple's
  `CapabilitySetting.key` has three values -- `ICLOUD_VERSION`,
  `DATA_PROTECTION_PERMISSION_LEVEL` and `APPLE_ID_AUTH_APP_CONSENT` -- and the
  examples sent `ICLOUD_SERVICES`, `APP_GROUPS`, `APPLE_PAY_IDENTIFIERS`,
  `ASSOCIATED_DOMAINS` and `WALLET_PASS_TEAM_ID`, which Apple rejects. The
  `settings` description lists the three, and says plainly that iCloud
  containers, App Groups and Merchant IDs are assigned to an App ID in the
  Developer portal: the App Store Connect API has no field for any of them.

## 0.5.0 (October 16, 2026)

FEATURES:

* **`apple_app_screenshot_set`.** Manages the product page screenshots for one
  device size in one language, in order, from local image files.

  ```terraform
  resource "apple_app_screenshot_set" "iphone_67" {
    app_store_version_localization_id = apple_app_store_version_localization.en.id
    screenshot_display_type           = "APP_IPHONE_67"
    screenshots = [
      "screenshots/en-US/iphone67/01-home.png",
      "screenshots/en-US/iphone67/02-reports.png",
    ]
  }
  ```

  Files are tracked by their MD5, computed at plan time and compared with the
  checksum Apple records: editing an image uploads it again, reordering or
  renaming files uploads nothing, and a screenshot changed by hand in App Store
  Connect shows as drift. An existing set — including the copy Apple starts a
  new version with — is adopted rather than duplicated.

* **`apple_subscription_review_screenshot` and
  `apple_in_app_purchase_review_screenshot`.** The image App Review is shown of
  a subscription or a one-time purchase. One per product; a changed file
  replaces it.

* **`examples/app-listing` manages screenshots** through a new `screenshots`
  variable (locale → display type → image paths). App preview videos remain
  manual and stay in `remaining_manual_steps`.

NOTES:

* Image bytes never travel over the API client. Apple answers each upload
  reservation with presigned URLs on its asset storage hosts, and the file parts
  are sent there through a separate HTTP client with its own transport and a
  five-minute timeout, carrying only the headers Apple specified — never the App
  Store Connect token. After the commit the provider polls briefly for Apple's
  processing result, so an image with the wrong dimensions fails the apply with
  Apple's reason instead of appearing as a broken image later; the rejected
  upload is deleted.

BUG FIXES:

* **Omitting an Optional+Computed attribute no longer forces a replacement.**
  `RequiresReplace` ran before `UseStateForUnknown` on
  `apple_beta_group.is_internal_group`,
  `apple_beta_group.has_access_to_all_builds`,
  `apple_subscription_price.territory_id`, `apple_subscription_price.plan_type`
  and `apple_user_invitation.all_apps_visible`. It compared an unknown planned
  value with state, so renaming a beta group without restating
  `is_internal_group` planned its destruction. A unit test now checks the order
  on every resource. Fix and test from MathGaps's fork.
* **The provider is built with Go 1.26.9, `golang.org/x/net` v0.61.0 and
  `google.golang.org/grpc` v1.84.0**, clearing the known vulnerabilities that
  `govulncheck` reported as reachable from the provider: in the standard
  library's `net/http`, HTTP/2 and `crypto/tls`, in `x/net`'s HTTP/2, and in
  gRPC (GO-2026-6443). Building from source now needs Go 1.26.9 or later.

## 0.4.1 (September 23, 2026)

BUG FIXES:

* **`apple_beta_tester` no longer fails every apply with "The parameter
  'filter[email]' can not be used with this request".** Apple accepts
  `filter[email]` on the account-wide `/v1/betaTesters` and refuses it with a
  400 on the group's own `/v1/betaGroups/{id}/betaTesters`, which is the
  collection the resource has to ask: the question is membership, not
  existence. Every create and every read sent it, so no tester could be added
  to a group at all. The provider now walks the group's collection and matches
  the address in memory — which it already did, case-insensitively; the filter
  was only ever a narrowing. For a large external group this costs pages rather
  than one request, and Apple offers no server-side membership lookup here.

## 0.4.0 (September 22, 2026)

FEATURES:

* **`apple_user`, `apple_user_invitation` and `apple_users`.** Manages who is on
  your App Store Connect team and what they can do — the Users and Access page,
  as configuration.

  ```terraform
  resource "apple_user_invitation" "new_hire" {
    email      = "ada@example.com"
    first_name = "Ada"
    last_name  = "Lovelace"
    roles      = ["DEVELOPER"]

    provisioning_allowed = true
  }

  resource "apple_user" "release_manager" {
    username = "grace@example.com"
    roles    = ["APP_MANAGER", "ACCESS_TO_REPORTS"]
  }
  ```

  !> **Applying an invitation sends a real email**, and **destroying an
  `apple_user` removes that person from the team** — Apple revokes their access
  to every app, and the API cannot put it back: they have to be invited again
  and accept again.

  **These are two Apple records with two lifetimes, and the split is not
  optional.** A `UserInvitation` is an offer; Apple destroys it the moment
  somebody accepts and issues a `User` in its place, with a different
  identifier. So an invitation that stops being readable has been accepted,
  cancelled, or has lapsed, and the 404 alone cannot say which. `Read` asks the
  team's member list before it drops anything: an accepted invitation sets the
  computed `accepted` and `user_id` and **stays in state** rather than being
  planned for recreation, which Apple would refuse for somebody already on the
  team. One that was cancelled or expired leaves state and is sent again on the
  next apply.

  **`apple_user` adopts; it cannot create.** Apple publishes no endpoint that
  adds a member directly, so pointing it at an address that is not already on
  the team is an error naming `apple_user_invitation`. It is the resource that
  changes roles afterwards: Apple has no `PATCH` for an invitation, so every
  attribute there forces replacement, and replacing an accepted one is not a
  thing that can happen.

  `visible_apps` is read back **only when the configuration sets it**. Apple
  answers the same collection with every app on the team for a member who can
  see all of them, so adopting it unasked would write your whole catalogue into
  state — the rule `apple_app_store_version` follows for a build it does not
  manage.

  `ACCOUNT_HOLDER` is rejected at plan time. Apple reports it for the person who
  owns the membership and refuses every request that grants it, so a
  configuration carrying it could never apply. The account holder cannot be
  managed by this provider at all.

  Both resources import by the address as readily as by Apple's ID — `/v1/users`
  has no single-record read, so the provider scans the collection either way.
  Managing the team needs an App Store Connect API key with the **Admin** role;
  an App Manager key can read the collection and not write to it.

* **`apple_beta_tester`.** Puts a tester in a TestFlight group — the membership
  0.3.0 said was not modelled yet, and the last thing an `apple_beta_group`
  needed before it distributed anything.

  ```terraform
  resource "apple_beta_tester" "early_access" {
    for_each = toset(["ada@example.com", "grace@example.com"])

    group_id = apple_beta_group.early_access.id
    email    = each.value
  }
  ```

  !> **Applying this sends a real TestFlight invitation** to every address it
  names. Point it only at people you are entitled to invite.

  **A tester record is the account's, not the group's.** Apple holds one record
  per email address across every app and group, so putting the same person in
  three groups is three resources carrying the same `id`, and whichever applies
  first is the one that creates the record — the others link it. Nothing
  connects those resources, so Terraform applies them at once; the provider
  retries a create Apple refuses as a duplicate as the link it would have made a
  moment later, which is what saves every such configuration a `depends_on`.

  **Destroying one removes the membership, not the person.** Apple's
  `DELETE /v1/betaTesters/{id}` would take the tester out of every app in the
  account, so the provider withdraws the group linkage instead and leaves the
  record, and every other group, alone.

  Apple publishes no update for a beta tester, so every attribute forces
  replacement. `first_name` and `last_name` are sent only when the provider
  creates the record: point one at an address your account already holds and the
  provider warns that Apple kept the name it has, rather than writing a name
  into state that Apple never applied.

  Import is `<group_id>/<email>`, with no bare-ID form — a tester's Apple ID
  names the person rather than the membership, and the same ID belongs to every
  group that person is in.

  Assigning individual builds to a group is still not modelled;
  `has_access_to_all_builds` on `apple_beta_group` remains the way to give one
  every build.

* **`apple_subscription_price_schedule`.** Prices an auto-renewable subscription
  in every territory in a single request, instead of one resource and one
  `POST /v1/subscriptionPrices` per storefront.

  ```terraform
  data "apple_subscription_price_point_equalizations" "annual" {
    price_point_id = data.apple_subscription_price_points.base.price_points[0].id
  }

  resource "apple_subscription_price_schedule" "annual" {
    subscription_id = apple_subscription.pro_annual.id

    prices = [
      for territory, price_point in data.apple_subscription_price_point_equalizations.annual.price_point_ids : {
        territory_id   = territory
        price_point_id = price_point
      }
    ]

    depends_on = [apple_subscription_availability.pro_annual]
  }
  ```

  **The bulk form is not on `subscriptionPrices`.** That endpoint really does
  take one price point in one territory, which is why Apple's own guidance tells
  callers to automate the loop. The bulk write hangs off the subscription
  instead: `SubscriptionUpdateRequest` carries a `prices` relationship and an
  `included` member accepting `SubscriptionPriceInlineCreate`, so the whole set
  travels inline in one `PATCH /v1/subscriptions/{id}` — the same JSON:API shape
  `apple_in_app_purchase_price_schedule` and `apple_app_price_schedule` already
  used.

  Fanning out across the App Store's 175 storefronts was previously 175
  resources and 175 calls on apply, plus a refresh that listed the
  subscription's whole price collection once *per resource*, because Apple
  publishes no `GET` for a single price. It is now one call and one listing.

  `apple_subscription_price` is unchanged and still right for a single territory
  or a one-off scheduled change. Do not point both at the same subscription:
  every write of the schedule replaces the subscription's manual price set.

  The same prerequisites apply as before — an `apple_subscription_availability`
  has to exist first, and Apple's refusal names neither it nor a territory — and
  Apple additionally refuses the write while the subscription is in review.

## 0.3.0 (September 21, 2026)

FEATURES:

* **TestFlight.** Four resources that cover what `fastlane pilot` does, closing
  the last gap between this provider and the fastlane tools it replaces:
  `apple_beta_group` (a tester group, internal or external),
  `apple_beta_app_localization` (the app's TestFlight page text),
  `apple_beta_build_localization` (one build's "What to Test" note) and
  `apple_beta_app_review_detail` (what Apple's beta reviewers are told).

  ```terraform
  resource "apple_beta_group" "qa" {
    app_id                   = data.apple_apps.this.apps[0].id
    name                     = "QA"
    is_internal_group        = true
    has_access_to_all_builds = true
  }

  resource "apple_beta_build_localization" "whats_new" {
    app_id              = data.apple_apps.this.apps[0].id
    build_number        = "42"
    pre_release_version = "1.2.0"
    locale              = "en-US"
    whats_new           = "Shared budgets, and a rewritten sync engine."
  }
  ```

  **Internal and external groups are not one flag with a different label.**
  `is_internal_group` is absent from Apple's update request, so it is fixed for
  the life of the group, and the two kinds accept disjoint attribute sets: only
  an external group can carry a public link, and the provider rejects
  `public_link_enabled` on an internal one at plan time rather than letting
  Apple refuse it with a message that names the attribute and not the reason.
  `has_access_to_all_builds` is fixed the same way.

  TestFlight metadata splits across two lifetimes exactly as App Store metadata
  does. What describes the app — the description testers read, the feedback
  address, the marketing and privacy links — is `apple_beta_app_localization`
  and survives every build. What describes one build is
  `apple_beta_build_localization` and is replaced with it. That resource names
  its build by `build_number` and `pre_release_version` rather than by Apple's
  opaque ID, the same way `apple_app_store_version` does, and resolves the ID
  itself.

  `apple_beta_app_review_detail` **adopts on create**: Apple publishes no
  `POST` for the record, which comes into existence with the app, so `Create` is
  a `PATCH` and `destroy` drops it from state and warns — the shape
  `apple_app_settings` and `apple_app_info` are already in. It is a different
  record from `apple_app_store_review_detail` and does not substitute for it:
  this one is per app and gates external TestFlight distribution, that one is
  per version and gates the App Store listing.

  Three things are deliberately **not** here. Tester membership and assigning
  builds to a group are real state and are simply not modelled yet; a group
  created here starts empty, and `has_access_to_all_builds` is the way to give
  one every build without them. Submitting a build for beta review is not
  modelled at all, for the reason App Store submission is not: it is an event
  rather than a state, and a resource for it would cancel a live review on
  destroy and resubmit on apply.

* **`apple_subscription_price_point_equalizations` prices a subscription in
  every territory from one base price.** Apple's
  `GET /v1/subscriptionPricePoints/{id}/equalizations` returns the price point
  it considers equivalent to a base point in each other territory — the mapping
  App Store Connect's own price matrix is built from — and the provider now
  reads it.

  `apple_subscription_price_points` answers *what may this subscription cost in
  these territories*, which left a configuration pricing every storefront to
  decide each one by hand: there is no single `customer_price` to filter on,
  because `9.99` in the United States is neither `9.99` nor a round number
  anywhere else. Pick one base price point, pass its ID to the new data source,
  and `price_point_ids` — a territory code to price point ID map, the same shape
  as `ids` on `apple_territories` — drives a `for_each` over
  `apple_subscription_price`:

  ```terraform
  data "apple_subscription_price_point_equalizations" "base" {
    price_point_id = data.apple_subscription_price_points.base.price_points[0].id
  }

  resource "apple_subscription_price" "plan" {
    for_each = data.apple_subscription_price_point_equalizations.base.price_point_ids

    subscription_id = apple_subscription.pro_monthly.id
    price_point_id  = each.value
    territory_id    = each.key

    depends_on = [apple_subscription_availability.pro_monthly]
  }
  ```

  `territories` narrows the read server-side; unlike the catalogue read, leaving
  it unset is the ordinary case, because the endpoint returns one record per
  territory rather than tens of thousands. `apple_subscription_availability`
  must still cover every territory the fan-out prices — Apple refuses a price in
  a territory a subscription is not available in, and names neither in the
  error — so the `depends_on` above is not optional. `examples/resources/apple_subscription_price`
  shows the whole shape end to end.

* **`apple_app_store_version` attaches a build, named the way a pipeline names
  it.** Three new attributes: `build_number` (`CFBundleVersion`, which CI knows
  as `CURRENT_PROJECT_VERSION`), `pre_release_version`
  (`CFBundleShortVersionString` / `MARKETING_VERSION`, defaulting to
  `version_string`) and the computed `build_id`.

  ```terraform
  resource "apple_app_store_version" "this" {
    app_id         = data.apple_apps.this.apps[0].id
    platform       = "IOS"
    version_string = "1.2.0"

    build_number = "42" # pre_release_version defaults to version_string
  }
  ```

  Apple's linkage endpoint takes an opaque build ID that nobody has, so the
  provider resolves the two numbers to it rather than asking for it — which is
  one request, because `/v1/builds` filters on `filter[version]` and
  `filter[preReleaseVersion.version]` server-side. Removing `build_number` from
  a configuration that had it detaches the build; leaving it unset leaves
  whatever is attached alone, so a build attached by hand or by a separate
  pipeline is not torn off by the next apply.

  This provider still does not **upload** builds — that stays with Xcode,
  Transporter and fastlane, and Apple publishes no endpoint for it. A build is
  `PROCESSING` for five to thirty minutes after the upload finishes and Apple
  refuses to attach one until it is `VALID`; the provider reports that state
  rather than blocking the apply on it, so a pipeline that uploads and applies
  in one run should wait in between. Export compliance is unaffected:
  `usesNonExemptEncryption` lives on the build, and a build without it parks the
  version in `WAITING_FOR_EXPORT_COMPLIANCE` however complete the metadata is.

  `examples/app-listing` takes the build number as a variable, and its
  `remaining_manual_steps` output drops attaching the build while naming the
  upload and export compliance explicitly.

DOCUMENTATION:

* Generated reference pages now cover all thirty resources and eighteen data
  sources.
* `docs/guides/getting-started.md` lists the import ID of every TestFlight
  resource and explains why `apple_beta_build_localization` is the one resource
  in the provider with no bare-ID import form: it names its build by
  `build_number` and `pre_release_version`, which cannot be recovered from
  Apple's opaque build ID without two further requests — and whoever is
  importing already has both.
* `docs/guides/code-signing.md` notes that TestFlight is now covered by the
  provider even though `examples/signing` does not declare it, the way it does
  not declare an app listing.

## 0.2.1 (September 17, 2026)

BUG FIXES:

* **`apple_app_info` no longer fails an apply with "Provider produced
  inconsistent result after apply".** Apple's `PATCH /v1/appInfos/{id}` reports
  the six category relationships as links alone — it fills in a linkage only for
  an `include`, which the modify endpoint does not accept — so reading the
  categories off that response wrote null into state for every category the
  apply had just set. The resource now applies the attributes from the `PATCH`
  response and re-reads the app info for the categories. If that read fails the
  apply keeps the configured categories and warns, rather than losing the values
  it wrote.

## 0.2.0 (September 16, 2026)

FEATURES:

* **App Store listing metadata.** Nine resources and three data sources that
  manage what the App Store shows about an app: `apple_app_settings` (content
  rights, primary language, subscription notification URLs), `apple_app_info`
  (categories), `apple_app_info_localization` (name, subtitle, privacy policy
  link), `apple_app_age_rating_declaration` (the content questionnaire),
  `apple_app_store_version` (version string, copyright, release type),
  `apple_app_store_version_localization` (description, keywords, promotional
  text, release notes), `apple_app_store_review_detail` (what App Review is
  told), `apple_app_price_schedule` (what the app costs) and
  `apple_app_availability` (the storefronts it sells in), alongside
  `apple_app_categories`, `apple_app_price_points` and
  `apple_app_store_versions`.

  Together these cover three of the four items App Store Connect blocks a
  submission on. Content Rights Information is `content_rights_declaration` on
  `apple_app_settings`; the price tier is `apple_app_price_schedule`, Apple
  having retired tiers in favour of price points. **App Privacy is the fourth,
  and it has no API** — Apple's published App Store Connect API contains no
  `appDataUsages` resource, so the data-collection questionnaire has to be
  answered once on the website. It is declared per app rather than per version,
  so it does not recur with each release.

* `examples/app-listing` is a runnable module that manages a whole listing from
  one `terraform.tfvars`, the way an EAS `store.config.json` or a fastlane
  `Deliverfile` does. Its `remaining_manual_steps` output names what no
  configuration can do: App Privacy, screenshots, the build upload, and
  submitting for review.

NOTES:

* **Localized metadata is split across two resources, because Apple splits it
  across two records.** The app's name, subtitle and privacy policy link live on
  an `AppInfo` and survive every release; the description, keywords,
  promotional text and release notes live on an `AppStoreVersion` and are
  replaced with it. A flat metadata file hides that; Terraform cannot, since the
  two have different lifecycles. `examples/app-listing` keeps one map and fans
  it out to both.

* **`apple_app_settings`, `apple_app_info` and
  `apple_app_age_rating_declaration` adopt records Apple already created.** Apple
  makes them alongside the app and publishes no `POST` for any of them, so these
  resources patch on create and `terraform destroy` drops them from state with a
  warning rather than deleting anything. The same is true of
  `apple_app_price_schedule` and `apple_app_availability`, which Apple replaces
  wholesale with a `POST` and never deletes.

* **Listing metadata can only be written while a version is being prepared.**
  Apple freezes an app info once it is in review or distributed and publishes no
  way to create a fresh one, so the categories, the localized name and the age
  rating cannot change until the current review finishes. The provider resolves
  the editable record itself and says so plainly when there is none.

* **The age rating questionnaire has changed.** The provider models Apple's
  current form, which adds `age_assurance`, `loot_box`, `messaging_and_chat`,
  `parental_controls`, `social_media`, `social_media_age_restricted`,
  `user_generated_content`, `advertising`, `health_or_wellness_topics` and
  `guns_or_other_weapons`, and replaces `age_rating_override` with
  `age_rating_override_v2` (in which `SEVENTEEN_PLUS` became `EIGHTEEN_PLUS`).
  Both override attributes and both frequency vocabularies are accepted, because
  an existing declaration may hold either. An omitted answer is **not** `NONE`:
  Apple leaves it as it was, which for a new app means unanswered.

* **`keywords` is a list in Terraform and one 100-character comma-separated
  string at Apple.** The provider joins with no space after the comma, because a
  space is a character and every one comes out of the hundred. The cap applies
  to the joined string, so it is checked at plan time rather than per keyword.

* Two acceptance tests — `TestAccAppPriceScheduleResource_basic` and
  `TestAccAppAvailabilityResource_basic` — skip unless
  `APPLE_TEST_ALLOW_APP_PRICING` is set, because they change what an app costs
  and where it sells and Apple publishes no `DELETE` for either record. The rest
  of the app listing tests edit the `APPLE_TEST_APP_ID` app's own metadata in
  place; point it at a scratch app. `ACCEPTANCE_TESTING.md` has the detail.

## 0.1.0 (September 9, 2026)

Initial release.

NOTES:

* The provider is published on the Terraform Registry as `ahmedosman00/apple`;
  `terraform init` installs it, and the Go module path is
  `github.com/AhmedOsman00/terraform-provider-apple`. Earlier working copies
  served the development address `aostudio.com/aostudio/apple` and had to be
  built locally.

FEATURES:

* **Developer Portal:** `apple_bundle_id`, `apple_bundle_id_capability`,
  `apple_certificate`, `apple_device`, `apple_merchant_id`,
  `apple_pass_type_id` and `apple_profile`, each with a plural data source that
  lists the collection with filtering, `sort_by`, `sort_order` and `limit`.
  Together these cover what a build pipeline needs from the portal: App IDs and
  their capabilities, signing certificates, registered devices, Apple Pay
  Merchant IDs, Apple Wallet Pass Type IDs, and provisioning profiles. Two
  destroy behaviours are worth knowing before the first apply: destroying an
  `apple_certificate` revokes it at Apple, and every build already signed with
  it stops verifying; and Apple's API cannot delete a device, so removing an
  `apple_device` disables it and drops it from state with a warning.
* `apple_profile.profile_type` is the required argument that selects the
  distribution method — development, ad hoc, App Store, or in-house — and
  `platform` is computed from it rather than configured. Apple's
  `POST /v1/profiles` takes `profileType`, which encodes the platform, and does
  not accept `platform` at all. `profile_content` is marked sensitive, matching
  `certificate_content` on `apple_certificate`, so outputs deriving values from
  it must be declared `sensitive = true`.
* **App Store Connect — auto-renewable subscriptions:**
  `apple_subscription_group`, `apple_subscription`,
  `apple_subscription_localization`, `apple_subscription_price` and
  `apple_subscription_availability`, with `apple_subscription_groups`,
  `apple_subscriptions` and `apple_subscription_price_points` data sources.
  These behave differently from Developer Portal resources: they hang off an
  app record, and Apple publishes no top-level collection for any of them, so
  every listing takes a required scope argument and several import forms are
  composite. Two ordering rules are worth knowing before the first apply. A
  subscription needs an `apple_subscription_availability` before it can be
  priced — Apple rejects a price without one and says only that "an error
  occurred while processing the pricing information", so declare `depends_on`
  from the price to the availability, since nothing else connects them. And
  like the in-app purchase availability, the record is a singular one Apple
  replaces with a `POST` and publishes no `DELETE` for: it updates in place and
  cannot be destroyed. Destroying an `apple_subscription_price` that is already
  in effect likewise warns and drops state rather than deleting: Apple removes
  only price changes scheduled for the future, and a live price is superseded by
  a later one rather than withdrawn. Deleting the subscription removes both.
* **App Store Connect — one-time in-app purchases:** `apple_in_app_purchase`,
  `apple_in_app_purchase_localization`, `apple_in_app_purchase_price_schedule`
  and `apple_in_app_purchase_availability`, with `apple_in_app_purchases` and
  `apple_in_app_purchase_price_points` data sources. These are the consumables,
  non-consumables and non-renewing subscriptions of the App Store — a different
  Apple resource from auto-renewable subscriptions, sharing nothing with them,
  price points included. Three shapes are worth knowing before you plan:
  `app_id` is write-once and unreadable, because Apple's in-app purchase
  resource has no app relationship at all, so import takes
  `<app_id>/<in_app_purchase_id>`; localizations sit behind an in-app purchase
  version, which the provider resolves and reports as `version_id`; and the
  price schedule and availability are singular records Apple replaces with a
  `POST` and publishes no `DELETE` for, so they update in place and cannot be
  destroyed. Destroying the *only* localization of a purchase likewise warns and
  drops state rather than deleting: Apple requires every version to keep one.
  Deleting the `apple_in_app_purchase` removes it for real.
* `apple_apps` data source. There is deliberately no `apple_app` resource —
  Apple's documentation says to create new apps on the App Store Connect
  website and publishes no endpoint to create or delete one — but a
  subscription group needs the app's ID, so it has to be readable.
* examples/signing: a runnable module replacing `fastlane match`, covering the App
  ID, capabilities, devices, signing certificates, and development/Ad Hoc/App Store
  profiles. The signing key is generated on your machine and never reaches
  Terraform: the module takes certificate signing requests through
  `var.csr_contents` and exports the issued certificates and generated profiles
  as plain values. A CSR, a certificate and a provisioning profile are all public
  documents, so nothing in the state or the outputs is secret, and installing the
  result is a `.p12` built locally from the certificate and the key you kept.
* examples/signing: `var.adopt_certificate_serials` adopts a certificate
  `fastlane match` already issued, reading it through the `apple_certificates`
  data source rather than reissuing — which would revoke the original and break
  every build already signed with it. An adopted role needs no CSR; keep using
  the key match holds for it.

DOCUMENTATION:

* Generated reference pages for all sixteen resources and thirteen data
  sources, built by `tfplugindocs` from the schemas and the matching
  directories under `examples/`.
* Two hand-written guides: `docs/guides/getting-started.md` (creating App Store
  Connect credentials, installing the provider, a first configuration, and
  importing existing portal resources) and `docs/guides/code-signing.md` (the
  `fastlane match` replacement, generating a CSR and installing the issued
  certificate by hand, what actually needs protecting once the key never enters
  Terraform, and migrating off match). Guides live in `templates/guides/` and
  render into `docs/guides/`.
