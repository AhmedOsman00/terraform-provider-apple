---
page_title: "Pricing in Every Storefront"
subcategory: ""
description: |-
  Price an app, an in-app purchase or a subscription in all of the App Store's
  storefronts from one number, and choose where each one is sold.
---

# Pricing in Every Storefront

The App Store sells in about 175 storefronts, each with its own currency. This
guide covers pricing all of them from one number, and choosing where a product
is sold. It applies to all three kinds of product: an app, a one-time in-app
purchase and an auto-renewable subscription.

The three are priced in similar ways with one important difference. An app or
an in-app purchase takes a **base territory** and Apple converts its price
into every other storefront itself. A subscription has no base territory: you
set its price in each storefront, and the provider reads Apple's conversions
for you.

## A price is a price point

You never write a price as a number. Apple publishes a catalogue of **price
points**, and each one fixes the customer price and your proceeds in one
storefront. A price names a price point by its ID.

You find the ID by looking the price up in the catalogue:

```terraform
data "apple_app_price_points" "base" {
  app_id         = local.app_id
  territories    = ["USA"]
  customer_price = "2.99"
}

# data.apple_app_price_points.base.price_points[0].id
```

Each kind of product has its own catalogue:

| Product | Catalogue | Price resource |
|---|---|---|
| App | [`apple_app_price_points`](../data-sources/app_price_points.md) | [`apple_app_price_schedule`](../resources/app_price_schedule.md) |
| In-app purchase | [`apple_in_app_purchase_price_points`](../data-sources/in_app_purchase_price_points.md) | [`apple_in_app_purchase_price_schedule`](../resources/in_app_purchase_price_schedule.md) |
| Subscription | [`apple_subscription_price_points`](../data-sources/subscription_price_points.md) | [`apple_subscription_price_schedule`](../resources/subscription_price_schedule.md) |

Three rules follow from how Apple builds the IDs:

- **A price point belongs to one product.** Its ID encodes the product, the
  storefront and the price. A price point read for one subscription does not
  work on another, and an app's price points do not work on an in-app
  purchase.
- **Always pass `territories`.** Without it the catalogue covers every
  storefront and runs to tens of thousands of records. Apple applies the
  filter, so it is the difference between one request and hundreds.
- **`customer_price` is in the storefront's currency.** `9.99` in `USA` is
  dollars, and the same number in `EGY` is Egyptian pounds. The filter
  compares numbers, so `0`, `0.0` and `0.00` all match the free price point.

If no price point matches, `price_points` is empty and `price_points[0]` fails
the plan with an index error. Check the price in App Store Connect's price
list for that storefront.

## Where it is sold

Before you price everywhere, make the product available everywhere. Each kind
of product has an availability resource:

- [`apple_app_availability`](../resources/app_availability.md)
- [`apple_in_app_purchase_availability`](../resources/in_app_purchase_availability.md)
- [`apple_subscription_availability`](../resources/subscription_availability.md)

Storefronts are named by Apple's three-letter code (`USA`, `GBR`, `EGY`), not
the two-letter ISO code. To sell everywhere, read the list from
[`apple_territories`](../data-sources/territories.md) rather than typing it:

```terraform
data "apple_territories" "all" {}

resource "apple_subscription_availability" "monthly" {
  subscription_id       = apple_subscription.monthly.id
  available_territories = data.apple_territories.all.ids
}
```

Two things about availability are easy to get wrong:

- **Apple's default of "everywhere" ends when you set an availability.** A
  product whose availability was never set is sold in every storefront. Once
  Terraform manages the record, it is sold only where the list says.
- **`available_in_new_territories` is about the future.** It covers
  storefronts Apple opens later, not the ones that exist today. Left unset, a
  new availability gets `true`, App Store Connect's own default.

An app's availability takes a list of objects rather than codes, because each
storefront can have its own release date and pre-orders:

```terraform
resource "apple_app_availability" "this" {
  app_id                       = local.app_id
  available_in_new_territories = true

  territories = [
    for code in data.apple_territories.all.ids : { territory = code }
  ]
}
```

To stop selling in a storefront, remove it from the list.

## Apps and in-app purchases

An app or an in-app purchase has one price schedule. You give it a base
territory and that territory's price, and Apple converts the price into every
other storefront where the product is available:

```terraform
data "apple_in_app_purchase_price_points" "base" {
  in_app_purchase_id = apple_in_app_purchase.pro.id
  territories        = ["USA"]
  customer_price     = "4.99"
}

resource "apple_in_app_purchase_price_schedule" "pro" {
  in_app_purchase_id = apple_in_app_purchase.pro.id
  base_territory     = "USA"

  prices = [
    { price_point_id = data.apple_in_app_purchase_price_points.base.price_points[0].id },
  ]
}
```

That is the whole configuration for selling everywhere. Apple calls the
converted prices **equalized** prices.

An app's schedule works the same way with `app_id` and the app's own
catalogue. A free app is the price point whose `customer_price` is `0`, not
an app without a schedule. The app's `base_territory` must be one of its
storefronts, so create the availability first.

### Overriding one storefront

Each entry in `prices` beyond the base territory's sets that storefront's
price by hand and replaces the equalized one. The storefront is the price
point's own, so there is no territory to set:

```terraform
data "apple_in_app_purchase_price_points" "egy" {
  in_app_purchase_id = apple_in_app_purchase.pro.id
  territories        = ["EGY"]
  customer_price     = "199"
}

resource "apple_in_app_purchase_price_schedule" "pro" {
  in_app_purchase_id = apple_in_app_purchase.pro.id
  base_territory     = "USA"

  prices = [
    { price_point_id = data.apple_in_app_purchase_price_points.base.price_points[0].id },
    { price_point_id = data.apple_in_app_purchase_price_points.egy.price_points[0].id },
  ]
}
```

### Seeing what equalization charges

[`apple_app_price_point_equalizations`](../data-sources/app_price_point_equalizations.md)
and [`apple_in_app_purchase_price_point_equalizations`](../data-sources/in_app_purchase_price_point_equalizations.md)
read Apple's conversions of one price point. You do not need them to sell
everywhere. Use them to review the prices before you apply:

```terraform
data "apple_in_app_purchase_price_point_equalizations" "base" {
  price_point_id = data.apple_in_app_purchase_price_points.base.price_points[0].id
  territories    = ["GBR", "DEU", "JPN"]
}

output "prices" {
  value = {
    for point in data.apple_in_app_purchase_price_point_equalizations.base.price_points :
    point.territory_id => point.customer_price
  }
}
```

Or to fix every storefront's price where it is today. Apple moves equalized
prices when exchange rates or taxes change; a manual price stays where you set
it. Listing every equalized price point as a manual price turns the whole
schedule into manual prices:

```terraform
data "apple_in_app_purchase_price_point_equalizations" "all" {
  price_point_id = data.apple_in_app_purchase_price_points.base.price_points[0].id
}

resource "apple_in_app_purchase_price_schedule" "pro" {
  in_app_purchase_id = apple_in_app_purchase.pro.id
  base_territory     = "USA"

  # Apple may or may not list the base territory among the equalizations, so
  # merge it in rather than assume.
  prices = [
    for id in values(merge(
      data.apple_in_app_purchase_price_point_equalizations.all.price_point_ids,
      { USA = data.apple_in_app_purchase_price_points.base.price_points[0].id },
    )) : { price_point_id = id }
  ]
}
```

### Scheduling a change

A price with a `start_date` takes effect on that date. Dates are plain
`YYYY-MM-DD` dates, never timestamps. Keep the current price in the list
beside the new one:

```terraform
prices = [
  { price_point_id = data.apple_in_app_purchase_price_points.base.price_points[0].id },
  {
    price_point_id = data.apple_in_app_purchase_price_points.increase.price_points[0].id
    start_date     = "2027-03-01"
  },
]
```

Apple works out the end date of the price being replaced. The provider does
not copy that date into state, so the plan stays empty.

## Subscriptions

A subscription has no base territory. You set its price in each storefront, so
pricing everywhere means about 175 prices. The provider makes that one lookup
and one resource.

### 1. Availability first

Apple refuses every price on a subscription that has no availability yet, and
its error does not say so. It reads "An error occurred while processing the
pricing information". Nothing in a price refers to the availability, so add
it to `depends_on` yourself:

```terraform
data "apple_territories" "all" {}

resource "apple_subscription_availability" "annual" {
  subscription_id       = apple_subscription.annual.id
  available_territories = data.apple_territories.all.ids
}
```

The availability must also include every storefront you price. Apple refuses
a price in a storefront where the subscription is not sold.

### 2. One price, converted by Apple

Pick the one price you think in, then ask Apple what it converts to in every
other storefront.
[`apple_subscription_price_point_equalizations`](../data-sources/subscription_price_point_equalizations.md)
reads the same table App Store Connect's price page is built from, and its
`price_point_ids` maps each storefront code to the price point to use there:

```terraform
data "apple_subscription_price_points" "base" {
  subscription_id = apple_subscription.annual.id
  territories     = ["USA"]
  customer_price  = "99.99"
}

data "apple_subscription_price_point_equalizations" "annual" {
  price_point_id = data.apple_subscription_price_points.base.price_points[0].id
}

locals {
  # Apple may or may not list the base territory among the equalizations, so
  # merge it in rather than assume.
  annual_price_points = merge(
    { USA = data.apple_subscription_price_points.base.price_points[0].id },
    data.apple_subscription_price_point_equalizations.annual.price_point_ids,
  )
}
```

You cannot do this with the catalogue alone. `99.99` in the US is not `99.99`
or any round number anywhere else, so there is no `customer_price` to look up
for the other storefronts.

### 3. One schedule for every storefront

```terraform
resource "apple_subscription_price_schedule" "annual" {
  subscription_id = apple_subscription.annual.id

  prices = [
    for territory, id in local.annual_price_points : {
      territory_id   = territory
      price_point_id = id
    }
  ]

  depends_on = [apple_subscription_availability.annual]
}
```

`territory_id` is optional, because the price point already encodes its
storefront. Setting it makes the plan readable, and changing the price of an
approved subscription needs it for a storefront that has no price yet.

-> **Use the schedule, not `apple_subscription_price`.**
[`apple_subscription_price`](../resources/subscription_price.md) manages one
price in one storefront. A `for_each` over it gives 175 resources, 175
requests on apply, and a refresh that reads the whole price list once per
resource. The schedule writes the same prices in one request and reads them
back in one. Do not point both at the same subscription: before approval the
schedule replaces the whole set, so it removes the prices only the other
resource knows about.

### Changing the price

What the schedule does with a change depends on whether Apple has approved
the subscription.

**Before approval**, the prices are the subscription's starting prices, and a
write replaces them all.

**After approval**, a price already in effect cannot be removed, only
replaced by a later one. The schedule sends each changed storefront as a new
price with a start date:

- With no `start_date`, the change takes effect three days from today (UTC).
  Apple needs one to two days' notice, depending on the time zone.
- `preserve_current_price = true` keeps existing subscribers at the price
  they signed up at. Only new subscribers pay the new price.
- A storefront you remove from `prices` keeps its current price, and the apply
  warns that it was left in place. Later plans do not show it again. To stop
  selling there, remove it from the availability; Apple still lists the old
  price afterwards, and the provider ignores it.
- Apple refuses every price change while the subscription is in review. Apply
  again after the review.

To schedule an increase in one storefront, add it beside the current price:

```terraform
data "apple_subscription_price_points" "usa_increase" {
  subscription_id = apple_subscription.annual.id
  territories     = ["USA"]
  customer_price  = "119.99"
}

resource "apple_subscription_price_schedule" "annual" {
  subscription_id = apple_subscription.annual.id

  prices = concat(
    [
      for territory, id in local.annual_price_points : {
        territory_id   = territory
        price_point_id = id
      }
    ],
    [
      {
        territory_id           = "USA"
        price_point_id         = data.apple_subscription_price_points.usa_increase.price_points[0].id
        start_date             = "2027-03-01"
        preserve_current_price = true
      },
    ],
  )

  depends_on = [apple_subscription_availability.annual]
}
```

To change the price everywhere, change the base price. The equalizations, and
so every storefront, follow it.

A price changed by hand in App Store Connect shows up as drift: the plan puts
the configured price back.

### Offers

Introductory and promotional offers are priced with the same subscription
price points, one storefront at a time. Like prices, they need the
subscription's availability first, but they do not need the subscription to
have a price. See [Subscriptions and Offers](./subscriptions.md#introductory-offers).

## Prices cannot be undone

Apple has no delete for a price schedule or an availability. Destroying one of
these resources removes it from Terraform's state and prints a warning; the
last prices and storefronts stay in effect in App Store Connect:

| Resource | What a destroy does |
|---|---|
| The three price schedules | Nothing at Apple. The product keeps its prices. |
| The three availabilities | Nothing at Apple. The product stays on sale where it was. |
| `apple_subscription_price` | Deletes a price change that has not started. A price in effect stays. |

Deleting the product itself, an in-app purchase or a subscription, removes its
prices and availability with it. An app cannot be deleted through the API.

~> **Test on a scratch product.** A price applied by mistake to a live app
stays live until another apply changes it.

## Adopting existing prices

Every resource here imports by the product's ID: the app ID, the in-app
purchase ID or the subscription ID.

```shell
terraform import apple_subscription_price_schedule.annual 6743210987
```

After importing a subscription's prices, the state holds the price in effect
in each storefront. Past prices, and the old prices Apple keeps for existing
subscribers, are left out.

[`apple terraform export`](./adopting.md)
writes one `apple_subscription_price_schedule` per subscription, with the
price point IDs Apple holds and the `depends_on` on the availability.

## Where to go next

- [Subscriptions and Offers](./subscriptions.md): everything else a
  subscription needs, and its introductory and promotional offers.
- [App Store Listing](./app-store-listing.md): the rest of what the App Store
  shows for the app.
- [Troubleshooting](./troubleshooting.md#subscriptions-and-in-app-purchases):
  the pricing errors Apple returns and what causes each.
