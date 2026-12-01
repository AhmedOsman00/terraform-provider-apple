---
page_title: "App Store Listing"
subcategory: ""
description: |-
  Manage an app's App Store product page, age rating, review information,
  price and storefronts as configuration, in place of fastlane deliver or an
  EAS store config.
---

# App Store Listing

Everything a customer sees on the App Store, and everything App Review needs
before it will look at a version, can be managed with this provider: the name
and subtitle, the description and keywords, screenshots, categories, the age
rating, content rights, App Review contact details, the price and the
storefronts. This is the job fastlane `deliver` and an EAS `store.config.json`
do.

The [`examples/app-listing`](https://github.com/AhmedOsman00/terraform-provider-apple/tree/main/examples/app-listing)
module does all of it from a single `terraform.tfvars`. This guide explains how
the pieces fit together, so you can use that module or write your own.

## Before you start

- **The app must already exist.** Apple's API cannot create an app. Create it
  in App Store Connect (**Apps → +**), then read its ID with the
  [`apple_apps`](../data-sources/apps.md) data source:

  ```terraform
  data "apple_apps" "this" {
    bundle_id = "com.example.app"
  }

  locals {
    app_id = data.apple_apps.this.apps[0].id
  }
  ```

- **An API key with the App Manager role** is enough. See
  [Getting Started](./getting-started.md#creating-app-store-connect-api-credentials).

## Two kinds of metadata

A metadata file in fastlane or EAS is flat: one set of fields per language.
Apple stores those fields in two different records, and they behave
differently:

| Belongs to the app | Belongs to one version |
|---|---|
| Name, subtitle, privacy policy link | Description, keywords, promotional text, release notes, support and marketing links |
| Categories, age rating | Copyright, screenshots, App Review details |
| Stays the same from release to release | Starts as a copy of the previous version's, and is replaced when the next version is created |

The provider has a resource for each record, so the split shows up in your
configuration. The simplest way to keep a flat shape is one map per locale,
fed to both localization resources:

```terraform
locals {
  locales = {
    "en-US" = {
      name        = "Fenn"
      subtitle    = "Money, made simple"
      description = "Fenn tracks what you spend ..."
      keywords    = ["budget", "money", "expenses"]
    }
  }
}

resource "apple_app_info_localization" "this" {
  for_each = local.locales

  app_id   = local.app_id
  locale   = each.key
  name     = each.value.name
  subtitle = each.value.subtitle
}

resource "apple_app_store_version_localization" "this" {
  for_each = local.locales

  app_store_version_id = apple_app_store_version.this.id
  locale               = each.key
  description          = each.value.description
  keywords             = each.value.keywords
}
```

## The pieces

Each resource below has its own page with every attribute. This table shows
which one holds what, and whether Apple lets the provider create it.

| Resource | What it holds | Lifecycle |
|---|---|---|
| [`apple_app_settings`](../resources/app_settings.md) | Content rights, primary locale, server notification URLs | Adopts the app record. Destroy only drops state. |
| [`apple_app_info`](../resources/app_info.md) | Primary and secondary category | Adopts. Destroy only drops state. |
| [`apple_app_age_rating_declaration`](../resources/app_age_rating_declaration.md) | The age rating questionnaire | Adopts. Destroy only drops state. |
| [`apple_app_info_localization`](../resources/app_info_localization.md) | Name, subtitle, privacy policy link, per locale | Created and deleted, except the primary locale's, which cannot be deleted. |
| [`apple_app_store_version`](../resources/app_store_version.md) | The version number, copyright, release type, the attached build | Created. Deleted only while it is being prepared. |
| [`apple_app_store_version_localization`](../resources/app_store_version_localization.md) | Description, keywords, promotional text, release notes, links, per locale | Created, or adopted from the copy Apple made. |
| [`apple_app_screenshot_set`](../resources/app_screenshot_set.md) | The screenshots for one locale and one display size, in order | Created, or adopted from the copy Apple made. |
| [`apple_app_store_review_detail`](../resources/app_store_review_detail.md) | App Review contact, demo account, notes | Created, or adopted if the version has one. |
| [`apple_app_store_version_phased_release`](../resources/app_store_version_phased_release.md) | Whether the release rolls out over seven days | Created. Its presence is the setting. |
| [`apple_app_price_schedule`](../resources/app_price_schedule.md) | The price | Replaced on every change. Destroy only drops state. |
| [`apple_app_availability`](../resources/app_availability.md) | The storefronts the app sells in | Replaced on every change. Destroy only drops state. |

"Adopts" means Apple created the record along with the app. The resource
takes it over and updates it, and `terraform destroy` leaves it in App Store
Connect with a warning.

### Categories

Categories are constants such as `FINANCE` or `GAMES_PUZZLE`. List the valid
ones with [`apple_app_categories`](../data-sources/app_categories.md):

```terraform
resource "apple_app_info" "this" {
  app_id             = local.app_id
  primary_category   = "FINANCE"
  secondary_category = "PRODUCTIVITY"
}
```

Removing `secondary_category` from the configuration removes it at Apple too.

### Age rating

Apple works out the rating from your answers to a questionnaire of about 30
questions. Two rules matter:

- **The first apply must answer every question.** Apple refuses an update
  that leaves out a question it has never had an answer to. The error lists
  the missing attributes. Set each one to `NONE` or `false` where it does not
  apply.
- **Leaving an answer out is not the same as `NONE`.** An attribute you leave
  unset keeps whatever answer Apple already has.

Apple has revised the questionnaire. Newer questions, such as `loot_box`,
`messaging_and_chat` and `user_generated_content`, exist only in the new form,
and `age_rating_override_v2` replaces `age_rating_override`. A metadata file
written for the older questionnaire leaves those questions out.

### Keywords

`keywords` is a list in Terraform. Apple stores it as one comma-separated
string with a limit of 100 characters, commas included. The provider joins the
list without spaces and checks the joined length when you plan, so ten
keywords that are each short enough can still be too long together.

### Screenshots

One `apple_app_screenshot_set` holds the screenshots for one locale and one
display size, as a list of local file paths in display order:

```terraform
resource "apple_app_screenshot_set" "iphone" {
  app_store_version_localization_id = apple_app_store_version_localization.this["en-US"].id
  screenshot_display_type           = "APP_IPHONE_67"
  screenshots = [
    "screenshots/en-US/1-home.png",
    "screenshots/en-US/2-budget.png",
  ]
}
```

The provider tracks screenshots by **content**, not by file name. It compares
the MD5 checksum of each file with the checksum Apple holds, so:

- Editing an image plans an update. Renaming or moving the file does not.
- Reordering the list changes only the order. Nothing is uploaded again.
- A screenshot replaced in App Store Connect shows up as a change.

When Apple creates a new version, it copies the previous version's
screenshots. The resource adopts that copy, keeps the images that match your
files, and replaces the rest.

### Price and storefronts

A price is not a number. It is one of Apple's price points, looked up with
[`apple_app_price_points`](../data-sources/app_price_points.md). You set the
price in one base storefront, and Apple converts it for every other storefront.
A free app uses the price point whose price is `0`:

```terraform
data "apple_app_price_points" "free" {
  app_id         = local.app_id
  territories    = ["USA"]
  customer_price = "0"
}

resource "apple_app_price_schedule" "this" {
  app_id         = local.app_id
  base_territory = "USA"
  prices = [
    { price_point_id = data.apple_app_price_points.free.price_points[0].id },
  ]
}
```

To sell in every storefront, name them all. `available_in_new_territories`
only covers storefronts Apple opens later. The
[`apple_territories`](../data-sources/territories.md) data source lists the
ones that exist now:

```terraform
data "apple_territories" "all" {}

resource "apple_app_availability" "this" {
  app_id                       = local.app_id
  available_in_new_territories = true
  territories                  = [for code in data.apple_territories.all.ids : { territory = code }]
}
```

~> **Price and availability cannot be undone.** Apple has no delete for
either. Destroying the resource leaves the last price and storefronts in
place.

[Pricing in Every Storefront](./pricing.md) covers manual prices per
storefront, scheduled changes, and in-app purchase and subscription prices.

### App Review details

`apple_app_store_review_detail` holds the contact App Review calls, the demo
account they sign in with, and your notes. **The demo account password is
stored in Terraform state in plain text.** The attribute is marked sensitive,
which hides it from plan output but not from state. Read it from a secret
store rather than a `.tfvars` file, and use an account made only for App
Review.

## When writes are refused

Apple locks the app-level records (name, subtitle, categories and age rating)
while a version is in review, and unlocks them when the next version is being
prepared. An apply during that time fails with "App Info Not Editable". Plans
made during that time show no changes for those resources. Apply again once
the review is over.

The version-level records can only be changed while the version is being
prepared. Once a version is released, changing `version_string` starts the
next one: the provider replaces the released version rather than trying to
edit it.

## What you still do outside Terraform

| Step | Why it is not a resource | How to do it |
|---|---|---|
| App Privacy questionnaire | Apple's API has no endpoint for it | App Store Connect → App Privacy. Answered once per app. |
| App preview videos | Not supported yet | App Store Connect |
| Uploading the build | A one-time action, not state | `apple build upload`, Xcode or Transporter |
| Export compliance | It belongs to the build | `ITSAppUsesNonExemptEncryption` in `Info.plist` |
| Submitting for review | A one-time action; a resource would cancel the review on destroy | `apple release submit` |

[Releasing an App](./releasing.md) puts these steps in order, together with
attaching the build through `build_number`.

## Migrating from fastlane deliver

[Migrating from fastlane](./migrating-from-fastlane.md) maps every fastlane
tool and gives the order to move in.

`deliver` keeps metadata as text files, one per field, under
`fastlane/metadata/<locale>/`. Terraform can read those files directly, so you
can move to the provider without moving your text:

```terraform
locals {
  metadata_dir = "${path.module}/fastlane/metadata"
  locale_names = ["en-US", "de-DE"]

  field = {
    for locale in local.locale_names : locale => {
      for name in ["name", "subtitle", "privacy_url", "description", "keywords",
      "promotional_text", "release_notes", "support_url", "marketing_url"] :
      name => (
        fileexists("${local.metadata_dir}/${locale}/${name}.txt")
        ? trimspace(file("${local.metadata_dir}/${locale}/${name}.txt"))
        : null
      )
    }
  }
}

resource "apple_app_info_localization" "this" {
  for_each = local.field

  app_id             = local.app_id
  locale             = each.key
  name               = each.value.name
  subtitle           = each.value.subtitle
  privacy_policy_url = each.value.privacy_url
}

resource "apple_app_store_version_localization" "this" {
  for_each = local.field

  app_store_version_id = apple_app_store_version.this.id
  locale               = each.key
  description          = each.value.description
  keywords             = each.value.keywords == null ? null : [for k in split(",", each.value.keywords) : trimspace(k)]
  promotional_text     = each.value.promotional_text
  whats_new            = each.value.release_notes
  support_url          = each.value.support_url
  marketing_url        = each.value.marketing_url
}
```

The other `deliver` files map like this:

| `deliver` file | Attribute |
|---|---|
| `copyright.txt` | `apple_app_store_version.copyright` |
| `primary_category.txt`, `secondary_category.txt` | `apple_app_info.primary_category`, `secondary_category`. Check the values against `apple_app_categories`, because the names differ. |
| `review_information/first_name.txt`, `last_name.txt`, `email_address.txt`, `phone_number.txt` | `apple_app_store_review_detail.contact_*` |
| `review_information/demo_user.txt`, `demo_password.txt`, `notes.txt` | `apple_app_store_review_detail.demo_account_name`, `demo_account_password`, `notes` |
| `Deliverfile` `price_tier` | Not available: Apple retired price tiers. Use `apple_app_price_schedule` with a price point. |
| `Deliverfile` `app_rating_config_path` | `apple_app_age_rating_declaration` |

To bring an app's current listing under Terraform without retyping it,
`apple terraform export --app <bundle_id> --only listing` writes the
configuration from what App Store Connect holds now, with an `import` block for
each record. See
[Adopting an Existing Account](./adopting.md).
