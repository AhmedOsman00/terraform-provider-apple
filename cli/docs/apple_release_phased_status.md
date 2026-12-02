## apple release phased status

Show VERSION's phased release: its state, day and time spent paused

### Synopsis

Shows the phased release of VERSION: INACTIVE until the version is released, then ACTIVE,
PAUSED or COMPLETE. During the rollout it also shows the day, the share of users it has
reached and the day it started. Apple reports the day, not the share, so the share is read
from the fixed schedule, the same way App Store Connect shows it.

Apple's schedule, as a share of users with automatic updates turned on:

    Day   1   2   3    4    5    6    7
    %     1   2   5   10   20   50  100

A pause holds the rollout on its day, for up to 30 days in total.

```
apple release phased status VERSION [flags]
```

### Options

```
      --bundle-id string    the app's bundle ID (env APPLE_BUNDLE_ID)
  -h, --help[=true|false]   help for status
      --platform string     IOS, MAC_OS, TV_OS or VISION_OS (env APPLE_PLATFORM) (default "IOS")
```

### Options inherited from parent commands

```
      --json[=true|false]   print the result as JSON (env APPLE_JSON)
```

### SEE ALSO

* [apple release phased](apple_release_phased.md)	 - Show, pause, resume or complete a version's phased release

