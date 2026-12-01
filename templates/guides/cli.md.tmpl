---
page_title: "The apple CLI"
subcategory: "apple CLI"
description: |-
  The apple command line tool does the steps a Terraform state cannot
  describe: version numbers, build uploads, submission, phased releases,
  signing installation and exporting an existing account.
---

# The apple CLI

The provider keeps the state of an account: its listing, versions, signing
and TestFlight groups. Some steps of a release are actions rather than state.
A build is uploaded once, a version is submitted once, and a phased release is
paused on a given day. A resource for any of them would repeat the action on
every apply, or undo it on destroy. The `apple` command line tool does those
steps, with the provider's credentials.

Building stays with `xcodebuild`. `apple` checks and uploads what it builds,
and never runs it. It never runs `terraform` either, except to read an output
for `apple signing install --terraform`.

## Commands

| Command | What it does |
|---|---|
| [`apple version`](./cli-version.md) | The next version and build number App Store Connect will accept, and writing them into the Xcode project |
| [`apple release`](./cli-release.md) | Check a release before it starts, submit it for App Review, and pause, resume or complete its phased release |
| [`apple build`](./cli-build.md) | Check an archive or `.ipa`, upload it without `altool` or Xcode, and wait for it to process |
| [`apple testflight`](./cli-testflight.md) | A "What to Test" note written from git |
| [`apple signing`](./cli-signing.md) | Install the certificates and profiles Terraform issued where Xcode looks, with keys that never pass through Terraform |
| [`apple terraform`](./cli-terraform.md) | Write configuration and `import` blocks for what an account already holds, so the first plan changes nothing |

Each page lists every command in its group, with its arguments, flags and the
environment variable behind each flag. The pages are generated from the
commands' own help, so `apple <command> --help` says the same.

## Installing

```sh
brew install --cask ahmedosman00/tap/apple   # macOS
# or
go install github.com/AhmedOsman00/terraform-provider-apple/cmd/apple@latest
```

Release archives for macOS and Linux are on the
[releases page](https://github.com/AhmedOsman00/terraform-provider-apple/releases),
under `cli-v*` tags. The CLI is versioned separately from the provider, and
its changes are in
[`cli/CHANGELOG.md`](https://github.com/AhmedOsman00/terraform-provider-apple/blob/main/cli/CHANGELOG.md).

## Credentials

The CLI reads the same three environment variables as the provider. See
[Getting Started](./getting-started.md#creating-app-store-connect-api-credentials)
for creating a key.

```sh
export APPLE_APP_STORE_CONNECT_ISSUER_ID=...
export APPLE_APP_STORE_CONNECT_API_KEY=...
export APPLE_APP_STORE_CONNECT_PRIVATE_KEY="$(cat AuthKey_ABCD123456.p8)"
```

## Flags and environment variables

Every flag can also be set as `APPLE_<FLAG>`: `APPLE_BUNDLE_ID` for
`--bundle-id`, `APPLE_PROJECT` for `--project`. A CI workflow sets a value
once at the top rather than on every command. A flag on the command line wins
over its variable. There is no configuration file, because the bundle ID is
already in your Terraform configuration.

## Output and exit codes

Results go to stdout and progress goes to stderr, so a result can be piped or
captured without the progress lines. `--json` prints the result as JSON, on
every command.

| Exit code | Meaning |
|---|---|
| `0` | Success, including a command that found nothing to do, such as submitting a version already in review |
| `1` | The command failed. The reason is on stderr |
| `2` | The command was used wrongly: an unknown flag, a missing argument, a file that does not exist |

Flags, environment variables, exit codes and `--json` output change only
through a deprecation cycle, as
[`COMPATIBILITY.md`](https://github.com/AhmedOsman00/terraform-provider-apple/blob/main/COMPATIBILITY.md)
describes.

## A release pipeline

```sh
export APPLE_BUNDLE_ID=com.example.app APPLE_PROJECT=App.xcodeproj

read -r version build < <(apple version next)
apple release preflight "$version" --notes-dir store/release-notes
apple version set "$version" "$build"

apple signing install --terraform terraform/ --key-dir signing --ephemeral-keychain
xcodebuild archive -archivePath build/App.xcarchive ...
apple build verify build/App.xcarchive --version "$version" --build "$build"
xcodebuild -exportArchive -archivePath build/App.xcarchive -exportPath build ...
apple signing clean
apple build verify build/App.ipa --version "$version" --build "$build" \
  --entitlement aps-environment=production
apple build upload build/App.ipa

apple testflight notes --header "Build $version ($build)" > notes.txt
apple build wait "$version" "$build" --what-to-test notes.txt
TF_VAR_app_version="$version" TF_VAR_app_build_number="$build" terraform apply
apple release submit "$version"
```

[Releasing an App](./releasing.md) explains each step and the provider
resources it works with. [Code Signing](./code-signing.md) covers
`apple signing`, and [Adopting an Existing Account](./adopting.md) covers
`apple terraform export`.
