# The parent Bundle ID's Apple ID, then the capability's.
terraform import apple_bundle_id_capability.push ABCD123456/ABCD123456_PUSH_NOTIFICATIONS

# A bare capability ID works too. Apple composes it from the parent's ID and
# the capability type, so the parent is recovered from it and confirmed against
# the parent's capabilities before anything is written to state.
terraform import apple_bundle_id_capability.push ABCD123456_PUSH_NOTIFICATIONS
