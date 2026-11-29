## apple release phased pause

Pause VERSION's phased release

### Synopsis

Pauses the phased release of VERSION: automatic updates stop until it is resumed. Anyone
can still download the version from the App Store. Apple allows a rollout to be paused for
30 days in total.

```
apple release phased pause VERSION [flags]
```

### Options

```
      --bundle-id string    the app's bundle ID (env APPLE_BUNDLE_ID)
  -h, --help[=true|false]   help for pause
      --platform string     IOS, MAC_OS, TV_OS or VISION_OS (env APPLE_PLATFORM) (default "IOS")
```

### Options inherited from parent commands

```
      --json[=true|false]   print the result as JSON (env APPLE_JSON)
```

### SEE ALSO

* [apple release phased](apple_release_phased.md)	 - Show, pause, resume or complete a version's phased release

