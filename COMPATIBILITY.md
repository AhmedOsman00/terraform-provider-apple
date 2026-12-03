# Compatibility

What the provider and the `apple` CLI promise not to break, how a change that
would break it is made instead, and what is deliberately left out of the
promise.

The provider and the CLI are released separately (`v*` and `cli-v*` tags) and
each follows [Semantic Versioning](https://semver.org) on its own: a major
release may break what this page lists, a minor release adds to it, and a patch
release fixes it.

## Before 1.0

Both are still `0.x`. A `0.x` minor release may break anything below, and when
it does the changelog lists the change under **BREAKING CHANGES** (provider) or
**BEHAVIOUR CHANGES** (CLI), with what to change. Existing state is upgraded
rather than rejected wherever the framework allows it, as it was for
`apple_in_app_purchase_localization.version_id` in 0.10.0.

From 1.0.0 on, everything below holds for the whole major version.

## The provider

### Stable within a major version

- **Type names.** `apple_bundle_id` stays `apple_bundle_id`. A resource or data
  source is never renamed or removed.
- **Attributes.** No attribute is renamed, removed or given a different type. An
  optional attribute does not become required, and a computed one does not
  become required.
- **State.** State written by any 1.x release plans cleanly on any later 1.x
  release against the same configuration and the same records at Apple: no
  update and no replacement. A schema change that needs it comes with a state
  upgrade. `TestAccUpgrade` checks this, one case per resource.
- **Replacement.** An attribute that updates in place keeps updating in place.
  A change that forces replacement where it did not before is breaking, because
  replacing a certificate revokes it, replacing a product burns its identifier,
  and replacing a member removes them from the team.
- **Import IDs.** Every documented import ID form keeps working and keeps
  meaning the same record.
- **Accepted configuration.** A configuration that applied keeps validating.
  The one exception is a value Apple has always refused, which a validator may
  start rejecting at plan time instead.
- **Credentials.** The provider attributes and the
  `APPLE_APP_STORE_CONNECT_*` variables keep their names and meaning.

### Allowed in a minor release

- New resources, data sources and attributes, optional or computed.
- New import ID forms, and new accepted values (an enum value Apple adds, a
  longer limit Apple allows).
- A validator relaxed to accept more.

### Allowed in a patch release

Bug fixes, including ones that change a plan. A fix that stops a resource being
wrongly replaced, or that starts writing a value Apple was silently not given,
changes what the next plan shows. The changelog says so when it does.

### Not part of the promise

- Description text, diagnostics and error wording. Match on neither.
- Log output, including `TF_LOG` and the fields `tflog` attaches.
- The order of a value Apple returns unordered.
- Anything in `internal/`. The provider has no Go API.

## The `apple` CLI

### Stable within a major version

- **Commands and flags.** No command or flag is renamed or removed, and a flag
  does not change type or meaning.
- **Environment variables.** Every flag can be set as `APPLE_<FLAG>`, and that
  name stays as long as the flag does. The `APPLE_APP_STORE_CONNECT_*`
  credentials are the provider's and follow its rules.
- **Exit codes.** `0` on success, `1` on a failure, `2` on a usage error (an
  unknown command, a missing argument, a bad flag value). A command that finds
  nothing to do, such as `release submit` for a version already in review,
  exits `0`.
- **`--json` output.** Results go to stdout as JSON. A field is never removed,
  renamed or given a different type. New fields may appear in a minor release,
  so a consumer must ignore fields it does not know.
- **Streams.** Results go to stdout and progress goes to stderr, so a pipeline
  can read one without the other.

### Not part of the promise

- Output without `--json`, which is written for people.
- Progress and error text on stderr.
- Hidden commands, such as `gen-docs`.

## `apple terraform export`

The export writes a starting point that is then edited, so its output can
change in a minor CLI release: new resource types, new notes, different
addresses or file names. Two things do not:

- **The first plan only imports.** A configuration fresh from the export plans
  imports and nothing else, against any provider release its pin allows.
  `TestAccExport_firstPlanChangesNothing` checks this.
- **The pin.** `providers.tf` requires `>= MinProviderVersion, < <next major>.0.0`:
  the first provider release that plans every exported type cleanly, up to the
  next major. A CLI release that needs a newer provider raises the lower bound
  and says so in its changelog.

From 1.0.0 the pin is `>= 1.0.0, < 2.0.0` at least, so any 1.x CLI exports for
any provider release in the same major.

## Changes Apple makes

The provider and the CLI wrap an API they do not control. When Apple removes an
endpoint, retires a value or starts refusing a request that used to work, the
affected resource or command follows Apple, even within a major version, because
keeping the old behaviour would mean failing at apply instead. The changelog
lists such a change under **BREAKING CHANGES** with Apple's reason, and the
schema is kept wherever only the behaviour has to change.

## Deprecations

Within a major version, nothing is removed without first being deprecated.

1. **The replacement ships first.** The new attribute, resource or flag is
   released alongside the old one, and both work.
2. **The old one warns.** A deprecated attribute or resource carries a
   deprecation message, which Terraform prints on every plan that uses it. A
   deprecated CLI flag or command prints a warning on stderr. Both name the
   replacement.
3. **It is announced.** The changelog of the release that deprecates it lists it
   under **DEPRECATIONS** with what to use instead, and the generated docs mark
   it deprecated.
4. **It stays until the next major release.** A deprecation made in 1.x keeps
   working for the rest of 1.x and is removed no earlier than 2.0.0, where the
   changelog lists the removal under **BREAKING CHANGES**.
5. **It is released before it is removed.** A deprecation ships in at least one
   minor release before the major that removes it, so the warning has been
   seen by anyone who upgrades one release at a time.

There is no fixed deprecation window within a major version, because removing
something in a minor release would break the configurations still using it,
which is the change a major version exists for.

## Supported versions

- **Terraform 1.0 and later.** The provider speaks plugin protocol 6. The
  acceptance workflow runs against 1.0, 1.5, 1.9 and the latest release.
  Raising the minimum Terraform version is a breaking change. A feature that
  needs a newer Terraform, such as a write-only attribute (1.11), may still
  arrive in a minor release as an addition: older versions cannot use it and
  keep working with everything else. Only a change that would take something
  away from older versions waits for a major.
- **OpenTofu** installs the provider from the OpenTofu Registry; the
  [OpenTofu guide](docs/guides/opentofu.md) says which release each feature
  needs.
- **The CLI** runs on macOS and Linux. Commands that need the keychain or
  `codesign` (`signing install` without `--profiles-only`, and
  `build verify --entitlement`) are macOS only.
