---
page_title: "Migrating from fastlane"
subcategory: ""
description: |-
  Move an app off fastlane's App Store Connect actions, match, deliver and pilot
  among them, one tool at a time, without reissuing a certificate or changing
  what the App Store shows.
---

# Migrating from fastlane

fastlane runs actions: each lane signs in, changes what it was told to, and
forgets. This provider keeps the account as **state** instead. A plan shows
what differs from the configuration before anything changes, and a change made
by hand in App Store Connect shows up as drift. What cannot be state, such as
uploading a build or submitting it for review, is done by the
[`apple` CLI](https://github.com/AhmedOsman00/terraform-provider-apple/tree/main/cli),
one command per step.

You do not have to move everything at once. Each fastlane tool can be
replaced on its own, and the rest of your `Fastfile` keeps working.

## Authentication

fastlane can sign in with an Apple ID and a session, or with an App Store
Connect API key. The provider and the CLI use the API key only, so there is no
two-factor prompt and no session to refresh. If your `Fastfile` already calls
`app_store_connect_api_key`, use the same key:

| `app_store_connect_api_key` | Environment variable |
|---|---|
| `issuer_id` | `APPLE_APP_STORE_CONNECT_ISSUER_ID` |
| `key_id` | `APPLE_APP_STORE_CONNECT_API_KEY` |
| `key_content`, or the file at `key_filepath` | `APPLE_APP_STORE_CONNECT_PRIVATE_KEY` (the PEM text of the `.p8` file) |

An **App Manager** key covers everything except changing the team, which
needs **Admin**. [Getting Started](./getting-started.md#creating-app-store-connect-api-credentials)
covers creating one.

## What replaces what

| fastlane | Replacement | Guide |
|---|---|---|
| `match` | The `examples/signing` module, and `apple signing install` | [Code Signing](./code-signing.md) |
| `cert` / `get_certificates` | `apple_certificate` | [Code Signing](./code-signing.md) |
| `sigh` / `get_provisioning_profile` | `apple_profile` | [Code Signing](./code-signing.md) |
| `register_devices` | `apple_device` | [Getting Started](./getting-started.md) |
| `setup_ci` | `apple signing install --ephemeral-keychain` | [Releasing an App](./releasing.md) |
| `deliver` / `upload_to_app_store`, metadata and screenshots | The App Store listing resources | [App Store Listing](./app-store-listing.md) |
| `deliver`, the binary | `apple build upload` | [Releasing an App](./releasing.md) |
| `deliver`, `submit_for_review` | `apple release submit` | [Releasing an App](./releasing.md) |
| `deliver`, `phased_release` | `apple_app_store_version_phased_release` | [App Store Listing](./app-store-listing.md) |
| `deliver`, `automatic_release` | `apple_app_store_version.release_type = "AFTER_APPROVAL"` | [App Store Listing](./app-store-listing.md) |
| `pilot` / `upload_to_testflight` | The TestFlight resources, `apple build upload` and `apple build wait` | [TestFlight](./testflight.md) |
| `set_changelog` | `apple_app_store_version_localization.whats_new` | [App Store Listing](./app-store-listing.md) |
| `increment_version_number`, `increment_build_number` | `apple version set` | [Releasing an App](./releasing.md) |
| `latest_testflight_build_number`, `app_store_build_number` | `apple version next`, `apple version current` | [Releasing an App](./releasing.md) |
| `precheck` | `apple release preflight`, partly: it checks the version number, other versions in review and the release notes, not Apple's content rules | [Releasing an App](./releasing.md) |
| In-app purchases and subscriptions, set up by hand or with plugins | The subscription and in-app purchase resources | [Subscriptions and Offers](./subscriptions.md), [Pricing in Every Storefront](./pricing.md) |

Each guide ends with a section that maps the tool's options in detail:
[match](./code-signing.md#migrating-off-match-without-reissuing),
[deliver](./app-store-listing.md#migrating-from-fastlane-deliver) and
[pilot](./testflight.md#migrating-from-fastlane-pilot).

### What stays with fastlane, or with something else

- **`gym` / `build_app` and `scan` / `run_tests`.** The CLI does not build or
  test. Keep them, or call `xcodebuild` directly as
  [Releasing an App](./releasing.md#4-build-sign-and-upload) does. `apple build
  verify` checks what the build produced.
- **`produce` / `create_app_online`.**
  Apple's API cannot create an app. Create the app record in App Store Connect
  once; the provider manages everything under it. `apple_bundle_id` creates
  the App ID.
- **`pem`.** The provider does not issue push notification certificates. A
  token-based APNs key, created once in the Developer portal, does not expire
  and works for every app on the team.
- **`snapshot` and `frameit`.** Capturing and framing screenshots stays with
  them, or with a script around `xcrun simctl`. The provider uploads the
  results through `apple_app_screenshot_set`.
- **App Privacy.** Apple's API has no endpoint for the questionnaire. Answer
  it once in App Store Connect.
- **Everything else in your lanes**: crash symbol uploads, notifications,
  plugins. These have nothing to do with App Store Connect state and can stay.

## A safe order

The order below starts with what cannot hurt and leaves the riskiest part,
certificates, for last.

### 1. Export the account

Before you change anything, let the CLI write what the account holds as
configuration:

```shell
apple terraform export --out ./apple --app com.example.app
cd ./apple && terraform init && terraform plan
```

The plan should only import. Apply it, and Terraform holds the account exactly
as fastlane left it. Every later step changes a configuration that started
from Apple's own values. [Adopting an Existing Account](./adopting.md) covers
the options.

### 2. TestFlight

Replace `pilot` first. Groups and testers are easy to check in App Store
Connect, and a mistake reaches testers, not customers. Upload with
`apple build upload`, wait with `apple build wait`, and give builds to groups
with `apple_beta_group_build`.

### 3. The App Store listing

Replace `deliver`'s metadata, then its screenshots. Terraform can read the
text files under `fastlane/metadata/` as they are, so the text does not move;
the [deliver section](./app-store-listing.md#migrating-from-fastlane-deliver)
shows how. Then replace the upload and the submission with the CLI.

### 4. Signing

Replace `match` last. Letting Terraform issue a new distribution certificate
**revokes** the one match handed out, and every build signed with it stops
verifying. Adopt match's certificate instead, by its serial number or by
handing it over with a CSR from match's own key. The
[Code Signing](./code-signing.md#migrating-off-match-without-reissuing) guide
covers both.

## Running both while you move

For as long as fastlane and Terraform both run, **each record must have one
owner**. If `deliver` uploads the description and Terraform manages it too,
each run puts back its own copy, and every plan shows a change.

Turn off the parts of each fastlane tool that Terraform has taken over:

| Terraform now manages | Turn off in fastlane |
|---|---|
| The listing text | `deliver(skip_metadata: true)` |
| The screenshots | `deliver(skip_screenshots: true)` |
| The binary upload | `deliver(skip_binary_upload: true)`, or `pilot` |
| Submission | `deliver(submit_for_review: false)` |
| Certificates and profiles | `match(readonly: true)` until match is gone, then remove it |
| Testers and groups | Stop calling `pilot add`, `pilot remove` and `groups:` |

The plan is the check: when fastlane changes something Terraform owns, the
next plan shows it.

## A release lane, before and after

A typical lane:

```ruby
lane :release do
  app_store_connect_api_key(key_id: "...", issuer_id: "...", key_filepath: "...")
  setup_ci
  match(type: "appstore", readonly: true)
  increment_build_number(build_number: latest_testflight_build_number + 1)
  build_app(scheme: "App")
  deliver(submit_for_review: true, automatic_release: true, force: true)
end
```

The same release with the provider and the CLI. The listing, the release type
and the certificates live in Terraform; each remaining step is one command:

```shell
export APPLE_BUNDLE_ID=com.example.app

read -r version build < <(apple version next)
apple release preflight "$version" --notes-dir store/release-notes
apple version set "$version" "$build"

TF_VAR_app_version="$version" terraform apply      # cut the version

apple signing install --terraform terraform/ --key-dir signing --ephemeral-keychain
xcodebuild archive -scheme App -archivePath build/App.xcarchive
xcodebuild -exportArchive -archivePath build/App.xcarchive \
  -exportOptionsPlist ExportOptions.plist -exportPath build
apple signing clean
apple build upload build/App.ipa
apple build wait "$version" "$build"

TF_VAR_app_version="$version" TF_VAR_app_build_number="$build" \
  terraform apply                                   # attach the build
apple release submit "$version"
```

[Releasing an App](./releasing.md) explains each step and shows it in a CI
workflow.

## Behaviour that differs

- **A plan comes first.** Nothing changes at Apple until you apply, and the
  plan lists every change. fastlane's `force: true`, which skips deliver's
  HTML preview, has no counterpart because the plan is the preview.
- **Drift is visible.** A change made in App Store Connect shows up in the
  next plan, and applying puts the configuration's value back.
- **Removing something from the configuration removes it at Apple**, where
  Apple allows it. fastlane never deleted what a lane stopped mentioning.
  Records Apple cannot delete, such as prices and availability, stay as they
  are and the apply warns.
- **Devices cannot be deleted.** Apple has no way to delete one, in the API
  or the portal, so destroying an `apple_device` disables it.
- **Certificates renew before they expire**, when `early_renewal_hours` is
  set, instead of failing a build on the day they lapse.

## Where to go next

- [Adopting an Existing Account](./adopting.md): the export in detail.
- [Releasing an App](./releasing.md): the release, step by step and in CI.
- [Troubleshooting](./troubleshooting.md): Apple's error messages, matched to
  their causes.
