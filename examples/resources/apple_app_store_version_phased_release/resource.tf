resource "apple_app_store_version" "v1_2" {
  app_id         = "1234567890"
  platform       = "IOS"
  version_string = "1.2.0"
}

# Release 1.2.0 over seven days to users with automatic updates. The rollout
# starts when the version goes live; pause, resume or finish it with
# `apple release phased pause|resume|complete 1.2.0`.
resource "apple_app_store_version_phased_release" "v1_2" {
  app_store_version_id = apple_app_store_version.v1_2.id
}

output "rollout" {
  value = {
    state = apple_app_store_version_phased_release.v1_2.state
    day   = apple_app_store_version_phased_release.v1_2.current_day_number
  }
}
