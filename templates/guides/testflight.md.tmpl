---
page_title: "TestFlight"
subcategory: ""
description: |-
  Manage TestFlight groups, testers, build access and the text testers see as
  configuration, in place of fastlane pilot.
---

# TestFlight

TestFlight has two parts: what stays the same from build to build (the groups,
who is in them, the app's TestFlight page and the beta review contact) and
what changes with every build (which groups get it and its "What to Test"
note). The provider manages both. Uploading a build and waiting for Apple to
process it are one-time actions, so the [`apple` CLI](https://github.com/AhmedOsman00/terraform-provider-apple/tree/main/cli)
does those.

This is the job fastlane `pilot` does.

## Before you start

The app must already exist in App Store Connect, and you need its ID:

```terraform
data "apple_apps" "this" {
  bundle_id = "com.example.app"
}

locals {
  app_id = data.apple_apps.this.apps[0].id
}
```

An API key with the **App Manager** role is enough.

## Groups

[`apple_beta_group`](../resources/beta_group.md) creates a tester group. There
are two kinds, and the kind cannot be changed after the group is created:

| | Internal group | External group |
|---|---|---|
| Who can join | Members of your App Store Connect team, up to 100 | Anyone with an email address or the public link, up to 10,000 per app |
| Which builds testers get | Every build automatically with `has_access_to_all_builds = true`, or the ones you assign | Only the ones you assign |
| Beta App Review | Not needed | Needed for the first build of each version |
| Public link | Not available | Optional |

```terraform
resource "apple_beta_group" "team" {
  app_id                   = local.app_id
  name                     = "Team"
  is_internal_group        = true
  has_access_to_all_builds = true
}

resource "apple_beta_group" "early_access" {
  app_id           = local.app_id
  name             = "Early access"
  feedback_enabled = true
}
```

Setting `public_link_enabled = true` on an external group publishes a URL
anyone can join through, and the provider reports it as `public_link`. Limit
it with `public_link_limit` if the link may spread further than you mean it
to. Setting a public link on an internal group fails at plan time.

## Testers

[`apple_beta_tester`](../resources/beta_tester.md) puts one person in one
group, which makes it easy to manage a list with `for_each`:

```terraform
resource "apple_beta_tester" "early_access" {
  for_each = toset([
    "ada@example.com",
    "grace@example.com",
  ])

  group_id = apple_beta_group.early_access.id
  email    = each.value
}
```

Things to know:

- **Creating a tester sends a real invitation email.** Apple emails the person
  as soon as they are added.
- **Destroying the resource takes the person out of this group only.** Apple
  keeps one tester record per person per app, shared by every group they are
  in. The provider never deletes that record, so the person stays in any other
  group.
- **A person already in the group is not adopted.** The create fails and
  names the import ID, because adopting the membership silently would let a
  later destroy remove someone the configuration never added:
  `terraform import 'apple_beta_tester.early_access["ada@example.com"]' <group_id>/ada@example.com`.
- **Names cannot be changed.** `first_name` and `last_name` are only sent when
  the provider creates a tester record. Apple has no update for testers, so a
  person already known to the app keeps the name Apple has.
- **Internal testers must be on the team first.** Add them with
  [`apple_user_invitation`](../resources/user_invitation.md).

## Giving a build to a group

[`apple_beta_group_build`](../resources/beta_group_build.md) gives one build
to one group. You name the build the way your project does, by its build
number and version, not by Apple's ID:

```terraform
variable "build_number" {}      # CFBundleVersion, CURRENT_PROJECT_VERSION
variable "marketing_version" {} # CFBundleShortVersionString, MARKETING_VERSION

resource "apple_beta_group_build" "early_access" {
  group_id            = apple_beta_group.early_access.id
  build_number        = var.build_number
  pre_release_version = var.marketing_version
}
```

When `build_number` changes, the provider takes the old build away from the
group and gives it the new one. To keep several builds available, use one
resource per build.

A group with `has_access_to_all_builds = true` already gets every build, so
the provider refuses an assignment to it.

The build must have finished processing first. Apple processes a build for 5
to 30 minutes after upload, and the provider does not wait for it. A build
that is not ready, has expired (after 90 days) or has no export compliance
answer is refused with an error that says which. See
[Troubleshooting](./troubleshooting.md#testflight).

~> **External testers still see nothing until Beta App Review approves the
build.** The provider does not submit builds for beta review. Submission is a
one-time action: a resource for it would submit again on every apply and
cancel the review on destroy. Submit the build in App Store Connect under
**TestFlight**. Apple usually needs this only for the first build of each
version.

## What testers read

Three records hold the text around a build:

| Resource | What it holds | Changes |
|---|---|---|
| [`apple_beta_app_localization`](../resources/beta_app_localization.md) | The app's TestFlight page: description, feedback email, marketing and privacy links, per locale | Stays from build to build |
| [`apple_beta_build_localization`](../resources/beta_build_localization.md) | A build's "What to Test" note, per locale | One per build |
| [`apple_beta_app_review_detail`](../resources/beta_app_review_detail.md) | The contact and demo account for Beta App Review | Stays from build to build |

Apple creates a TestFlight page and a "What to Test" note for the app's
primary language itself. Both localization resources adopt the existing record
instead of failing. `apple_beta_app_review_detail` always adopts, because
Apple creates it together with the app. Destroying it leaves it in App Store
Connect.

This is a different record from the App Store's review details
([`apple_app_store_review_detail`](../resources/app_store_review_detail.md)).
One is for TestFlight and the other is for App Store review, and setting one
does not fill in the other. Both store the demo account password in Terraform
state in plain text.

### "What to Test": Terraform or the CLI

A "What to Test" note belongs to a single build, so a pipeline usually writes
it as the build finishes processing. There are two ways to do that. Pick one
for each build, not both, or each will overwrite the other's text.

- **With the CLI**, in the same step that waits for processing. This is
  usually simpler, since `apple testflight notes` writes the note from your
  commit history:

  ```shell
  apple testflight notes --since "$LAST_RELEASE_TAG" > what-to-test.txt
  apple build wait "$MARKETING_VERSION" "$BUILD_NUMBER" \
    --bundle-id com.example.app --what-to-test what-to-test.txt
  ```

- **With Terraform**, when the note is written by hand or kept in several
  languages:

  ```terraform
  resource "apple_beta_build_localization" "en" {
    app_id              = local.app_id
    build_number        = var.build_number
    pre_release_version = var.marketing_version
    locale              = "en-US"
    whats_new           = file("what-to-test.txt")
  }
  ```

## A pipeline, step by step

1. Build and sign the app, then upload it:
   `apple build upload App.ipa`.
2. Wait for processing, and set "What to Test" if the CLI writes it:
   `apple build wait 1.4.0 42 --bundle-id com.example.app --what-to-test notes.txt`.
3. Give the build to its groups:
   `terraform apply -var build_number=42 -var marketing_version=1.4.0`.
4. For external groups, submit the build for Beta App Review in App Store
   Connect, if this is the first build of the version.

Internal groups with `has_access_to_all_builds = true` get the build after
step 2. Steps 3 and 4 are not needed for them.

## Migrating from fastlane pilot

[Migrating from fastlane](./migrating-from-fastlane.md) maps every fastlane
tool and gives the order to move in.

| `pilot` | Here |
|---|---|
| `pilot upload` | `apple build upload`, then `apple build wait` |
| `pilot add` / `pilot remove` | `apple_beta_tester`, one resource per person and group |
| `groups:` | `apple_beta_group_build` for each group |
| `changelog:` | `apple build wait --what-to-test`, or `apple_beta_build_localization` |
| `beta_app_description`, `beta_app_feedback_email` | `apple_beta_app_localization` |
| `beta_app_review_info` | `apple_beta_app_review_detail` |
| `distribute_external: true` | `apple_beta_group_build` for the external group, then submit for Beta App Review in App Store Connect |
| `pilot list` / `pilot export` | `apple terraform export --app <bundle_id> --only testflight` writes your current groups and testers as configuration, with an `import` block for each |
