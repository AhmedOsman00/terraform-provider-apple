# Terraform Provider for Apple

Manage an Apple developer account as Terraform configuration: code signing,
the App Store listing, subscriptions and in-app purchases, TestFlight, the
team, and Xcode Cloud, through the
[App Store Connect API](https://developer.apple.com/documentation/appstoreconnectapi).

It does the work of fastlane `match`, `deliver` and `pilot`. The difference is
that it keeps the account as state. A plan shows what differs from the
configuration before anything changes, and a change made by hand in App Store
Connect shows up as drift. Signing keys never pass through it, so nothing it
stores is secret.

Published as [`ahmedosman00/apple`](https://registry.terraform.io/providers/ahmedosman00/apple/latest)
on the Terraform Registry and the OpenTofu Registry. The companion
[`apple` CLI](cli/) does what a state cannot describe: uploading a build,
submitting it for review, and installing signing on a build machine.

Questions and ideas go in
[Discussions](https://github.com/AhmedOsman00/terraform-provider-apple/discussions);
[issues](https://github.com/AhmedOsman00/terraform-provider-apple/issues) are
for bugs.

## In 60 seconds

Create an App Store Connect API key with the **App Manager** role under
**Users and Access → Integrations → App Store Connect API**, and export its
three values:

```bash
export APPLE_APP_STORE_CONNECT_ISSUER_ID="69a6de70-1234-47e3-e053-5b8c7c11a4d1"
export APPLE_APP_STORE_CONNECT_API_KEY="ABCD123456"
export APPLE_APP_STORE_CONNECT_PRIVATE_KEY="$(cat AuthKey_ABCD123456.p8)"
```

Then, with an app that already exists in App Store Connect:

```terraform
terraform {
  required_providers {
    apple = {
      source  = "ahmedosman00/apple"
      version = "~> 1.0"
    }
  }
}

provider "apple" {}

data "apple_apps" "app" {
  bundle_id = "com.example.app"
}

# An App ID for a widget extension, with push notifications.
resource "apple_bundle_id" "widget" {
  identifier = "com.example.app.widget"
  name       = "Example Widget"
  platform   = "IOS"
}

resource "apple_bundle_id_capability" "widget_push" {
  bundle_id       = apple_bundle_id.widget.id
  capability_type = "PUSH_NOTIFICATIONS"
}

# A TestFlight group for the team, which gets every build.
resource "apple_beta_group" "qa" {
  app_id                   = data.apple_apps.app.apps[0].id
  name                     = "QA"
  is_internal_group        = true
  has_access_to_all_builds = true
}
```

```bash
terraform init
terraform plan
```

To bring an account that already has apps, products, signing and a team under
Terraform, start from `apple terraform export` instead. It writes the
configuration and an `import` block for every record, and the first plan
changes nothing.

## Guides

| Guide | |
|---|---|
| [Getting Started](docs/guides/getting-started.md) | Credentials, installation, a first configuration, import IDs |
| [Adopting an Existing Account](docs/guides/adopting.md) | `apple terraform export` from the first plan to handing over what it leaves out |
| [Migrating from fastlane](docs/guides/migrating-from-fastlane.md) | What replaces each fastlane tool, and a safe order to move in |
| [Code Signing](docs/guides/code-signing.md) | The `match` replacement, with keys that stay on your machine |
| [App Store Listing](docs/guides/app-store-listing.md) | The `deliver` replacement: product page, screenshots, age rating, review details |
| [Pricing in Every Storefront](docs/guides/pricing.md) | Pricing an app, an in-app purchase or a subscription everywhere from one number |
| [Subscriptions and Offers](docs/guides/subscriptions.md) | Everything a subscription needs before review, and its offers |
| [TestFlight](docs/guides/testflight.md) | The `pilot` replacement: groups, testers, builds and notes |
| [Team and Access](docs/guides/team.md) | Inviting people, their roles, and removing them |
| [Releasing an App](docs/guides/releasing.md) | One App Store release end to end, with the provider and the CLI |
| [The apple CLI](docs/guides/cli.md) | What the CLI does, with a reference page per command group |
| [Using with OpenTofu](docs/guides/opentofu.md) | Installing, moving over from Terraform, and state encryption |
| [Troubleshooting](docs/guides/troubleshooting.md) | Apple's error messages, what they mean and how to fix them |

The [provider overview](docs/index.md) lists every resource by area, the Apple
behaviour that recurs across them, and what is left out on purpose. Every
resource and data source has its own page under [`docs/`](docs/).

## Status

The provider and the CLI are stable from 1.0.0.
[`COMPATIBILITY.md`](COMPATIBILITY.md) says what a release
may change and how a deprecation is announced. Releases are listed in
[`CHANGELOG.md`](CHANGELOG.md) and, for the CLI, [`cli/CHANGELOG.md`](cli/CHANGELOG.md).

## Development

```shell
make            # fmt + lint + install + generate
make test       # unit tests; no credentials needed
make testacc    # acceptance tests against the real API
make generate   # regenerate docs/ from the schemas, examples/ and templates/
make validate-examples  # terraform validate over every example
```

`docs/` is generated, so edit the schema, the example or the template it
comes from. Acceptance tests create real, sometimes permanent, records in an
Apple team: read [`ACCEPTANCE_TESTING.md`](ACCEPTANCE_TESTING.md) before
pointing them at one. [`CONTRIBUTING.md`](.github/CONTRIBUTING.md) covers the
rest.

Security problems go through [`SECURITY.md`](.github/SECURITY.md), not the
issue tracker.

## License

[MPL-2.0](LICENSE).
