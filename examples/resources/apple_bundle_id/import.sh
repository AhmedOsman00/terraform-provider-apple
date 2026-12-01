# By the bundle identifier you already know it by.
terraform import apple_bundle_id.app com.example.myapp

# Or by Apple's own ID. The two are told apart by the dot every bundle
# identifier has.
terraform import apple_bundle_id.app ABCD123456

# platform imports as UNIVERSAL, which is what Apple stores for every App ID.
# Setting it to IOS or MAC_OS afterwards is recorded in place, not a replacement.
