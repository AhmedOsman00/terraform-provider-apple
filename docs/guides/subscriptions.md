---
page_title: "Subscriptions and Offers"
subcategory: ""
description: |-
  Set up auto-renewable subscriptions from the group down to the review
  screenshot, and give them introductory and promotional offers.
---

# Subscriptions and Offers

An auto-renewable subscription is made of several Apple records, and the
provider manages each as its own resource. This guide puts them together into
a subscription that can be submitted for review, then adds the two kinds of
offer Apple lets you manage through its API.

Pricing has its own guide, [Pricing in Every Storefront](./pricing.md). This
guide covers only what pricing needs from the rest.

## Before you start

The app must already exist in App Store Connect. Apple's API cannot create an
app, so look it up:

```terraform
data "apple_apps" "this" {
  bundle_id = "com.example.app"
}

locals {
  app_id = data.apple_apps.this.apps[0].id
}
```

An API key with the **App Manager** role is enough.

## The pieces

| Resource | What it is | Customers see it |
|---|---|---|
| [`apple_subscription_group`](../resources/subscription_group.md) | The set of plans a customer chooses between. One plan per group can be active at a time. | No |
| [`apple_subscription_group_localization`](../resources/subscription_group_localization.md) | The group's name in one language, shown above the plans and in Settings. | Yes |
| [`apple_subscription`](../resources/subscription.md) | One plan: its product ID, renewal period and level in the group. | No |
| [`apple_subscription_localization`](../resources/subscription_localization.md) | The plan's name and description in one language. | Yes |
| [`apple_subscription_availability`](../resources/subscription_availability.md) | The storefronts the plan is sold in. | No |
| [`apple_subscription_price_schedule`](../resources/subscription_price_schedule.md) | The plan's price in each storefront. | Yes |
| [`apple_subscription_review_screenshot`](../resources/subscription_review_screenshot.md) | A screenshot of the purchase screen, for App Review. | No |
| [`apple_subscription_introductory_offer_schedule`](../resources/subscription_introductory_offer_schedule.md) | Free trials and discounts for new subscribers. | Yes |
| [`apple_subscription_promotional_offer`](../resources/subscription_promotional_offer.md) | A discount your app offers existing or lapsed subscribers. | Yes |

The `name` on a group and on a subscription is a reference name for App Store
Connect and sales reports. Customers read the names on the localizations.

## A complete subscription

A new subscription is in the `MISSING_METADATA` state. It leaves that state
once it has a localization and a price, and a price needs an availability
first. This configuration creates everything a monthly plan needs:

```terraform
resource "apple_subscription_group" "pro" {
  app_id         = local.app_id
  reference_name = "Pro"
}

resource "apple_subscription_group_localization" "pro_en" {
  group_id = apple_subscription_group.pro.id
  locale   = "en-US"
  name     = "Example Pro"
}

resource "apple_subscription" "monthly" {
  group_id            = apple_subscription_group.pro.id
  product_id          = "com.example.app.pro.monthly"
  name                = "Pro Monthly"
  subscription_period = "ONE_MONTH"
  group_level         = 1
  review_note         = "Sign in with the demo account, then open Settings > Upgrade."
}

resource "apple_subscription_localization" "monthly_en" {
  subscription_id = apple_subscription.monthly.id
  locale          = "en-US"
  name            = "Pro Monthly"
  description     = "Every Pro feature, billed monthly."
}

data "apple_territories" "all" {}

resource "apple_subscription_availability" "monthly" {
  subscription_id       = apple_subscription.monthly.id
  available_territories = data.apple_territories.all.ids
}

data "apple_subscription_price_points" "monthly_usa" {
  subscription_id = apple_subscription.monthly.id
  territories     = ["USA"]
  customer_price  = "9.99"
}

data "apple_subscription_price_point_equalizations" "monthly" {
  price_point_id = data.apple_subscription_price_points.monthly_usa.price_points[0].id
}

resource "apple_subscription_price_schedule" "monthly" {
  subscription_id = apple_subscription.monthly.id

  prices = [
    for territory, id in merge(
      { USA = data.apple_subscription_price_points.monthly_usa.price_points[0].id },
      data.apple_subscription_price_point_equalizations.monthly.price_point_ids,
    ) : { territory_id = territory, price_point_id = id }
  ]

  # Nothing in a price refers to the availability, so state the order.
  depends_on = [apple_subscription_availability.monthly]
}

resource "apple_subscription_review_screenshot" "monthly" {
  subscription_id = apple_subscription.monthly.id
  file            = "${path.module}/review/paywall.png"
}
```

After `terraform apply` the subscription reads `READY_TO_SUBMIT`. Submitting it
for review is the one step left, and it happens in App Store Connect (see
[What you still do outside Terraform](#what-you-still-do-outside-terraform)).

### Product IDs are used up for good

`product_id` is what your app passes to StoreKit. It must be unique across the
whole developer account, and Apple **never frees one**, even after the
subscription is deleted and even if it was never approved. Changing
`product_id` replaces the subscription, so the old ID is lost too. Choose IDs
you will keep.

The reference `name` must also be unique among the app's subscriptions and
in-app purchases. Unlike a product ID, a name is freed when the product is
deleted.

### Levels within a group

`group_level` ranks the plans in a group, with `1` the highest. The level
decides what happens when a subscriber switches plans:

- A move to a higher level is an **upgrade**, and takes effect at once.
- A move to a lower level is a **downgrade**, and takes effect at the next
  renewal.
- A move between plans on the same level is a **crossgrade**. A monthly and a
  yearly plan of the same service usually share a level.

A subscription cannot move to another group. `group_id` is fixed when it is
created.

### Localizations

Add one localization per language, for the group and for each subscription.
The locale must be one the app supports. Apple counts the limits in
characters, so a name in Arabic or Japanese gets the same room as one in
English:

| Field | Limit |
|---|---|
| Group localization `name`, `custom_app_name` | 30 |
| Subscription localization `name` | 35 |
| Subscription localization `description` | 55 |

The provider checks these at plan time. Changing the text of an approved
localization sends it back to App Review, and the old text stays live until the
change is approved.

A `locals` map keeps the languages in one place:

```terraform
locals {
  monthly_text = {
    "en-US" = { name = "Pro Monthly", description = "Every Pro feature, billed monthly." }
    "de-DE" = { name = "Pro Monatlich", description = "Alle Pro-Funktionen, monatlich." }
  }
}

resource "apple_subscription_localization" "monthly" {
  for_each = local.monthly_text

  subscription_id = apple_subscription.monthly.id
  locale          = each.key
  name            = each.value.name
  description     = each.value.description
}
```

### The review screenshot

App Review asks for a screenshot of the purchase screen. A subscription holds
one. The provider tracks the file by its content: editing the image uploads it
again, and moving or renaming the file changes nothing. A screenshot replaced
by hand in App Store Connect shows up as a change on the next plan.

## Introductory offers

An introductory offer is a free trial or a discount for a customer who has not
subscribed to any plan in the group before. Apple shows it automatically to
customers who qualify; your app does not have to ask for it.

There are three kinds, set by `offer_mode`:

| `offer_mode` | The customer pays | `price_point_id` |
|---|---|---|
| `FREE_TRIAL` | Nothing for `duration` | Not allowed |
| `PAY_AS_YOU_GO` | A reduced price each billing period, for `number_of_periods` periods | Required |
| `PAY_UP_FRONT` | A reduced price once, for the whole `duration` | Required |

An introductory offer applies in **one storefront**, and a storefront holds one
at a time. To offer a trial everywhere, use
[`apple_subscription_introductory_offer_schedule`](../resources/subscription_introductory_offer_schedule.md),
which manages every storefront's offer in one resource and creates them in one
request:

```terraform
data "apple_subscription_price_points" "intro_usa" {
  subscription_id = apple_subscription.monthly.id
  territories     = ["USA"]
  customer_price  = "0.99"
}

resource "apple_subscription_introductory_offer_schedule" "monthly" {
  subscription_id = apple_subscription.monthly.id

  offers = concat(
    # A one-week free trial everywhere except the United States...
    [
      for territory in data.apple_territories.all.ids : {
        territory_id      = territory
        offer_mode        = "FREE_TRIAL"
        duration          = "ONE_WEEK"
        number_of_periods = 1
        price_point_id    = null
      } if territory != "USA"
    ],
    # ...which gets three months at 0.99 instead.
    [
      {
        territory_id      = "USA"
        offer_mode        = "PAY_AS_YOU_GO"
        duration          = "ONE_MONTH"
        number_of_periods = 3
        price_point_id    = data.apple_subscription_price_points.intro_usa.price_points[0].id
      },
    ],
  )

  depends_on = [apple_subscription_availability.monthly]
}
```

`price_point_id = null` is written out in the free trials so that both lists
passed to `concat` have the same shape.

What to know about the schedule:

- **It needs an availability, and nothing else.** Without one, Apple answers
  "You need to set up availabilities first". The availability does not have to
  include the offer's storefronts, and the subscription does not need a price.
- **Only `end_date` changes in place.** It is the only field Apple lets you
  change on an existing offer. Changing anything else deletes that storefront's
  offer and creates a new one. Removing `end_date` clears it at Apple.
- **It owns every introductory offer on the subscription.** An apply deletes
  the offers the configuration does not list, including ones added in App
  Store Connect. So do not use it beside the single
  [`apple_subscription_introductory_offer`](../resources/subscription_introductory_offer.md)
  on the same subscription.
- **It refuses a subscription that already has offers.** Creating it would
  delete them without the plan showing it. Import the schedule instead, by the
  subscription ID, and the plan then shows exactly what will change.
- **Destroying it deletes the offers.** Unlike prices, Apple lets an offer be
  withdrawn.

`duration` and `number_of_periods` must fit the mode and the subscription's
period. For `PAY_AS_YOU_GO`, `duration` is the subscription's own period.
Apple checks the other combinations itself and rejects the ones it does not
allow.

To read the offers a subscription has, for example to check a schedule
created by hand, use
[`apple_subscription_introductory_offers`](../data-sources/subscription_introductory_offers.md).

## Promotional offers

A promotional offer is a discount **your app** offers to someone who is
subscribed now or was before, for example to keep a subscriber who is about
to cancel. Apple never shows it on its own. The app asks StoreKit for it by
`offer_code`, with a signature your server creates using an In-App Purchase
key. The provider creates the offer; signing requests is your server's job.

Unlike an introductory offer, one promotional offer covers many storefronts.
`prices` lists the storefronts, each with its price point. A free offer lists
storefronts only:

```terraform
resource "apple_subscription_promotional_offer" "stay" {
  subscription_id   = apple_subscription.monthly.id
  name              = "Stay a month free"
  offer_code        = "stay_free_month"
  offer_mode        = "FREE_TRIAL"
  duration          = "ONE_MONTH"
  number_of_periods = 1

  prices = [
    for territory in data.apple_territories.all.ids : { territory_id = territory }
  ]

  depends_on = [apple_subscription_availability.monthly]
}
```

A paid offer takes a price point per storefront, which the equalizations give
you from one base price, the same way they do for the subscription's own
price:

```terraform
data "apple_subscription_price_points" "half_usa" {
  subscription_id = apple_subscription.monthly.id
  territories     = ["USA"]
  customer_price  = "4.99"
}

data "apple_subscription_price_point_equalizations" "half" {
  price_point_id = data.apple_subscription_price_points.half_usa.price_points[0].id
}

resource "apple_subscription_promotional_offer" "half_price" {
  subscription_id   = apple_subscription.monthly.id
  name              = "Half price for three months"
  offer_code        = "half_price_3m"
  offer_mode        = "PAY_AS_YOU_GO"
  duration          = "ONE_MONTH"
  number_of_periods = 3

  prices = [
    for territory, id in merge(
      { USA = data.apple_subscription_price_points.half_usa.price_points[0].id },
      data.apple_subscription_price_point_equalizations.half.price_point_ids,
    ) : { territory_id = territory, price_point_id = id }
  ]

  depends_on = [apple_subscription_availability.monthly]
}
```

What to know about promotional offers:

- **`offer_code` takes letters, digits, underscores and periods only**, and is
  unique within the subscription. It is the identifier your app sends, so
  changing it replaces the offer and breaks the app versions that use the old
  one.
- **Only `prices` changes in place.** Adding or removing a storefront, or
  changing a price, updates the offer. Changing the mode, duration, periods or
  code replaces it.
- **It needs an availability**, like an introductory offer, and no price on
  the subscription.
- Import by `<subscription_id>/<offer_code>`, the code your app already uses,
  or by Apple's offer ID.

[`apple_subscription_promotional_offers`](../data-sources/subscription_promotional_offers.md)
lists a subscription's promotional offers.

### Offers not covered

**Win-back offers** and **offer codes** (the codes customers redeem) are not
managed by the provider yet. Set them up in App Store Connect. They do not
conflict with anything the provider manages.

## What you still do outside Terraform

- **Submitting for review.** A subscription is reviewed like an app version.
  Apple requires an app's first subscription to be submitted together with a
  new app version: add it to the version's **In-App Purchases and
  Subscriptions** section in App Store Connect before you submit the version.
  Later subscriptions can be submitted on their own. `apple release submit`
  submits the app version only.
- **Agreements, tax and banking.** Apple sells nothing until the Paid Apps
  agreement is active in App Store Connect.
- **Testing purchases.** Sandbox testers and StoreKit configuration files are
  outside the provider.

## What a destroy does

| Resource | What a destroy does |
|---|---|
| `apple_subscription_group` | Deletes the group. Apple refuses while it holds a subscription that has been approved. |
| `apple_subscription`, the localizations, the review screenshot | Deletes them. A product ID stays used up after its subscription is deleted. |
| `apple_subscription_availability`, `apple_subscription_price_schedule` | Nothing at Apple, and a warning. Neither can be deleted; deleting the subscription removes them. |
| `apple_subscription_introductory_offer_schedule`, `apple_subscription_promotional_offer` | Deletes the offers. |

Apple deletes only a subscription that has never been approved. Once one has
been on sale, destroying it fails: remove it from sale in App Store Connect
instead, and remove it from the configuration with a `removed` block or
`terraform state rm`.

## Adopting existing subscriptions

Every resource here can be imported. The import IDs are listed on each
resource page and in
[Getting Started](./getting-started.md#importing-what-you-already-have). The
group is the only one that needs the app ID as well
(`<app_id>/<group_id>`), because Apple never reports which app a group belongs
to.

[`apple terraform export`](./getting-started.md#exporting-an-existing-account)
writes the whole subscription tree for an app: groups, subscriptions, their
localizations, availability, one price schedule per subscription, one
introductory offer schedule per subscription that has offers, and the
promotional offers. Review screenshots are left out, because the original
files cannot be recovered.

## Where to go next

- [Pricing in Every Storefront](./pricing.md): price changes after approval,
  scheduled increases, and keeping existing subscribers at their price.
- [Troubleshooting](./troubleshooting.md#subscriptions-and-in-app-purchases):
  the errors Apple returns for subscriptions and offers.
