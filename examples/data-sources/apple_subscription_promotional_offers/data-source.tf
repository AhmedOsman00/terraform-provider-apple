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

# Every promotional offer, ordered by reference name, each with its prices.
data "apple_subscription_promotional_offers" "all" {
  subscription_id = data.apple_subscriptions.pro_monthly.subscriptions[0].id
}

# Offers available in some territories only. The filter is sent to Apple.
data "apple_subscription_promotional_offers" "europe" {
  subscription_id = data.apple_subscriptions.pro_monthly.subscriptions[0].id
  territories     = ["GBR", "DEU", "FRA"]
}

# One offer, by the code the app requests it with.
data "apple_subscription_promotional_offers" "win_back" {
  subscription_id = data.apple_subscriptions.pro_monthly.subscriptions[0].id
  offer_code      = "win_back"
}

# The offer codes a server signing offers needs to know about.
output "offer_codes" {
  value = data.apple_subscription_promotional_offers.all.promotional_offers[*].offer_code
}
