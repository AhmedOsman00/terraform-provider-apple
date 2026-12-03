## 1.0.0 (December 3, 2026)

The first stable release of the CLI. From here on
[`COMPATIBILITY.md`](../COMPATIBILITY.md) holds for every 1.x release: nothing it lists is
removed before 2.0.0, and anything deprecated in 1.x keeps working until then.

BREAKING CHANGES:

* **`apple screenshots capture` is removed.** It only drove `xcrun simctl`
  and never touched App Store Connect, the same reason the CLI does not wrap
  `xcodebuild`. `apple_app_screenshot_set` still uploads the files. The same
  steps are four `simctl` calls in a script:

  ```sh
  xcrun simctl bootstatus "$UDID" -b
  xcrun simctl status_bar "$UDID" override --time 9:41 --batteryState charged \
    --batteryLevel 100 --cellularBars 4 --wifiBars 3
  xcrun simctl io "$UDID" screenshot --type=jpeg home.jpg   # JPEG: no alpha channel
  xcrun simctl status_bar "$UDID" clear
  ```

* **`apple terraform export` pins provider `>= 1.0.0, < 2.0.0`.** Release
  this CLI only after provider 1.0.0. An exported configuration no longer
  installs a 0.x provider.

FEATURES:

* **`apple release phased status` shows how far the rollout has reached.**
  Next to the day it prints the share of users with automatic updates that
  day reaches (`Day 3 of 7 (5% of users with automatic updates)`) and the day
  the rollout started. `--json` carries them as `user_percent` and
  `start_date`. Apple's API reports the day and not the share, so the share
  comes from Apple's fixed schedule (1, 2, 5, 10, 20, 50 and 100 percent),
  which `apple release phased --help` now prints.

## 0.6.0 (November 29, 2026)

FEATURES:

* **`apple terraform export` writes `apple_subscription_promotional_offer`**,
  one per offer with its prices, imported by the offer ID. It therefore pins
  provider `>= 0.13.0`. Release this CLI only after provider 0.13.0.

## 0.5.0 (November 29, 2026)

FEATURES:

* **`apple release phased status|pause|resume|complete VERSION`.** Shows a
  version's phased release, or pauses, resumes or finishes it early. Asking
  for the state the rollout is already in changes nothing and exits 0.
* **`apple terraform export` writes `apple_app_store_version_phased_release`**
  for a version that has one, and so pins provider `>= 0.12.0`. Release this
  CLI only after provider 0.12.0.

## 0.4.1 (November 27, 2026)

BUG FIXES:

* **`apple terraform export` pins provider `>= 0.9.0`.** The export now
  writes `shared_location` and `dating_and_relationships` on
  `apple_app_age_rating_declaration` when Apple holds an answer for them.
  Provider 0.8.x has neither attribute and would reject the configuration, so
  release this CLI only after provider 0.9.0.

## 0.4.0 (November 27, 2026)

BEHAVIOUR CHANGES:

* **`apple terraform export --app` exports that app's signing, and not the
  rest of the account.** Before, `--app` filtered only the listing, products
  and TestFlight, and every Bundle ID, device, merchant ID, pass type ID and
  user in the account was still written. Now an app's export holds the Bundle
  IDs under its own (`com.acme.app` and `com.acme.app.*`, except one that is
  another app record's own, such as `com.acme.app.staging`) and the profiles
  issued for them. Those go in `<bundle_id>_signing.tf`. The certificates and
  devices the profiles use are read through data sources, and one that two of
  the named apps share is written once, in `signing.tf`. Merchant IDs, pass
  type IDs, users and invitations belong to the account, so `--app` leaves
  them out unless `--only` names them. A Bundle ID that looks like the app's
  but is outside its prefix (`com-acme-app-tests`) is listed in
  `EXPORT_NOTES.md` rather than guessed at. Without `--app` the export is
  unchanged.

FEATURES:

* **`--only` takes finer parts**: `listing`, `products`, `testflight`,
  `bundle-ids`, `profiles`, `certificates`, `devices`, `merchant-ids`,
  `pass-type-ids`, `users` and `invitations`. The old names still work, as
  aliases: `signing`, `team` and `app` (now `listing`). An explicit `--only`
  always wins, so `--app com.acme.app --only users` exports only users.
  `--help` lists every resource type each part can write.
* **`--list`** reads the account and prints what an export would write, by
  app and part, with the notes, and writes nothing. `--out` is not needed with
  it, and `--json` gives the same as data.

## 0.3.3 (November 25, 2026)

NOTES:

* **`apple terraform export` explains how to hand a certificate to Terraform.**
  A certificate is still exported as a data source, which Terraform never
  renews. Its note in `EXPORT_NOTES.md` now says so. It also says how to hand
  the certificate over without revoking it: import it as `apple_certificate`
  with a CSR generated from the same private key, which provider 0.8.2 records
  in place, then point the profiles at the resource.

## 0.3.2 (November 25, 2026)

BUG FIXES:

* **`apple terraform export` pins the provider release it was written for.**
  `providers.tf` pinned `~> 0.1`, which allowed providers that lack
  `apple_subscription_introductory_offer_schedule` or import a profile, app
  settings, subscription or external beta group into a non-empty plan. It now
  pins `>= 0.8.1, < 1.0.0`.

* **`apple terraform export` writes a subscription's current prices, not its
  price history.** Apple lists ended prices and prices preserved for existing
  subscribers beside the ones in effect, and the export wrote all of them into
  `apple_subscription_price_schedule`. Provider 0.8.1 imports only the price in
  effect in each territory, so the first plan showed changes, and on an approved
  subscription would have scheduled the old prices again. The export now writes
  one price per territory, and leaves out the `UPFRONT` plan type Apple reports
  on an ordinary price. This is why the pin starts at 0.8.1.

## 0.3.1 (November 12, 2026)

NOTES:

* **Boolean flags show `[=true|false]` in `--help`.** pflag 1.1.0 prints every
  boolean flag as `--json[=true|false]` rather than `--json`, `--help`
  included, and the reference under `cli/docs/` is regenerated to match.
  Flags parse exactly as before: `--json` alone still means true.

BUG FIXES:

* **The CLI is built with Go 1.26.11.** Go 1.26.10's `net/http` carries
  GO-2026-6859, and every request the CLI makes to App Store Connect and
  Apple's upload hosts goes through it. Building from source now needs Go
  1.26.11 or later.

* **Transient App Store Connect failures are retried.** The CLI shares the
  provider's API client, so reads, updates and deletes that meet a 500, a 429
  or a stalled request are now retried with backoff instead of failing the
  command. Creates are retried on 429 only.

* **`apple terraform export` writes one localization per locale.** Editing an
  approved subscription or subscription group localization makes Apple add a
  `PREPARE_FOR_SUBMISSION` copy beside the `APPROVED` one, and the export wrote
  both: two resources for one locale, one of which could not be written to.
  Where a locale has an edit, the edit is exported and the approved copy is
  named in `EXPORT_NOTES.md`.

## 0.3.0 (October 21, 2026)

FEATURES:

* **`apple terraform export`.** Writes Terraform configuration for what an App
  Store Connect account already holds: a resource block per record carrying
  Apple's values, an `import` block beside each, and `EXPORT_NOTES.md` listing
  what was left out and why. The first `terraform plan` should then import
  everything and change nothing, which is what copying values by hand cannot
  promise.

  ```sh
  apple terraform export --out ./apple --app com.example.app
  ```

  Certificates are read through `apple_certificates` data sources rather than
  imported, because importing one reissues it and revokes the original.
  Screenshots are left out, since Apple keeps their bytes rather than the
  files, and demo account passwords become sensitive variables. `--only`
  limits it to `signing`, `app`, `products`, `testflight` or `team`, and
  `--json` prints the summary and notes as JSON. It only reads, and refuses an
  `--out` that already holds files unless `--force` is given.

* **`apple signing install --terraform DIR`.** Runs `terraform -chdir=DIR
  output -json signing` and installs from that, so installing is one step and
  no `signing.json` is left on disk to go stale or be committed.
  `--terraform-output` names a different output. Terraform does the backend
  login, so this works with HCP Terraform or any other backend without the CLI
  knowing about it. `--from FILE` and `--from -` are unchanged, for someone who
  is sent the document rather than given the state.

BUG FIXES:

* **The CLI is built with Go 1.26.10.** Go 1.26.9's `crypto/x509` did not
  distrust a set of compromised intermediate certificates (GO-2026-6809), and
  every request the CLI makes to App Store Connect and Apple's upload hosts
  goes through it. Building from source now needs Go 1.26.10 or later.

## 0.2.0 (October 19, 2026)

FEATURES:

* **`apple build verify`.** Checks an `.xcarchive`, `.ipa` or `.app` against the
  bundle ID, version and build it should carry, and against `--entitlement
  KEY=VALUE` for what it was signed with, reporting every mismatch at once.
  The Info.plist is read in Go, so those checks run on any runner; entitlements
  come from `codesign` and need macOS. Out of an `.ipa` only the executable is
  extracted, and only when an entitlement is checked.

* **`apple build upload`.** Uploads an `.ipa` through App Store Connect's build
  upload API (API 4.1): no `altool`, Transporter or Xcode, just the API key.
  The version, build and bundle ID come from the `.ipa` itself. It waits for
  Apple to accept or refuse the upload, prints Apple's warnings and errors, and
  removes an upload it could not deliver. Follow it with `apple build wait`.
  The file is streamed part by part, never held in memory whole.

* **`apple release submit`.** Submits a version for App Review through the
  review submission API, after checking that the version can be submitted and
  that its build is attached and `VALID`. An open draft submission is reused,
  and one App Review rejected is resubmitted rather than replaced. Apple's
  every objection to the version is printed, not only the first. A version
  already waiting for or in review is reported and left alone, so a pipeline can
  rerun it.

## 0.1.0 (October 18, 2026)

FEATURES:

* **`apple version next`, `set` and `current`.** The next version is the minor
  after the newest released one, or the next major for the first release of a
  year with `--yearly-major-from`. The next build is the highest uploaded for
  that version plus one. `set` writes both onto every target of an Xcode
  project.

* **`apple release preflight`.** Checks a version before a release changes
  anything, and reports every problem at once: the version must be above the
  newest released one, no other version may be in review, and every locale
  App Store Connect lists needs release notes after the first version.

* **`apple build wait`.** Polls until an uploaded build exists or is `VALID`,
  stops at once on `FAILED` or `INVALID`, and sets the TestFlight "What to Test"
  note, retrying after processing when Apple refuses earlier. It renews its
  token, so a wait can outlast the provider's 20-minute one.

* **`apple testflight notes`.** A "What to Test" note from a header, notes and
  the commit subjects, cut to Apple's 4000 characters.

* **`apple signing install`, `clean` and `encrypt`.** Installs the profiles and
  certificates a Terraform output carries, pairing each certificate with a key
  from a flag, the environment, or an encrypted file in the repository.
  `--ephemeral-keychain` sets up a keychain for a CI runner, including Apple's
  WWDR intermediate. Encrypted keys use the `openssl enc -aes-256-cbc -pbkdf2
  -iter 600000` format, so files encrypted by hand still open.

* **`apple screenshots capture`.** Boots a simulator, pins the status bar to
  9:41 and writes a JPEG per screen as you drive the app.
