---
page_title: "Troubleshooting"
subcategory: ""
description: |-
  What App Store Connect's error messages mean, why they happen, and how to
  fix them, plus the warnings and plans that look wrong but are not.
---

# Troubleshooting

App Store Connect often reports a problem in terms of its own records rather
than your configuration. Its message may name an attribute you never set, or
name nothing at all. Where the provider can tell what went wrong, it replaces
Apple's message with a diagnostic that names the cause, and keeps Apple's text
in it. This page lists those diagnostics and the Apple messages behind them, by
area.

Search this page for a few words from the error you got. The heading of each
entry is the diagnostic's title, and Apple's own text, where it is
recognisable, is quoted under it.

## Credentials and connection

### `authentication failed (status 401)`

App Store Connect rejected the token. Check that the three values come from
the same key: the issuer ID, the key ID, and the contents of the `.p8` file
that key ID belongs to. A revoked key also fails this way. The provider does
not retry a 401, because signing again with the same key gives the same
result.

### `400 ENTITY_INVALID` "JSON processing failed" on every request

This error is about the token, not the request body. The usual cause is
`scope = []` in the provider block. Apple refuses a token whose scope claim is
empty. Remove the `scope` attribute entirely, rather than setting it to an
empty list.

### `403` "Not Permitted To Manage Users"

`apple_user` and `apple_user_invitation` need an API key with the **Admin**
role. An **App Manager** key can read the team and not change it. Everything
else in the provider works with App Manager.

### Requests time out, or fail with `500` / `503`

App Store Connect sometimes stalls a request or answers a `500`. Reads,
updates and deletes are retried on these, up to `max_retries` times (4 by
default). A request that creates something is retried only on `429`, because
a `500` can arrive after Apple created the record. If a create fails this way,
run `terraform apply` again. If that apply reports that the record already
exists, Apple created it the first time: import it rather than creating it
again.

On a large configuration, raise `request_timeout` (default `30s`) or lower
Terraform's `-parallelism`.

## Code signing

### "Certificate Quota Exceeded"

Apple limits how many certificates of each type a team can hold, and the
limit on distribution certificates is small. Revoke an unused one in the developer
portal, or adopt it by serial number rather than issuing another: see
[Code Signing](./code-signing.md#migrating-off-match-without-reissuing).

### Changing `csr_content` plans a replacement of the certificate

A certificate cannot be changed, so a new CSR issues a new certificate and
revokes the old one. The one exception is a certificate that was imported:
there, a CSR made from the **same private key** is recorded without
replacement. If the plan still replaces, the CSR comes from a different key,
and the provider warns you about it.

### "Ambiguous Certificate Name" on import

Apple names a certificate after the person or team it was issued to, so a
team's certificates often share a name. Import by serial number or by Apple's
certificate ID instead.

### "Device Already Exists"

Apple cannot delete a device. A device destroyed by Terraform is only
disabled, and registering its UDID again fails. Import the existing device
and set `status = "ENABLED"`.

### "Invalid Certificate" / "Invalid Device" on a profile

A profile names a certificate or device that is revoked, disabled, or of a
kind the profile type does not accept. For example, a development profile
needs a development certificate, and an App Store profile takes no devices.

### "Bundle ID ... already exists"

The identifier is registered, possibly by another team: Bundle IDs are unique
across all of Apple. If it is your team's, import it:
`terraform import apple_bundle_id.<name> com.example.app`.

## App Store listing

### "You cannot create a new version of the App in the current state"

An app can have only one version being prepared per platform. This message
means one already exists, usually an earlier version that has not been
released yet. Import it instead of creating another:

```shell
terraform import apple_app_store_version.<name> <app_id>/IOS/<version_string>
```

To start the next version once the current one is released, change
`version_string`. The provider replaces a released version rather than
editing it.

### "Age Rating Questionnaire Incomplete"

Apple refuses an age rating update that leaves out any question it has
never had an answer to. The diagnostic lists the attributes to set: set each
one to `NONE` or `false` where it does not apply. Once every question has
been answered, later updates can leave answers out. If the diagnostic lists
questions the provider has no attribute for, answer those in App Store Connect
under **App Information → Age Rating**, then apply again.

### "App Info Not Editable" / "Age Rating Declaration Not Editable"

The app's information record is locked while a version is in review, and
Apple will not take changes to the name, subtitle, categories or age rating
until the review ends. Apply again once it has. A plan made during that
time shows no changes for these resources, because the provider keeps their
state instead of reporting them as deleted.

### "Release Notes Not Accepted"

Apple refuses `whats_new` on an app's first version, because there is nothing
new about it, and requires it on every version after that. Leave it unset for
the first release.

### Keywords rejected at plan time

`keywords` is a list in Terraform, but Apple stores it as one comma-separated
string with a 100-character limit, commas included. The plan reports the
joined length. Shorten or drop keywords until it fits.

### "Base Territory Rejected"

An app price schedule's `base_territory` must be one of the storefronts where
the app is available. Add it to `apple_app_availability` first.

### "Pre-Order Rejected"

A storefront with `pre_order_enabled` needs a `release_date` in the future, and
pre-orders cannot be turned on in a storefront where the app is already on
sale.

### "Streamlined Purchasing Cannot Be Changed"

Once streamlined purchasing is on for an app that is live, Apple does not
reliably turn it off again.

### The submission is stuck in `WAITING_FOR_EXPORT_COMPLIANCE`

The export compliance answer belongs to the build, not the version. Set
`ITSAppUsesNonExemptEncryption` in the app's `Info.plist` and upload a new
build, or answer the question for this build in App Store Connect.

### App Store Connect says App Privacy is missing

Apple's API has no endpoint for the App Privacy questionnaire, so the provider
cannot answer it. Answer it once in App Store Connect under **App Privacy**.
The answers apply to the app, not to a version, so later releases do not ask
again.

## Subscriptions and in-app purchases

### `409` "An error occurred while processing the pricing information"

Apple's message does not say what is wrong. The usual cause is that the
subscription has **no availability yet**. Apple needs one before it accepts
any price. Add an `apple_subscription_availability`, and put it in the price
resource's `depends_on`, because nothing in the price refers to it:

```terraform
resource "apple_subscription_price_schedule" "monthly" {
  subscription_id = apple_subscription.monthly.id
  # ...
  depends_on = [apple_subscription_availability.monthly]
}
```

### `409` "You need to set up availabilities first"

The same requirement for introductory and promotional offers: the
subscription needs an `apple_subscription_availability` first. The
availability does not have to include the offer's territory, and the
subscription does not need a price.

### "Territory Removal Needs the Account Holder"

Apple answers `409` "Subscription availability cannot be removed. - Only
account holder can remove availability for subscription with state
(IAP_STATE_READY_FOR_SALE)" when `available_territories` drops a territory
from a subscription that is for sale. Only the Account Holder may remove one,
and an API key never acts as the Account Holder, whatever its role.

Sign in to App Store Connect as the Account Holder, remove the territory from
the subscription's availability, and apply again: the read then matches the
configuration. Or keep the territory in `available_territories`. A
subscription cannot be bought in a storefront the app is not sold in, so
removing the territory from `apple_app_availability` alone already stops
sales there. Adding a territory needs no such step, and in-app purchases
accept the removal through the API.

### `409` "Initial price cannot be created again after subscription is approved"

You should not see this from `apple_subscription_price_schedule`. After
approval, it sends each price change as a dated record that takes effect three
days later, or on the `start_date` you set. If you see it from
`apple_subscription_price`, give the price a `start_date`.

### "Refuses to change prices while it is in review"

Apple accepts no price changes while a subscription is in review. Apply again
after the review ends.

### "Subscription Price Removed From State Rather Than Deleted"

This warning means the price you destroyed is the one customers are paying
now. Apple can only delete a price change that has not taken effect yet. To
change what a subscription costs, set a new price; the old one stays in effect
until the new one replaces it.

### "Product ID Already Exists"

Apple never frees a product identifier, even after the product is deleted, and
even if the product was never approved. Choose a new `product_id`. Changing
`product_id` on an existing product replaces it, and the old identifier stays
reserved too.

### "This name is already being used by another in-app purchase"

Product names must be unique among an app's subscriptions and in-app
purchases. Unlike an identifier, a name becomes available again once the
product that used it is deleted.

### "Cannot delete the last localization"

An in-app purchase must keep at least one localization, so destroying the
last one only removes it from state and leaves a warning. Deleting the
product deletes its localizations with it.

## TestFlight

### "Build Expired"

TestFlight builds expire 90 days after upload. Upload a new one.

### "Export Compliance Missing"

The build has no export compliance answer, so it cannot be given to testers.
Set `ITSAppUsesNonExemptEncryption` in `Info.plist` and upload again, or answer
the question for this build in App Store Connect.

### A build cannot be assigned or attached because it is still processing

Apple processes a build for 5 to 30 minutes after upload, and refuses to
assign it before its state is `VALID`. The provider does not wait. Run
`apple build wait` before `terraform apply`.

### "Public Link Not Available"

Only an external group can have a public link. Whether a group is internal or
external is set when it is created and cannot be changed.

### "Beta Group Name Already Taken"

Group names are unique within an app.

### "Beta Tester Limit Reached"

TestFlight allows 10,000 external testers per app and 100 internal ones.

### "Beta Tester Already In Group"

`apple_beta_tester` will not take over a membership that already exists,
because destroying the resource later would remove a person your
configuration never added. Import it instead:
`terraform import apple_beta_tester.<name> <group_id>/<email>`.

## Team

### "Already Invited Or Already A Member"

Either an invitation to that address is still pending, or the person is
already on the team. Import whichever it is:

```shell
terraform import apple_user_invitation.<name> person@example.com
terraform import apple_user.<name> person@example.com
```

### `ACCOUNT_HOLDER` rejected

Apple does not allow any API request that grants or changes the Account
Holder role. Transfer it in App Store Connect.

### An invitation disappeared from App Store Connect

Apple deletes an invitation once it is accepted, and replaces it with a team
member who has a different ID. The provider sees this and keeps the
invitation in state, with `accepted = true` and the new `user_id`. To manage
the person from then on, add an `apple_user`; see
[Team and Access](./team.md#when-they-accept). An invitation that nobody
accepts expires after 72 hours.

## Warnings that are not errors

Some destroys cannot do what a destroy usually does, because Apple offers no
way to undo the record. In those cases the provider removes the resource from
state, leaves the record in App Store Connect, and prints a warning that says
so:

| Resource | What a destroy does |
|---|---|
| `apple_device` | Disables the device. Apple cannot delete one. |
| `apple_app_settings`, `apple_app_info`, `apple_app_age_rating_declaration`, `apple_beta_app_review_detail` | Nothing at Apple. These records came with the app and cannot be deleted. |
| `apple_app_price_schedule`, `apple_app_availability`, and the subscription and in-app purchase availabilities and price schedules | Nothing at Apple. There is no delete; the last values stay in effect. |
| `apple_app_store_version` | Deletes it only while it is being prepared. Once it is in review, it stays. A released version, which is what changing `version_string` for the next release replaces, is kept without asking Apple: "Released App Store Version Kept". |
| `apple_app_store_version_phased_release` | Turns phased release off only before the rollout starts. A running rollout is left alone. |
| `apple_user_invitation` | Cancels a pending invitation. One already accepted is left, and the member stays on the team. |

## Plans that do not settle

If `terraform plan` shows a change straight after a successful apply, the
provider has a bug: its state and Apple's answer disagree on something.
Please [open an issue](https://github.com/AhmedOsman00/terraform-provider-apple/issues)
with the plan output and the provider version.

Before you do, check the changes that are expected:

- **Something was changed in App Store Connect.** The plan reverts it to the
  configuration. Media resources compare file contents, so a screenshot
  replaced by hand shows up as a change too.
- **A file changed.** Screenshots are tracked by checksum, so an edited image
  plans an update. Moving or renaming the file does not.
- **A certificate is due for renewal.** With `early_renewal_hours` set, a
  certificate inside the renewal window plans a replacement.

## Debugging

Every error the provider reports includes Apple's own message, and every error
when Apple returned several, so the diagnostic is usually all you need. For
more, `TF_LOG=DEBUG` logs what each resource is doing and which Apple IDs it is
working on. Credentials never appear in the log.

```shell
TF_LOG=DEBUG TF_LOG_PATH=apple.log terraform apply
```
