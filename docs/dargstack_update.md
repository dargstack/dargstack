## dargstack update

Update dargstack to the latest version

### Synopsis

Downloads and installs the latest release of dargstack. Requires --self flag.

When the binary sits in a directory the current user cannot write to, the download and its checksum check still run unprivileged and only the final install step asks for sudo.

```
dargstack update [flags]
```

### Options

```
  -h, --help[=true|false]       help for update
      --no-skill[=true|false]   skip updating the agent skill
      --self[=true|false]       update dargstack itself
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

* [dargstack](dargstack.md)	 - Docker stack helper CLI

