## apple release phased complete

Release VERSION to every user now, ending its phased release

### Synopsis

Ends the phased release of VERSION early: every user with automatic updates gets it now.
This cannot be undone.

```
apple release phased complete VERSION [flags]
```

### Options

```
      --bundle-id string    the app's bundle ID (env APPLE_BUNDLE_ID)
  -h, --help[=true|false]   help for complete
      --platform string     IOS, MAC_OS, TV_OS or VISION_OS (env APPLE_PLATFORM) (default "IOS")
```

### Options inherited from parent commands

```
      --json[=true|false]   print the result as JSON (env APPLE_JSON)
```

### SEE ALSO

* [apple release phased](apple_release_phased.md)	 - Show, pause, resume or complete a version's phased release

