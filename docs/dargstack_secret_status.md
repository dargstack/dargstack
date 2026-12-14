## dargstack secret status

Show secret status

### Synopsis

Show which secrets are set, missing, or hold placeholder values.

Displays the status of each secret:
  set        - has a real value on disk
  placeholder - holds a third-party placeholder value
  missing    - no file exists on disk

```
dargstack secret status [flags]
```

### Options

```
  -h, --help[=true|false]   help for status
```

### Options inherited from parent commands

```
  -c, --configuration string          path to stack directory (default: auto-detect)
  -d, --dry-run[=true|false]          trace all steps without executing
  -e, --environment string            environment to operate on: development|production (default from DARGSTACK_ENVIRONMENT if unset) (default "development")
  -f, --format string                 output format for compatible commands: table|json (default "table")
  -l, --log-level string              log level: error, warn, info, debug (default "info")
  -n, --no-interaction[=true|false]   disable interactive prompts
  -o, --offline[=true|false]          skip fetching remote resources
      --platform string               target platform for compose overrides (default: auto-detect)
  -p, --profiles strings              activate one or more compose profiles (or set COMPOSE_PROFILES env var); unlabeled services are included unless a 'default' profile is defined
  -s, --services strings              filter to specific services
```

### SEE ALSO

* [dargstack secret](dargstack_secret.md)	 - Manage stack secrets

