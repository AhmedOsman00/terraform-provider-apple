# Promotional offers import as "<subscription_id>/<offer_code>", using the code
# the app already requests the offer by. Apple's own offer ID, as the
# apple_subscription_promotional_offers data source reports it, works too.
terraform import apple_subscription_promotional_offer.win_back 6739472901/win_back
