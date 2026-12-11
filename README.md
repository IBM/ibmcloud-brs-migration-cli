# IBM Cloud Backup and Recovery Migration Orchestrator CLI Plugin – Beta Release

A CLI plugin to orchestrate and manage workload migrations using IBM Cloud Backup and Recovery (BRS) backup and restore capabilities.

## Summary

This repository contains the source to the CLI Plugin for Backup and Recovery Migration Orchestrator CLI plugin.

## Requirements

- Have an [IBM Cloud Account](https://cloud.ibm.com)
- Have the [IBM Cloud CLI](https://cloud.ibm.com/docs/cli?topic=cli-getting-started) installed

## Getting Started

- [IBM Cloud Backup and Recovery Migration Orchestrator](https://cloud.ibm.com/docs/backup-recovery?topic=backup-recovery-migration-orchestrator)
- [CLI Command Reference and Examples](https://cloud.ibm.com/docs/backup-recovery?topic=backup-recovery-brs-migration-cli)

## Installation

`ibmcloud plugin install backup-recovery-migration`

## Authentication

There are three ways to provide credentials to authenticate the CLI plugin:

1. Export them as environment variables
2. Store them in a [credentials file](https://github.com/IBM/ibm-cloud-sdk-common/blob/main/README.md#storing-configuration-properties-in-a-file)

   Properties must have the format `<service-name>_<property-key>`. For example, `BACKUP_RECOVERY_MIGRATION_URL`. See [Define Configuration Properties](https://github.com/IBM/ibm-cloud-sdk-common/blob/main/README.md#define-configuration-properties) for more info.

   If using a credentials file, it must be called `ibm-credentials.env` or the name must be provided with an environment variable called `IBM_CREDENTIALS_FILE`. See [Complete Configuration-loading Process](https://github.com/IBM/ibm-cloud-sdk-common/blob/main/README.md#complete-configuration-loading-process) for more information about how the credentials file is located.

3. Login to IBM Cloud on the command line - `ibmcloud login`. The CLI plugin will read the IAM access token stored in the CLI context and will refresh it if it expires.

## Commands

### CLI Plugin for Backup and Recovery Migration

```
NAME:
  backup-recovery-migration - [Beta] Orchestrate and manage workload migrations using IBM Cloud Backup and Recovery (BRS) backup and restore capabilities.

USAGE:
  ibmcloud backup-recovery-migration COMMAND [OPTIONS]

COMMANDS:
  config              Control persistent configuration.
  discover            Commands for Discover resource.
  host                Commands for Host resource.
  migration           Commands for Migration resource.
  volume              Commands for Volume resource.
  workload            Commands for Workload resource.
  workload-payload    Commands for WorkloadPayload resource.
  workload-run        Commands for WorkloadRun resource.
  workload-schedule   Commands for WorkloadSchedule resource.

OPTIONS:
  -h, --help                 Show help
  -j, --jmes-query string    Provide a JMESPath query to customize output.
      --output string        Choose an output format - can be 'json', 'yaml', 'tui', or 'table'. (default "table")
  -q, --quiet                Suppresses verbose messages.
      --service-url string   Provide the base endpoint URL for the API.
  -v, --version              Version of the plug-in.

Use "ibmcloud backup-recovery-migration <command> --help" for more information about a command.
```

## Trace logging

To see detailed HTTP information (full requests and responses) in the CLI plugin output, enable tracing using one of the following methods. The setting can be "false" (default, turns off tracing), "true" (turns on tracing, logs are sent to stderr), or a path to a file (turns on tracing, logs are sent to the file).

1. Set the global "trace" setting with the [config command](https://cloud.ibm.com/docs/cli?topic=cli-ibmcloud_cli#ibmcloud_config):
   `ibmcloud config trace true`

2. Set the global "trace" environment variable:
   `export IBMCLOUD_TRACE=/path/to/trace.log`

Note that both of these methods turn on tracing globally for all `ibmcloud` usage.

## License

This IBM CLI Plugin project is released under the Apache 2.0 license.
The license's full text can be found in [LICENSE](LICENSE).
