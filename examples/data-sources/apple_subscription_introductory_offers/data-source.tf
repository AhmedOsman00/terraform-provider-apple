data "apple_apps" "example" {
  bundle_id = "com.example.app"
}

data "apple_subscription_groups" "premium" {
  app_id = data.apple_apps.example.apps[0].id
}

data "apple_subscriptions" "pro_monthly" {
  group_id           = data.apple_subscription_groups.premium.subscription_groups[0].id
  product_id_pattern = "^com\\.example\\.app\\.pro\\.monthly$"
}

# Every introductory offer, one per territory, ordered by territory.
data "apple_subscription_introductory_offers" "all" {
  subscription_id = data.apple_subscriptions.pro_monthly.subscriptions[0].id
}

# Some territories only. The filter is sent to Apple.
data "apple_subscription_introductory_offers" "europe" {
  subscription_id = data.apple_subscriptions.pro_monthly.subscriptions[0].id
  territories     = ["GBR", "DEU", "FRA"]
}

# Free trials only, latest-ending first.
data "apple_subscription_introductory_offers" "trials" {
  subscription_id = data.apple_subscriptions.pro_monthly.subscriptions[0].id
  offer_mode      = "FREE_TRIAL"
  sort_by         = "end_date"
  sort_order      = "desc"
}

# Which territories have no offer yet.
output "territories_without_offer" {
  value = setsubtract(
    ["USA", "GBR", "DEU", "FRA"],
    data.apple_subscription_introductory_offers.all.introductory_offers[*].territory_id,
  )
}
