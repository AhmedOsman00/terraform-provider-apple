---
page_title: "Provider: Apple"
description: |-
  Manage an Apple developer account as Terraform configuration: code signing,
  the App Store listing, subscriptions and in-app purchases, TestFlight, the
  team, and Xcode Cloud, through the App Store Connect API.
---

# Apple Provider

The Apple provider manages an Apple developer account through the
[App Store Connect API](https://developer.apple.com/documentation/appstoreconnectapi).
It covers the developer portal (what you sign with), App Store Connect (what
you sell and how it is listed), TestFlight, the team, and Xcode Cloud.

It does the work that fastlane `match`, `deliver` and `pilot` do, or that an
EAS `store.config.json` describes. The difference is that it keeps the account
as state: a plan shows what differs from the configuration before anything
changes, and a change made by hand in App Store Connect shows up as drift.

## Where to start

- [Getting Started](./guides/getting-started.md): create an API key, install
  the provider, and manage your first Bundle ID, device, certificate and
  profile. It also covers exporting an existing account into configuration and
  the import ID for every resource.
- [Adopting an Existing Account](./guides/adopting.md): turn an account that
  already has apps, products, signing and a team into configuration with
  `apple terraform export`, so the first plan changes nothing.
- [Migrating from fastlane](./guides/migrating-from-fastlane.md): what
  replaces each fastlane tool, a safe order to move in, and running both while
  you do.
- [Code Signing](./guides/code-signing.md): replaces `fastlane match`. The
  signing key stays on your machine, so nothing Terraform stores is secret.
- [App Store Listing](./guides/app-store-listing.md): replaces `fastlane
  deliver` or an EAS store config: the product page, screenshots, age rating,
  review details, price and storefronts, including reading `deliver`'s
  metadata files as they are.
- [Pricing in Every Storefront](./guides/pricing.md): price an app, an in-app
  purchase or a subscription in every storefront from one number, choose where
  each is sold, and change a subscription's price after approval.
- [Subscriptions and Offers](./guides/subscriptions.md): every record a
  subscription needs to be submitted, group levels, and introductory and
  promotional offers in every storefront.
- [TestFlight](./guides/testflight.md): replaces `fastlane pilot`: tester
  groups, testers, which builds each group gets, and what testers read.
- [Team and Access](./guides/team.md): invite people, manage their roles and
  which apps they see, and remove them, with the hand-over from invitation to
  member.
- [Releasing an App](./guides/releasing.md): one App Store release from start
  to finish, with the provider holding the listing and the `apple` CLI doing
  the uploads and submission.
- [The apple CLI](./guides/cli.md): the command line tool that does what a
  state cannot: version numbers, build uploads, submission, phased releases,
  signing installation and `terraform export`, with a reference page per
  command group.
- [Using with OpenTofu](./guides/opentofu.md): install from the OpenTofu
  Registry, move a configuration over from Terraform, and encrypt state that
  holds demo account passwords.
- [Troubleshooting](./guides/troubleshooting.md): what Apple's error messages
  mean and how to fix them, and the warnings that are expected.

## What it manages

| Area | Resources |
|---|---|
| **Code signing** | [`apple_bundle_id`](./resources/bundle_id.md), [`apple_bundle_id_capability`](./resources/bundle_id_capability.md), [`apple_certificate`](./resources/certificate.md), [`apple_device`](./resources/device.md), [`apple_profile`](./resources/profile.md), [`apple_merchant_id`](./resources/merchant_id.md), [`apple_pass_type_id`](./resources/pass_type_id.md) |
| **App Store listing** | [`apple_app_settings`](./resources/app_settings.md), [`apple_app_info`](./resources/app_info.md), [`apple_app_info_localization`](./resources/app_info_localization.md), [`apple_app_age_rating_declaration`](./resources/app_age_rating_declaration.md), [`apple_app_store_version`](./resources/app_store_version.md), [`apple_app_store_version_localization`](./resources/app_store_version_localization.md), [`apple_app_screenshot_set`](./resources/app_screenshot_set.md), [`apple_app_store_review_detail`](./resources/app_store_review_detail.md), [`apple_app_store_version_phased_release`](./resources/app_store_version_phased_release.md) |
| **App pricing and storefronts** | [`apple_app_price_schedule`](./resources/app_price_schedule.md), [`apple_app_availability`](./resources/app_availability.md) |
| **Subscriptions** | [`apple_subscription_group`](./resources/subscription_group.md), [`apple_subscription_group_localization`](./resources/subscription_group_localization.md), [`apple_subscription`](./resources/subscription.md), [`apple_subscription_localization`](./resources/subscription_localization.md), [`apple_subscription_availability`](./resources/subscription_availability.md), [`apple_subscription_price_schedule`](./resources/subscription_price_schedule.md), [`apple_subscription_price`](./resources/subscription_price.md), [`apple_subscription_introductory_offer_schedule`](./resources/subscription_introductory_offer_schedule.md), [`apple_subscription_introductory_offer`](./resources/subscription_introductory_offer.md), [`apple_subscription_promotional_offer`](./resources/subscription_promotional_offer.md), [`apple_subscription_review_screenshot`](./resources/subscription_review_screenshot.md) |
| **In-app purchases** | [`apple_in_app_purchase`](./resources/in_app_purchase.md), [`apple_in_app_purchase_localization`](./resources/in_app_purchase_localization.md), [`apple_in_app_purchase_availability`](./resources/in_app_purchase_availability.md), [`apple_in_app_purchase_price_schedule`](./resources/in_app_purchase_price_schedule.md), [`apple_in_app_purchase_review_screenshot`](./resources/in_app_purchase_review_screenshot.md) |
| **TestFlight** | [`apple_beta_group`](./resources/beta_group.md), [`apple_beta_tester`](./resources/beta_tester.md), [`apple_beta_group_build`](./resources/beta_group_build.md), [`apple_beta_app_localization`](./resources/beta_app_localization.md), [`apple_beta_build_localization`](./resources/beta_build_localization.md), [`apple_beta_app_review_detail`](./resources/beta_app_review_detail.md) |
| **Team** | [`apple_user`](./resources/user.md), [`apple_user_invitation`](./resources/user_invitation.md) |
| **Xcode Cloud** | [`apple_ci_workflow`](./resources/ci_workflow.md) |

Most resources have a matching data source for listing or looking up records.
A few data sources exist only to answer a question a configuration needs
answered, such as which price points a subscription can use in each storefront
([`apple_subscription_price_point_equalizations`](./data-sources/subscription_price_point_equalizations.md)),
which storefronts exist ([`apple_territories`](./data-sources/territories.md)),
or which Xcode versions Xcode Cloud offers
([`apple_ci_xcode_versions`](./data-sources/ci_xcode_versions.md)).

## How Apple's records behave

App Store Connect is not a typical API, and some resources behave
differently from what Terraform users expect. Each resource page explains its
own behaviour, but these patterns come up often:

- **Some records can be adopted but not created.** Apple creates an app's
  info record, age rating, review details and team members itself, and
  publishes no way to create them. Those resources take over the existing
  record when they are created and only drop it from state when they are
  destroyed. One exception: destroying `apple_user` really does remove the
  person from the team.
- **Some deletes cannot be undone, and some are not possible at all.** Apple
  cannot delete a device, so destroying one disables it. Destroying a
  certificate revokes it. A product identifier stays reserved forever, even
  after the product is deleted. A price that is already live cannot be
  withdrawn, only replaced by a later one.
- **Some records need another record first, and Apple's error may not say
  which.** For example, a subscription needs an availability before it can
  have a price. The resource pages list these prerequisites, and the
  provider's error messages name the missing resource where it can tell.
- **Some IDs change without anything being replaced.** Apple issues a new
  record on every write to an availability or a price schedule, and a new
  app info record for every version. The provider follows the new record, so
  a plan shows an update, not a replacement.

## What it does not do, on purpose

- **There is no `apple_app` resource.** Apple's API cannot create an app.
  Create the app in App Store Connect, then use the
  [`apple_apps`](./data-sources/apps.md) data source to read its ID.
- **Submission, uploads and rollouts are not resources.** Submitting for
  review, uploading a build, and pausing a phased release are one-time
  actions, not state. A resource for any of them would repeat the action on
  every apply, or cancel it on destroy. The
  [`apple` CLI](./guides/cli.md)
  does these, with the same credentials: `apple build upload`,
  `apple build wait`, `apple release submit`, `apple release phased` and
  `apple signing install`.
- **App Privacy is not managed.** Apple's API has no endpoint for the
  data-collection questionnaire, so it has to be answered in App Store
  Connect. It is set once per app, not per release.
- **Signing keys are never stored.** Certificates are issued from a
  certificate signing request (CSR), so the private key stays wherever you
  generated it. See [Code Signing](./guides/code-signing.md).

## Adopting an existing account

`apple terraform export` reads an account and writes a configuration with an
`import` block for every record. The first `terraform plan` against it only
imports and changes nothing. `--app` limits the export to one app and its
signing. See
[Adopting an Existing Account](./guides/adopting.md).

## Authentication

The provider authenticates with an App Store Connect API key, not an Apple
Account. Create one in App Store Connect under **Users and Access → Integrations
→ App Store Connect API**. It needs three values:

| Value | Provider attribute | Environment variable |
|---|---|---|
| Issuer ID (a UUID) | `issuer_id` | `APPLE_APP_STORE_CONNECT_ISSUER_ID` |
| Key ID (10 characters) | `api_key` | `APPLE_APP_STORE_CONNECT_API_KEY` |
| Contents of the `.p8` key file | `private_key` | `APPLE_APP_STORE_CONNECT_PRIVATE_KEY` |

The provider reads the environment variables first, and values set in the
provider block override them. Give the key the **App Manager** role. Managing
the team itself (`apple_user` and `apple_user_invitation`) needs **Admin**.
Keep the `.p8` file out of version control: anyone holding it can issue and
revoke certificates for your team.

## Example Usage

```terraform
terraform {
  required_providers {
    apple = {
      source  = "ahmedosman00/apple"
      version = "~> 1.0"
    }
  }
}

# Configure the Apple Provider
provider "apple" {
  # Authentication can be configured via environment variables:
  # APPLE_APP_STORE_CONNECT_ISSUER_ID
  # APPLE_APP_STORE_CONNECT_API_KEY
  # APPLE_APP_STORE_CONNECT_PRIVATE_KEY

  # Or explicitly in the provider block:
  # issuer_id   = "your-issuer-id"
  # api_key     = "your-api-key-id"
  # private_key = file("AuthKey_XXXXXXXXXX.p8")
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `api_key` (String, Sensitive) The App Store Connect API key ID. This is a 10-character alphanumeric string. Can also be set via the `APPLE_APP_STORE_CONNECT_API_KEY` environment variable. Generate this in App Store Connect under Users and Access > Keys.
- `issuer_id` (String, Sensitive) The App Store Connect API issuer ID. This is a UUID that identifies your organization. Can also be set via the `APPLE_APP_STORE_CONNECT_ISSUER_ID` environment variable. Find this in App Store Connect under Users and Access > Keys.
- `max_retries` (Number) How many times a request that failed transiently is retried, with exponential backoff. Defaults to `4`; `0` turns retries off. Can also be set via the `APPLE_APP_STORE_CONNECT_MAX_RETRIES` environment variable. Reads, updates and deletes are retried on `429`, `500`, `502`, `503` and `504` and on a timeout or dropped connection. A request that creates something is retried on `429` only: a `500` or a timeout may arrive after Apple created the record, and repeating it would create a second one. `401` and other client errors are never retried. A `Retry-After` header is honoured up to 60 seconds.
- `private_key` (String, Sensitive) The contents of your App Store Connect API private key (.p8 file). Can also be set via the `APPLE_APP_STORE_CONNECT_PRIVATE_KEY` environment variable. This should be the full PEM-encoded private key including headers and footers.
- `request_timeout` (String) How long one attempt at a request may take, as a Go duration such as `60s` or `2m`. It bounds each attempt rather than the request with its retries. Defaults to `30s`. Can also be set via the `APPLE_APP_STORE_CONNECT_REQUEST_TIMEOUT` environment variable.
- `scope` (List of String) Restricts the generated JWT to specific App Store Connect operations, each written as `<METHOD> <path>` (for example `GET /v1/apps`). **Leave this unset for most use cases** — an unscoped token can perform every operation the API key itself is permitted. Do not configure it as an empty list: Apple rejects a token carrying an empty scope claim with a `400` error titled "JSON processing failed". Refer to Apple's documentation for specific scope requirements.
