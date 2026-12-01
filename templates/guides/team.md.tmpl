---
page_title: "Team and Access"
subcategory: ""
description: |-
  Manage who is on the App Store Connect team, which roles they hold and which
  apps they can see, from the invitation to removal.
---

# Team and Access

The people under **Users and Access** in App Store Connect can be managed as
configuration: who is on the team, what roles they hold, whether they can
create signing certificates, and which apps they see. A plan shows every
change before it happens, and the configuration's history records who was
given which access and when.

This is the one part of the provider that manages the team rather than what
the team ships. Nothing here takes an app ID, except to limit which apps a
person can see.

## Before you start

Changing the team needs an API key with the **Admin** role. An App Manager key
can read the team through `apple_users` but gets `403` "Not Permitted To
Manage Users" on any change. The rest of the provider works with App Manager,
so you may want a separate Admin key, and a separate configuration, for the
team.

~> **Applying sends real email, and destroying removes real people.** An
invitation emails the address it names. Destroying an `apple_user` takes that
person off the team. Review these plans as carefully as you would a change to
who can sign in to production.

## Two records: an invitation, then a member

Apple keeps a person in one of two records, depending on whether they have
joined yet:

| Resource | Apple record | Exists while |
|---|---|---|
| [`apple_user_invitation`](../resources/user_invitation.md) | An invitation | The person has not accepted yet, for up to 72 hours |
| [`apple_user`](../resources/user.md) | A team member | The person is on the team |

Apple's API has no way to add a member directly. The only way in is an
invitation, and Apple **deletes the invitation when it is accepted**, creating
the member with a new ID in its place. The provider handles that hand-over;
the sections below show how.

## Inviting someone

```terraform
resource "apple_user_invitation" "ada" {
  email      = "ada@example.com"
  first_name = "Ada"
  last_name  = "Lovelace"
  roles      = ["DEVELOPER"]

  # Lets her create her own development certificates and profiles.
  provisioning_allowed = true
  all_apps_visible     = true
}
```

`terraform apply` sends the invitation email. Things to know about a pending
invitation:

- **Every field is fixed.** Apple cannot edit an invitation, so changing
  anything, the roles included, cancels it and sends a new one. If the person
  has already received the first email, it stops working.
- **It lapses after 72 hours.** `expiration_date` says when. A lapsed
  invitation disappears from Apple, so the next plan shows it being created
  again, and applying sends a new email. Remove the resource from the
  configuration if you no longer want to invite them.
- **`first_name` and `last_name` are only used here.** They appear in the
  email and in the team list until the person's Apple Account supplies its
  own. After they join, the names belong to their account and the team cannot
  change them.

## When they accept

Once the person accepts, the invitation no longer exists at Apple. The
provider notices on the next refresh: the resource stays in state with
`accepted = true` and the member's ID in `user_id`, and the plan shows no
change. It does not plan to invite them again.

To manage the person from then on, replace the invitation with an
`apple_user`:

```terraform
# Was: resource "apple_user_invitation" "ada" { ... }

removed {
  from = apple_user_invitation.ada

  lifecycle {
    destroy = false
  }
}

resource "apple_user" "ada" {
  username             = "ada@example.com"
  roles                = ["DEVELOPER"]
  provisioning_allowed = true
  all_apps_visible     = true
}
```

`apple_user` does not create anything: its create finds the member by email
address and applies the configured access to them. If the address is not on
the team yet, the apply fails and names `apple_user_invitation`.

The `removed` block (Terraform 1.7 or later) drops the invitation from state
without asking Apple to do anything. Deleting the invitation resource from
the configuration also works: destroying an accepted invitation only warns
that there was nothing to cancel, and the person stays on the team either
way.

To follow acceptance from outside, output the flag:

```terraform
output "ada_joined" {
  value = apple_user_invitation.ada.accepted
}
```

## Managing members

`apple_user` works on someone who is already on the team, whether they joined
through Terraform or long before it. What it changes:

| Attribute | What it controls |
|---|---|
| `roles` | The roles under Users and Access. A set, so order does not matter. |
| `provisioning_allowed` | Whether the person can create certificates and profiles in the Developer Portal. |
| `all_apps_visible` | Whether they see every app, including ones created later. |
| `visible_apps` | The apps they see when `all_apps_visible` is `false`. |

Changes to these are made in place; the person stays on the team.

### Adopting existing members

The first apply on an existing member changes only what the configuration
sets. Two attributes are deliberately left alone when unset:

- **`provisioning_allowed`** has no default. Unset, the member keeps what
  Apple holds. A default of `false` would take signing access away from
  everyone adopted.
- **`visible_apps`** is read back only when the configuration sets it. For a
  member who sees every app, Apple lists the whole catalogue, which would
  otherwise land in state and show a change nobody made.

You can also import a member by email address:

```shell
terraform import apple_user.ada ada@example.com
```

### Limiting a person to some apps

```terraform
data "apple_apps" "this" {
  bundle_id = "com.example.app"
}

resource "apple_user" "contractor" {
  username = "contractor@example.com"
  roles    = ["APP_MANAGER"]

  all_apps_visible = false
  visible_apps     = [data.apple_apps.this.apps[0].id]
}
```

An empty `visible_apps` with `all_apps_visible = false` is a member who sees
no apps.

### The Account Holder

The person who owns the developer membership holds `ACCOUNT_HOLDER`. Apple
refuses every API request that grants that role or changes the account
holder's access, so the provider rejects `ACCOUNT_HOLDER` at plan time and
does not manage the Account Holder. Transfer the role in App Store Connect.

## Removing someone

Destroying an `apple_user`, or deleting it from the configuration and
applying, **removes the person from the team** and their access to every app.
The API cannot undo that; they need a new invitation to come back.

To stop managing someone in Terraform without removing them, use a `removed`
block instead:

```terraform
removed {
  from = apple_user.contractor

  lifecycle {
    destroy = false
  }
}
```

To guard someone against a mistaken destroy, add `prevent_destroy`:

```terraform
resource "apple_user" "release_manager" {
  username = "grace@example.com"
  roles    = ["ADMIN"]

  lifecycle {
    prevent_destroy = true
  }
}
```

Destroying a pending `apple_user_invitation` cancels the invitation. One
already accepted is left alone, as described above.

## A team from one map

A `locals` map keeps the team readable as a list, and `for_each` turns it
into members:

```terraform
locals {
  team = {
    "ada@example.com"   = { roles = ["DEVELOPER"], provisioning = true }
    "grace@example.com" = { roles = ["APP_MANAGER", "ACCESS_TO_REPORTS"], provisioning = false }
    "linus@example.com" = { roles = ["MARKETING"], provisioning = false }
  }
}

resource "apple_user" "team" {
  for_each = local.team

  username             = each.key
  roles                = each.value.roles
  provisioning_allowed = each.value.provisioning
  all_apps_visible     = true
}
```

New people go in as `apple_user_invitation` first, and move into the map once
they have accepted.

## Auditing the team

[`apple_users`](../data-sources/users.md) reads the team without changing it,
and works with an App Manager key. Pending invitations are not included.

```terraform
# Who can create signing certificates.
data "apple_users" "signers" {
  provisioning_allowed = true
}

# Who holds Admin.
data "apple_users" "admins" {
  role = "ADMIN"
}

# Everyone on the company domain.
data "apple_users" "company" {
  username_pattern = "@example\\.com$"
}

output "signers" {
  value = [for user in data.apple_users.signers.users : user.username]
}
```

`username_pattern` and `name_pattern` are case-insensitive regular
expressions. Regular expressions here have no negative match, so to find
addresses outside a domain, compare the full list against the domain's:

```terraform
data "apple_users" "all" {}

output "outside_domain" {
  value = [
    for user in data.apple_users.all.users : user.username
    if !endswith(lower(user.username), "@example.com")
  ]
}
```

## Exporting the team

[`apple terraform export`](./getting-started.md#exporting-an-existing-account)
writes the team as `apple_user` and `apple_user_invitation` resources with
`import` blocks, in `team.tf`. The Account Holder is left out, with a note.
Under `--app`, the team is left out unless you ask for it with
`--only users` or `--only invitations`, because the team belongs to the
account and not to one app.

## Where to go next

- [Code Signing](./code-signing.md): what `provisioning_allowed` gives a
  developer, and signing without handing out the key.
- [Troubleshooting](./troubleshooting.md#team): the team errors Apple returns.
