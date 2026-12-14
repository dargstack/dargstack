## dargstack validate

Validate stack resources

### Synopsis

Validate stack resources and configuration.

Checks:
- dargstack.yaml matches the JSON Schema
- All secrets files referenced in compose definitions exist
- All config files referenced in compose definitions exist
- Config names that carry a content hash suffix match the hash of their file content
- Every service config and secret reference resolves to a top-level configs or secrets entry (interpolated ${...} names are left to docker compose config)
- All Dockerfile contexts for services with `dargstack.development.build` labels are present
- TLS certificates directory exists for development
- The merged compose output passes `docker compose config` (skipped if the compose CLI plugin isn't installed)

```
dargstack validate [flags]
```

### Options

```
  -h, --help[=true|false]   help for validate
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

