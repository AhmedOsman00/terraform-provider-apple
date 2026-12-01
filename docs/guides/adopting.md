---
page_title: "Adopting an Existing Account"
subcategory: ""
description: |-
  Bring an App Store Connect account that already has apps, products, signing
  and a team under Terraform without changing anything, using apple terraform
  export.
---

# Adopting an Existing Account

Most accounts have years of records before Terraform arrives: Bundle IDs,
profiles, an App Store listing, prices, subscriptions, TestFlight groups and a
team. This guide brings them under Terraform so that the **first plan changes
nothing**.

The `apple` CLI's [`apple terraform export`](./cli-terraform.md) does most of the work. It reads the
account and writes a configuration holding the values Apple holds, with an
`import` block beside every resource, and a notes file listing what it left
out and why.

## Why not write it by hand

You can import every resource by hand: each page lists its import ID, and
[Getting Started](./getting-started.md#importing-what-you-already-have)
collects them. The risk is in the configuration you write beside the import.
Any value that differs from Apple's is changed on the first apply, and some
changes cannot be taken back:

- A price typed as the wrong price point changes what customers pay, and a
  price schedule cannot be deleted.
- A `product_id` typed differently replaces the product. Apple never frees a
  product ID, so the real one is gone for good.
- A certificate imported as `apple_certificate` without its CSR is reissued,
  which revokes the one your builds are signed with.

The export writes Apple's values exactly as an import records them, so the
plan has nothing to change.

## Before you start

- **The CLI.** Install it from the
  [releases](https://github.com/AhmedOsman00/terraform-provider-apple/releases)
  or with `brew install --cask ahmedosman00/tap/apple`.
- **Credentials.** The CLI reads the same `APPLE_APP_STORE_CONNECT_*`
  variables as the provider. An **App Manager** key is enough, the team
  included: exporting only reads.
- **Terraform 1.5 or later**, for `import` blocks.

The export only reads. It writes nothing to Apple and never runs Terraform.

## 1. See what would be exported

`--list` reads the account and prints what an export would write, by app and
part, without writing anything:

```shell
apple terraform export --list
apple terraform export --list --app com.example.app
```

Use it to choose what goes into which configuration before you write files.

## 2. Decide how to split the account

One configuration for the whole account is the simplest, and what the export
writes with no flags. Larger teams usually want one configuration per app,
and one for what belongs to the whole account. The export is built for that
split:

| What | Belongs to | Export it with |
|---|---|---|
| App Store listing, products, TestFlight | One app | `--app` |
| The app's Bundle IDs and capabilities, and its profiles | One app | `--app` |
| Devices, merchant IDs, Pass Type IDs | The account | `--only devices,merchant-ids,pass-type-ids` |
| Users and invitations | The account | `--only team` |
| Certificates | The account | Never as resources; see [Certificates](#certificates) |

`--app` takes a bundle identifier or an App Store Connect ID, and can be
repeated. Under `--app`, an app owns its own Bundle ID and every one below it
(`com.example.app.widget`), except one that is another app's own Bundle ID
(`com.example.app.staging` goes with a staging app, if there is one). Bundle
IDs that look related but sit outside that prefix are listed in the notes
rather than guessed at.

The devices and certificates an app's profiles use are written as **data
sources** in the app's configuration, because they belong to the account. An
app's configuration can read them without being able to rename or revoke them
for every other app.

!> **Never let two configurations manage the same record.** Each would undo
the other's changes, and destroying one would delete what the other still
uses. The split above keeps every record in exactly one place. If you write
your own `--only` combinations, check the `--list` output for overlaps.

The parts `--only` accepts:

| Part | Writes |
|---|---|
| `listing` | The app's settings, categories, age rating, name and product page, versions, review details, phased release, price and storefronts |
| `products` | Subscriptions and in-app purchases with their localizations, availability, prices and offers |
| `testflight` | Beta groups, testers, the TestFlight page and the beta review details |
| `bundle-ids` | Bundle IDs and their capabilities |
| `profiles` | Provisioning profiles |
| `certificates` | Certificates, as data sources |
| `devices` | Devices: data sources under `--app`, resources when `--only` names it |
| `merchant-ids`, `pass-type-ids` | Merchant IDs and Pass Type IDs |
| `users`, `invitations` | The team |

`signing` is short for the six signing parts, `team` for `users` and
`invitations`, and `app` for `listing`. An explicit `--only` always wins:
`--app com.example.app --only users` exports only users.

## 3. Export

```shell
apple terraform export --out ./apple/example-app --app com.example.app
apple terraform export --out ./apple/account --only devices,merchant-ids,pass-type-ids,team
```

`--out` must be empty or not exist. The export refuses to write into a
directory that already holds files unless you pass `--force`, so it cannot
overwrite a configuration that already manages the account.

Each directory gets:

| File | Contents |
|---|---|
| `providers.tf` | The provider requirement and an empty `provider` block. Credentials come from the environment. |
| `<bundle_id>.tf` | The app's listing. |
| `<bundle_id>_products.tf`, `<bundle_id>_testflight.tf`, `<bundle_id>_signing.tf` | Its products, TestFlight and signing. |
| `signing.tf`, `team.tf` | The account's signing records and team, in an export without `--app`. |
| `variables.tf` | One sensitive variable per demo account password. |
| `EXPORT_NOTES.md` | What to check, and what was left out. |

Every resource sits beside its `import` block:

```terraform
import {
  to = apple_app_info.com_example_app
  id = "6478123456"
}
resource "apple_app_info" "com_example_app" {
  app_id           = "6478123456"
  primary_category = "PRODUCTIVITY"
}
```

Text from App Store Connect is written as data: a `${` in an app's subtitle is
escaped, so Terraform does not read it as an expression.

## 4. Plan, and expect only imports

```shell
cd ./apple/example-app
terraform init
terraform plan
```

The plan should report only imports, for example:

```text
Plan: 37 to import, 0 to add, 0 to change, 0 to destroy.
```

`EXPORT_NOTES.md` states the number to expect. Anything else is a mistake in
the export:

- **Do not apply a plan that destroys or replaces anything.**
- A change in place is safer, but it still writes to Apple. Find out why it
  is there first.

Either way, please
[open an issue](https://github.com/AhmedOsman00/terraform-provider-apple/issues)
with the plan output and the provider and CLI versions. You can fix the value
in the configuration and plan again in the meantime.

## 5. Read the notes

`EXPORT_NOTES.md` has two lists you should read before applying.

**Needs attention** lists records the export wrote but that you may want to
change, with what changing them would do. Typical entries:

- A Bundle ID with `platform = "UNIVERSAL"`, because Apple reports every
  Bundle ID that way. You can set `IOS` or `MAC_OS`; the change is recorded
  without replacing the Bundle ID.
- Age rating questions Apple holds no answer for. They are left out, which
  leaves them unanswered, and an unanswered questionnaire blocks submission.
- A demo account password, which Apple does not return. See
  [Demo account passwords](#demo-account-passwords).
- A price schedule, as a reminder that a change to it cannot be undone.
- A pending invitation, and when it lapses.

**Not in the configuration** lists what the export left out, and why. The
sections below cover each.

## 6. Apply, then remove the import blocks

```shell
terraform apply
```

The apply writes nothing to Apple; it records each record in state. After it,
the `import` blocks have done their job and can be deleted. Plan again: it
should report no changes.

## 7. Make it yours

The exported configuration uses Apple's IDs as literal strings and names
resources after bundle identifiers. That is what makes the first plan exact,
and it is fine to tidy once the records are in state, one change at a time,
planning after each. A plan that stays empty means the change was safe.

- **Rename resources** with `moved` blocks, so Terraform does not destroy and
  recreate them:

  ```terraform
  moved {
    from = apple_subscription.com_example_app_monthly
    to   = apple_subscription.monthly
  }
  ```

- **Replace literal IDs with references**, such as
  `apple_subscription_group.premium.id` for a `group_id`, or a lookup for an
  app ID:

  ```terraform
  data "apple_apps" "this" {
    bundle_id = "com.example.app"
  }

  locals {
    app_id = data.apple_apps.this.apps[0].id
  }
  ```

  The value is the same, so the plan stays empty.

- **Move text into variables or files**, for example product page text into
  a `locals` map per language, as the
  [App Store Listing](./app-store-listing.md) guide does.

- **Keep the provider requirement's lower bound.** `providers.tf` asks for
  the oldest provider release that imports every exported resource cleanly,
  and an upper bound at the next major version. An older provider could plan
  changes against the same configuration. Raising the lower bound later is
  fine.

## What the export leaves out

### Certificates

Certificates are always read through
[`apple_certificates`](../data-sources/certificates.md) data sources, and
exported profiles refer to them there:

```terraform
certificates = [data.apple_certificates.example_distribution.certificates[0].id]
```

Apple does not return a certificate's CSR, and importing an `apple_certificate`
with a CSR from any other key reissues it, which revokes the original. A data
source cannot reissue anything.

The catch is that Terraform does not renew a certificate it only reads. To
hand one over, import it as an `apple_certificate` with `csr_content` set to a
CSR made from the **same private key**. The provider sees that the keys match
and records the certificate without reissuing it. Then point the profiles at
the resource. [Code Signing](./code-signing.md#migrating-off-match-without-reissuing)
walks through it.

### Screenshots

App Store screenshots and the App Review screenshots of subscriptions and
in-app purchases are left out. Apple keeps the image bytes, not the files they
came from, and a re-downloaded image would not match Apple's checksum. To
manage them, add an `apple_app_screenshot_set`,
`apple_subscription_review_screenshot` or
`apple_in_app_purchase_review_screenshot` pointing at the original files. An
image whose content matches what Apple holds is adopted, not uploaded again.

### Demo account passwords

Apple does not return the password of the App Review or TestFlight demo
account. The export writes a sensitive variable for each, defaulting to
`null`, which leaves the password Apple holds alone. Set the variable to
manage it, for example from `TF_VAR_...` in CI. It is then stored in state in
plain text.

### Records that change with every build

Builds given to beta groups (`apple_beta_group_build`) and "What to Test"
notes (`apple_beta_build_localization`) belong to one build. They are better
written beside the pipeline that uploads the build; see
[TestFlight](./testflight.md).

### Everything else

- **Disabled devices and inactive profiles.** Neither can be used to sign
  anything.
- **Testers who joined through a public link.** They were not invited by
  address, so there is nothing to configure.
- **The Account Holder.** Apple's API cannot manage that person; see
  [Team and Access](./team.md#the-account-holder).
- **Records the provider has no resource for**: App Privacy, app preview
  videos, win-back offers and offer codes. They stay as they are in App Store
  Connect.

## Exporting again later

Records created after the export, in App Store Connect or by another tool,
are not in the configuration. To pick them up, export into a new directory
and copy the new blocks, with their `import` blocks, into your configuration:

```shell
apple terraform export --out /tmp/apple-new --app com.example.app
```

Never export over the managed configuration with `--force`. It would replace
your edited files with Apple's literal values and resource names.

## Where to go next

- [Code Signing](./code-signing.md): hand over certificates, and install
  signing material on machines and CI.
- [Releasing an App](./releasing.md): the next release, now that the listing is
  in Terraform.
- [Troubleshooting](./troubleshooting.md#plans-that-do-not-settle): what to
  check when a plan shows changes nobody made.
