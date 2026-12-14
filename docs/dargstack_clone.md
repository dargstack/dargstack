## dargstack clone

Clone an existing dargstack project

### Synopsis

Clone an existing dargstack project from a Git URL.

Supports https://, git@, git://, and ssh:// URLs.
Without arguments, prompts for a Git URL.
By default, clones into a subdirectory of the current directory named after the repository.

Use --target to specify a different directory for the clone.

```
dargstack clone [url] [flags]
```

### Options

```
  -h, --help[=true|false]   help for clone
      --target string       target directory for the clone (default: inferred from URL)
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

