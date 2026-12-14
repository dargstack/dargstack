## dargstack

Docker stack helper CLI

### Synopsis

dargstack - simplified, approachable Docker Swarm stack management.

### Options

```
  -c, --configuration string          path to stack directory (default: auto-detect)
  -d, --dry-run[=true|false]          trace all steps without executing
  -e, --environment string            environment to operate on: development|production (default from DARGSTACK_ENVIRONMENT if unset) (default "development")
  -f, --format string                 output format for compatible commands: table|json (default "table")
  -h, --help[=true|false]             help for dargstack
  -l, --log-level string              log level: error, warn, info, debug (default "info")
  -n, --no-interaction[=true|false]   disable interactive prompts
  -o, --offline[=true|false]          skip fetching remote resources
      --platform string               target platform for compose overrides (default: auto-detect)
  -p, --profiles strings              activate one or more compose profiles (or set COMPOSE_PROFILES env var); unlabeled services are included unless a 'default' profile is defined
  -s, --services strings              filter to specific services
```

### SEE ALSO

* [dargstack audit](dargstack_audit.md)	 - View deployment audit log
* [dargstack build](dargstack_build.md)	 - Build development Dockerfiles
* [dargstack certify](dargstack_certify.md)	 - Generate TLS certificates
* [dargstack clone](dargstack_clone.md)	 - Clone an existing dargstack project
* [dargstack config](dargstack_config.md)	 - Manage stack configs
* [dargstack deploy](dargstack_deploy.md)	 - Deploy the stack
* [dargstack document](dargstack_document.md)	 - Generate the stack documentation
* [dargstack initialize](dargstack_initialize.md)	 - Bootstrap a new dargstack project
* [dargstack profiles](dargstack_profiles.md)	 - List discovered deploy profiles
* [dargstack prune](dargstack_prune.md)	 - Remove stopped containers and unused images on all swarm nodes
* [dargstack remove](dargstack_remove.md)	 - Remove the deployed stack
* [dargstack schema](dargstack_schema.md)	 - Print the dargstack.yaml JSON Schema
* [dargstack secret](dargstack_secret.md)	 - Manage stack secrets
* [dargstack skill](dargstack_skill.md)	 - Manage the dargstack AI agent skill
* [dargstack update](dargstack_update.md)	 - Update dargstack to the latest version
* [dargstack validate](dargstack_validate.md)	 - Validate stack resources

