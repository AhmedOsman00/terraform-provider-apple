data "apple_apps" "example" {
  bundle_id = "com.example.app"
}

resource "apple_subscription_group" "premium" {
  app_id         = data.apple_apps.example.apps[0].id
  reference_name = "Premium"
}

resource "apple_subscription" "pro_monthly" {
  group_id            = apple_subscription_group.premium.id
  product_id          = "com.example.app.pro.monthly"
  name                = "Pro Monthly"
  subscription_period = "ONE_MONTH"
}

resource "apple_subscription_availability" "pro_monthly" {
  subscription_id       = apple_subscription.pro_monthly.id
  available_territories = ["USA", "GBR"]
}

# A free month the app offers a subscriber who is about to cancel. The app asks
# StoreKit for the offer by offer_code, with a signature your server computes.
# A free offer names territories and no price points.
resource "apple_subscription_promotional_offer" "win_back" {
  subscription_id   = apple_subscription.pro_monthly.id
  name              = "Win back"
  offer_code        = "win_back"
  offer_mode        = "FREE_TRIAL"
  duration          = "ONE_MONTH"
  number_of_periods = 1

  # The one attribute that changes in place: adding or removing a territory
  # updates this offer rather than replacing it.
  prices = [
    { territory_id = "USA" },
    { territory_id = "GBR" },
  ]

  depends_on = [apple_subscription_availability.pro_monthly]
}

# Three months at a reduced price, priced in every territory the subscription
# sells in from one base price: the equalization gives the equivalent point in
# each territory.
data "apple_subscription_price_points" "usa_discount" {
  subscription_id = apple_subscription.pro_monthly.id
  territories     = ["USA"]
  customer_price  = "1.99"
}

data "apple_subscription_price_point_equalizations" "discount" {
  price_point_id = data.apple_subscription_price_points.usa_discount.price_points[0].id
  territories    = ["GBR"]
}

resource "apple_subscription_promotional_offer" "three_months_discount" {
  subscription_id   = apple_subscription.pro_monthly.id
  name              = "Three months discount"
  offer_code        = "three_months_discount"
  offer_mode        = "PAY_AS_YOU_GO"
  duration          = "ONE_MONTH"
  number_of_periods = 3

  prices = [
    for territory, point in merge(
      data.apple_subscription_price_point_equalizations.discount.price_point_ids,
      { USA = data.apple_subscription_price_points.usa_discount.price_points[0].id },
    ) : { territory_id = territory, price_point_id = point }
  ]

  depends_on = [apple_subscription_availability.pro_monthly]
}
