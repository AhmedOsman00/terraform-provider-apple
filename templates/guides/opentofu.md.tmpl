---
page_title: "Using with OpenTofu"
subcategory: ""
description: |-
  Install the provider from the OpenTofu Registry, move an existing Terraform
  configuration to OpenTofu and back, encrypt state that holds demo account
  passwords, and use the apple CLI without a terraform binary.
---

# Using with OpenTofu

The provider works the same under [OpenTofu](https://opentofu.org/) as under
Terraform. The same binary is published to both registries from the same
release tags, and every configuration in these guides runs unchanged. This
page covers the parts that do differ: where the provider is installed from,
what changes when you move a configuration between the two tools, state
encryption, and the one `apple` CLI flag that calls the `terraform` binary.

Everything below was checked with OpenTofu 1.13. `make validate-examples`
passes under it too, for every example and for the configuration
`apple terraform export` writes.

## Version

Use **OpenTofu 1.9 or later**. The other guides name a Terraform version where
a feature needs one; OpenTofu supports each of those features from these
versions:

| Feature | Used by | OpenTofu |
|---|---|---|
| `import` blocks | [Adopting an Existing Account](./adopting.md) | 1.6 |
| `removed` blocks with `destroy = false` | [Team and Access](./team.md) | 1.7 |
| State and plan encryption | [below](#encrypting-state) | 1.7 |
| Validation that refers to another variable | the `examples/signing` module | 1.8 |

The floor is 1.9 rather than 1.8 because `examples/signing` declares
`required_version = ">= 1.9"`, the Terraform release that added cross-variable
validation. OpenTofu checks `required_version` against its own version, so the
module refuses OpenTofu 1.8 even though 1.8 could run it.

## Installing the provider

Declare the provider exactly as you would for Terraform:

```terraform
terraform {
  required_providers {
    apple = {
      source  = "ahmedosman00/apple"
      version = "~> 0.1"
    }
  }
}
```

OpenTofu resolves the short `ahmedosman00/apple` against
`registry.opentofu.org`, where every release from 0.1.0 on is listed. New
releases are picked up from the same `v*` tags that publish to the Terraform
Registry, with no separate submission. If `tofu init` cannot find a version
that was tagged minutes ago, the OpenTofu Registry has not synced yet. Try
again later.

Do not write the full `registry.terraform.io/ahmedosman00/apple` address in
`source`. OpenTofu would then fetch from the Terraform Registry rather than its
own.

## Moving a configuration from Terraform

Nothing in the configuration changes. Run `tofu init` in the directory, and
OpenTofu rewrites the dependency lock file to the OpenTofu Registry address and
says so:

```
OpenTofu automatically rewrote some entries in your dependency lock file:
  - registry.terraform.io/ahmedosman00/apple => registry.opentofu.org/ahmedosman00/apple
```

The first `tofu plan` should then show no changes. The first `tofu apply`
rewrites the provider address in state to `registry.opentofu.org` as well.
Commit the updated `.terraform.lock.hcl`.

Going back to Terraform after that still works. `terraform init` then installs
the provider under both addresses, because state names the OpenTofu one. To
move state back to the Terraform Registry address alone:

```bash
terraform state replace-provider \
  registry.opentofu.org/ahmedosman00/apple \
  registry.terraform.io/ahmedosman00/apple
rm .terraform.lock.hcl
terraform init
```

~> **Pick one tool per configuration.** Running both against the same state
means each one has to re-initialise and rewrite the lock file after the
other. A team mid-migration
should switch a configuration over in one change, CI included.

## Encrypting state

Most of what this provider writes to state is public. A certificate and a
provisioning profile are public documents, and the signing key never enters
Terraform (see [Code Signing](./code-signing.md)). The exception is the demo
account password on `apple_app_store_review_detail` and
`apple_beta_app_review_detail`. Both attributes are marked sensitive, which
keeps the password out of plan output but stores it in state in plain text.

OpenTofu can encrypt state and saved plan files on the client, before they
reach the backend. If either review detail sets a demo password, this is the
feature to use:

```terraform
variable "state_passphrase" {
  type      = string
  sensitive = true
}

terraform {
  encryption {
    key_provider "pbkdf2" "state" {
      passphrase = var.state_passphrase
    }

    method "aes_gcm" "state" {
      keys = key_provider.pbkdf2.state
    }

    state {
      method = method.aes_gcm.state
    }

    plan {
      method = method.aes_gcm.state
    }
  }
}
```

Supply the passphrase as `TF_VAR_state_passphrase` from a secret store, never
from a committed `.tfvars` file. A passphrase of at least 16 characters is
required. OpenTofu also has key providers for AWS KMS, GCP KMS and OpenBao,
which keep the key out of the CI environment. See OpenTofu's
[state encryption](https://opentofu.org/docs/language/state/encryption/)
documentation for them.

An existing state is unencrypted, and OpenTofu refuses to read it under the
block above. For the first apply, declare an `unencrypted` method and name it
as the fallback. The apply reads the old state and writes it back encrypted:

```terraform
terraform {
  encryption {
    # key_provider and method "aes_gcm" as above

    method "unencrypted" "migrate" {}

    state {
      method = method.aes_gcm.state

      fallback {
        method = method.unencrypted.migrate
      }
    }
  }
}
```

Remove the `unencrypted` method and the `fallback` block once that apply has
run. Left in, OpenTofu would go on accepting an unencrypted state.

~> **A lost passphrase is lost state.** Nothing can decrypt the state without
the key, and the records at Apple stay where they are. Recovering means
re-importing every one of them, which [Adopting an Existing
Account](./adopting.md) describes.

## The `apple` CLI

The CLI never runs `tofu` or `terraform` except in one place:
`apple signing install --terraform DIR` runs `terraform output -json signing`.
Under OpenTofu, run the output yourself and pipe it in through `--from -`:

```bash
tofu -chdir=terraform output -json signing \
  | apple signing install --from - --key-dir signing --ephemeral-keychain
```

That is the same document `--terraform` reads, so every other flag works as
it does in [Code Signing](./code-signing.md) and [Releasing an
App](./releasing.md).

`apple terraform export` writes ordinary configuration with `import` blocks.
Under OpenTofu, read [Adopting an Existing Account](./adopting.md) with `tofu`
for `terraform`: `tofu init`, then `tofu plan`, whose first run should only
import. The `providers.tf` the export writes declares
`source = "ahmedosman00/apple"`, so it installs from the OpenTofu Registry.

## Running an unreleased build

[Getting Started](./getting-started.md#running-an-unreleased-build) describes a
filesystem mirror for a local build. The same works under OpenTofu, with two
differences. The mirror directory and the `include`/`exclude` patterns name
`registry.opentofu.org` rather than `registry.terraform.io`. And OpenTofu reads
the CLI configuration from `~/.tofurc`, falling back to `~/.terraformrc` when
there is none.

```bash
MIRROR=~/.tofu-mirror/registry.opentofu.org/ahmedosman00/apple/0.1.0/$(go env GOOS)_$(go env GOARCH)
mkdir -p "$MIRROR"
go build -o "$MIRROR/terraform-provider-apple_v0.1.0" .
```

```hcl
provider_installation {
  filesystem_mirror {
    path    = "/Users/you/.tofu-mirror"
    include = ["registry.opentofu.org/ahmedosman00/*"]
  }
  direct {
    exclude = ["registry.opentofu.org/ahmedosman00/*"]
  }
}
```

The binary keeps its `terraform-provider-` name. That is the provider
protocol's naming, and OpenTofu expects it.
