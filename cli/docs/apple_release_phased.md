## apple release phased

Show, pause, resume or complete a version's phased release

### Synopsis

The apple_app_store_version_phased_release resource turns a phased release on; these
commands act on the rollout once the version is live, which is an event rather than
state. Asking for the state a rollout is already in changes nothing and exits 0, so a
pipeline can run them again safely.

Apple's schedule, as a share of users with automatic updates turned on:

    Day   1   2   3    4    5    6    7
    %     1   2   5   10   20   50  100

A pause holds the rollout on its day, for up to 30 days in total.

### Options

```
  -h, --help[=true|false]   help for phased
```

### Options inherited from parent commands

```
      --json[=true|false]   print the result as JSON (env APPLE_JSON)
```

### SEE ALSO

* [apple release](apple_release.md)	 - Check an App Store release before it starts, submit it for review, and manage its phased release
* [apple release phased complete](apple_release_phased_complete.md)	 - Release VERSION to every user now, ending its phased release
* [apple release phased pause](apple_release_phased_pause.md)	 - Pause VERSION's phased release
* [apple release phased resume](apple_release_phased_resume.md)	 - Resume VERSION's paused phased release
* [apple release phased status](apple_release_phased_status.md)	 - Show VERSION's phased release: its state, day and time spent paused

