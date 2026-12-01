# By profile name, or by Apple's ID.
terraform import apple_profile.app_store "My Example App App Store"
terraform import apple_profile.app_store 9ZX8C7V6B5

# The Bundle ID, certificates and devices are read from the profile's
# relationships, so a configuration naming the same ones plans no change.
