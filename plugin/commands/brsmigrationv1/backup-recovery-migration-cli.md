---

copyright:
  years: 2026
lastupdated: "2026-12-09"

keywords: ibm cloud backup and recovery migration api, cli, plugin

---

{{site.data.keyword.attribute-definition-list}}

# IBM Cloud Backup and Recovery Migration CLI
{: #backup-recovery-migration-cli}

## Config
{: #backup-recovery-migration-cli-config-command}

Global parameters can also be stored in persistent configuration so that they do not need to be manually specified each time the plug-in is invoked. Each parameter can be configured with the `config` command and its subcommands.

```sh
ibmcloud backup-recovery-migration config
```

### `ibmcloud backup-recovery-migration config set`
{: #backup-recovery-migration-cli-config-set-command}

Set a new config value for a specific option. Each subcommand of the `set` command maps to a global option. Each subcommand accepts a single argument, the string representation of the value to store for the option.

```sh
ibmcloud backup-recovery-migration config set <option> <value>
```

#### Examples
{: #backup-recovery-migration-config-set-command-examples}

```sh
ibmcloud backup-recovery-migration config set service-url \
    'https://cloud.ibm.com/my-api'
```
{: pre}

### `ibmcloud backup-recovery-migration config get`
{: #backup-recovery-migration-cli-config-get-command}

Print out the currently set value for a specific option. Each subcommand of the `get` command maps to a global option.

```sh
ibmcloud backup-recovery-migration config get <option>
```

#### Examples
{: #backup-recovery-migration-config-get-command-examples}

```sh
ibmcloud backup-recovery-migration config get service-url
```
{: pre}

### `ibmcloud backup-recovery-migration config unset`
{: #backup-recovery-migration-cli-config-unset-command}

Unset the currently set value for a specific option. Each subcommand of the `unset` command maps to a global option.

The subcommands available for this service are: `service-url`, .

```sh
ibmcloud backup-recovery-migration config unset <option>
```

#### Examples
{: #backup-recovery-migration-config-unset-command-examples}

```sh
ibmcloud backup-recovery-migration config unset service-url
```
{: pre}

### `ibmcloud backup-recovery-migration config list`
{: #backup-recovery-migration-cli-config-list-command}

List out all of the currently set config values.

```sh
ibmcloud backup-recovery-migration config list
```

#### Examples
{: #backup-recovery-migration-config-list-command-examples}

```sh
ibmcloud backup-recovery-migration config list
```
{: pre}

## Migration
{: #backup-recovery-migration-migration-cli}

Commands for Migration resource.

```sh
ibmcloud backup-recovery-migration migration --help
```


### `ibmcloud backup-recovery-migration migration create`
{: #backup-recovery-migration-cli-migration-create-command}

Creates a new migration project. All hosts, volumes, workloads, and discovery jobs are scoped to this migration. Returns the assigned `id` and `crn`.

```sh
ibmcloud backup-recovery-migration migration create --name NAME --brs-crn BRS-CRN [--description DESCRIPTION] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-migration-create-cli-options}

`--name` (string)
:   Human-readable name for this migration project. Required.

    The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--brs-crn` (string)
:   CRN of the IBM Cloud Backup and Recovery instance backing this migration. Required.

    The maximum length is `256` characters. The minimum length is `40` characters. The value must match regular expression `/^crn:v1:bluemix:public:backup-recovery(-tests)?:[a-z0-9-]+:a\/[a-zA-Z0-9]+:[a-zA-Z0-9_-]+:[a-zA-Z0-9_-]*:[a-zA-Z0-9_-]*$/`.

`--description` (string)
:   Optional human-readable description of this migration.

    The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

#### Example
{: #backup-recovery-migration-migration-create-examples}

```sh
ibmcloud backup-recovery-migration migration create \
    --name prod-classic-to-vpc \
    --brs-crn crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789:: \
    --description 'Migrate production Classic workloads to VPC'
```
{: pre}

### `ibmcloud backup-recovery-migration migration list`
{: #backup-recovery-migration-cli-migration-list-command}

Returns a paginated list of all migration projects for this account.
Note: If the `--all-pages` option is not set, the command will only retrieve a single page of the collection.

```sh
ibmcloud backup-recovery-migration migration list [--limit LIMIT] [--start START | --all-pages] [--state (active | completed | deleted)] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-migration-list-cli-options}

`--limit` (int64)
:   Maximum number of resources to return per page (1–100).

    The default value is `50`. The maximum value is `100`. The minimum value is `1`.

`--start` (string)
:   Pagination cursor — the value of `next` from the previous response.

    The maximum length is `512` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--state` (string)
:   Filter by migration state.

    Allowable values are: `active`, `completed`, `deleted`.

`--all-pages` (bool)
:   Invoke multiple requests to display all pages of the collection for migration-list.

#### Example
{: #backup-recovery-migration-migration-list-examples}

```sh
ibmcloud backup-recovery-migration migration list \
    --limit 10 \
    --start exampleString \
    --state active
```
{: pre}

### `ibmcloud backup-recovery-migration migration list-instance`
{: #backup-recovery-migration-cli-migration-list-instance-command}

Returns a paginated list of migration projects under the BRS service instance identified by the `brs_instance` path parameter.
Note: If the `--all-pages` option is not set, the command will only retrieve a single page of the collection.

```sh
ibmcloud backup-recovery-migration migration list-instance --brs-instance BRS-INSTANCE [--limit LIMIT] [--start START | --all-pages] [--state (active | completed | deleted)] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-migration-list-instance-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--limit` (int64)
:   Maximum number of resources to return per page (1–100).

    The default value is `50`. The maximum value is `100`. The minimum value is `1`.

`--start` (string)
:   Pagination cursor — the value of `next` from the previous response.

    The maximum length is `512` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--state` (string)
:   Filter by migration state.

    Allowable values are: `active`, `completed`, `deleted`.

`--all-pages` (bool)
:   Invoke multiple requests to display all pages of the collection for migration-list-instance.

#### Example
{: #backup-recovery-migration-migration-list-instance-examples}

```sh
ibmcloud backup-recovery-migration migration list-instance \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --limit 10 \
    --start exampleString \
    --state active
```
{: pre}

### `ibmcloud backup-recovery-migration migration get`
{: #backup-recovery-migration-cli-migration-get-command}

Returns the full detail record for a migration project.

```sh
ibmcloud backup-recovery-migration migration get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-migration-get-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

#### Example
{: #backup-recovery-migration-migration-get-examples}

```sh
ibmcloud backup-recovery-migration migration get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab
```
{: pre}

### `ibmcloud backup-recovery-migration migration update`
{: #backup-recovery-migration-cli-migration-update-command}

Updates the `name` or `description` of a migration project.

```sh
ibmcloud backup-recovery-migration migration update --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [--name NAME] [--description DESCRIPTION] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-migration-update-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--name` (string)
:   New name for the migration project.

    The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--description` (string)
:   New description for the migration project.

    The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

#### Example
{: #backup-recovery-migration-migration-update-examples}

```sh
ibmcloud backup-recovery-migration migration update \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --name prod-classic-to-vpc-v2 \
    --description 'Updated migration description'
```
{: pre}

### `ibmcloud backup-recovery-migration migration delete`
{: #backup-recovery-migration-cli-migration-delete-command}

Deletes a migration project. The outcome depends on whether the migration ever executed a workload run. A migration that never ran (draft) is permanently purged, including its hosts, volumes, discovery jobs, workloads and action triggers, and the BRS constructs provisioned for its workloads are released. A migration with at least one run (any status) is soft-deleted so it remains auditable: discovery jobs, hosts and volumes not referenced by any workload, and pending action triggers are purged, and infrastructure re-registration locks are released, while workloads, runs, payload states and referenced hosts and volumes are retained. Returns 409 if any child workload is in an active state (setting_up, running, canceling, completing) or is still being deleted (deleting). Returns 404 if the migration does not exist or was already deleted. The operation is idempotent, so a failed delete can be retried. The checks and the purge are not atomic: do not create workloads, runs, hosts or volumes under a migration while it is being deleted. A resource created concurrently may be missed by the active-workload check or purged as unreferenced.

```sh
ibmcloud backup-recovery-migration migration delete --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-migration-delete-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

#### Example
{: #backup-recovery-migration-migration-delete-examples}

```sh
ibmcloud backup-recovery-migration migration delete \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab
```
{: pre}

## Host
{: #backup-recovery-migration-host-cli}

Commands for Host resource.

```sh
ibmcloud backup-recovery-migration host --help
```


### `ibmcloud backup-recovery-migration host list`
{: #backup-recovery-migration-cli-host-list-command}

Returns a paginated list of all registered hosts for this migration.
Note: If the `--all-pages` option is not set, the command will only retrieve a single page of the collection.

```sh
ibmcloud backup-recovery-migration host list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [--limit LIMIT] [--start START | --all-pages] [--env (classic | vpc)] [--type (virtual_server | bare_metal)] [--migrated=MIGRATED] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-host-list-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--limit` (int64)
:   Maximum number of resources to return per page (1–100).

    The default value is `50`. The maximum value is `100`. The minimum value is `1`.

`--start` (string)
:   Pagination cursor — the value of `next` from the previous response.

    The maximum length is `512` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--env` (string)
:   Filter by infrastructure environment.

    Allowable values are: `classic`, `vpc`.

`--type` (string)
:   Filter by compute type.

    Allowable values are: `virtual_server`, `bare_metal`.

`--migrated` (bool)
:   Filter by migration status.

`--all-pages` (bool)
:   Invoke multiple requests to display all pages of the collection for host-list.

#### Example
{: #backup-recovery-migration-host-list-examples}

```sh
ibmcloud backup-recovery-migration host list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --limit 10 \
    --start exampleString \
    --env classic \
    --type virtual_server \
    --migrated=true
```
{: pre}

### `ibmcloud backup-recovery-migration host get`
{: #backup-recovery-migration-cli-host-get-command}

Retrieves the full record for a registered host.

```sh
ibmcloud backup-recovery-migration host get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --host-id HOST-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-host-get-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--host-id` (string)
:   The migration service host ID (host-{uuid4} format). Required.

    Length must be `41` characters. The value must match regular expression `/^host-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-host-get-examples}

```sh
ibmcloud backup-recovery-migration host get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --host-id host-a1b2c3d4-e5f6-7890-abcd-ef1234567890
```
{: pre}

### `ibmcloud backup-recovery-migration host status`
{: #backup-recovery-migration-cli-host-status-command}

Returns the current state and resource details of the host. Uses the same `Host` schema as the get host endpoint.

```sh
ibmcloud backup-recovery-migration host status --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --host-id HOST-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-host-status-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--host-id` (string)
:   The migration service host ID (host-{uuid4} format). Required.

    Length must be `41` characters. The value must match regular expression `/^host-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-host-status-examples}

```sh
ibmcloud backup-recovery-migration host status \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --host-id host-a1b2c3d4-e5f6-7890-abcd-ef1234567890
```
{: pre}

## Volume
{: #backup-recovery-migration-volume-cli}

Commands for Volume resource.

```sh
ibmcloud backup-recovery-migration volume --help
```


### `ibmcloud backup-recovery-migration volume list`
{: #backup-recovery-migration-cli-volume-list-command}

Returns a paginated list of all registered volumes for this migration.
Note: If the `--all-pages` option is not set, the command will only retrieve a single page of the collection.

```sh
ibmcloud backup-recovery-migration volume list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [--limit LIMIT] [--start START | --all-pages] [--env (classic | vpc)] [--storage-type (block | file | san | local)] [--migrated=MIGRATED] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-volume-list-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--limit` (int64)
:   Maximum number of resources to return per page (1–100).

    The default value is `50`. The maximum value is `100`. The minimum value is `1`.

`--start` (string)
:   Pagination cursor — the value of `next` from the previous response.

    The maximum length is `512` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--env` (string)
:   Filter by infrastructure environment.

    Allowable values are: `classic`, `vpc`.

`--storage-type` (string)
:   Filter by storage type.

    Allowable values are: `block`, `file`, `san`, `local`.

`--migrated` (bool)
:   Filter by migration status.

`--all-pages` (bool)
:   Invoke multiple requests to display all pages of the collection for volume-list.

#### Example
{: #backup-recovery-migration-volume-list-examples}

```sh
ibmcloud backup-recovery-migration volume list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --limit 10 \
    --start exampleString \
    --env classic \
    --storage-type block \
    --migrated=true
```
{: pre}

### `ibmcloud backup-recovery-migration volume get`
{: #backup-recovery-migration-cli-volume-get-command}

Retrieves the full record for a registered volume.

```sh
ibmcloud backup-recovery-migration volume get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --volume-id VOLUME-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-volume-get-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--volume-id` (string)
:   The migration service volume ID (vol-{uuid4} format). Required.

    Length must be `40` characters. The value must match regular expression `/^vol-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-volume-get-examples}

```sh
ibmcloud backup-recovery-migration volume get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --volume-id vol-b1c2d3e4-f5a6-7890-bcde-f01234567890
```
{: pre}

### `ibmcloud backup-recovery-migration volume update`
{: #backup-recovery-migration-cli-volume-update-command}

Replaces the `host_attachments` array on a registered volume. The full replacement array must be supplied — this is not a merge patch. Use an empty array to clear all attachments.

```sh
ibmcloud backup-recovery-migration volume update --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --volume-id VOLUME-ID --host-attachments (HOST-ATTACHMENTS | @HOST-ATTACHMENTS-FILE) [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-volume-update-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--volume-id` (string)
:   The migration service volume ID (vol-{uuid4} format). Required.

    Length must be `40` characters. The value must match regular expression `/^vol-[0-9a-f-]{36}$/`.

`--host-attachments` ([`HostAttachment[]`](#cli-host-attachment-example-schema))
:   Full replacement array of HostAttachment records. Required.

    The maximum length is `1000` items. The minimum length is `0` items.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--host-attachments=@path/to/file.json`.

#### Example
{: #backup-recovery-migration-volume-update-examples}

```sh
ibmcloud backup-recovery-migration volume update \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --volume-id vol-b1c2d3e4-f5a6-7890-bcde-f01234567890 \
    --host-attachments '[{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/xvdc"}]'
```
{: pre}

## Workload
{: #backup-recovery-migration-workload-cli}

Commands for Workload resource.

```sh
ibmcloud backup-recovery-migration workload --help
```


### `ibmcloud backup-recovery-migration workload create`
{: #backup-recovery-migration-cli-workload-create-command}

Creates a migration workload. A workload groups one or more payloads and an optional schedule.

```sh
ibmcloud backup-recovery-migration workload create --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --payloads (PAYLOADS | @PAYLOADS-FILE) [--name NAME] [--workload-type (classic_to_vpc | vpc_to_vpc)] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-create-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--payloads` ([`WorkloadPayloadMappingInput[]`](#cli-workload-payload-mapping-input-example-schema))
:   One or more source-to-destination host mappings with data specifications. Required.

    The maximum length is `1000` items. The minimum length is `0` items.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--payloads=@path/to/file.json`.

`--name` (string)
:   Optional human-readable name for the workload.

    The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--workload-type` (string)
:   Migration type. Determines the allowed source and destination host environments.

    The default value is `classic_to_vpc`. Allowable values are: `classic_to_vpc`, `vpc_to_vpc`.

#### Example
{: #backup-recovery-migration-workload-create-examples}

```sh
ibmcloud backup-recovery-migration workload create \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --payloads '[{"source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}]' \
    --name prod-to-vpc-migration \
    --workload-type classic_to_vpc
```
{: pre}

### `ibmcloud backup-recovery-migration workload list`
{: #backup-recovery-migration-cli-workload-list-command}

Returns a paginated list of all migration workloads for this migration.
Note: If the `--all-pages` option is not set, the command will only retrieve a single page of the collection.

```sh
ibmcloud backup-recovery-migration workload list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [--limit LIMIT] [--start START | --all-pages] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-list-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--limit` (int64)
:   Maximum number of resources to return per page (1–100).

    The default value is `50`. The maximum value is `100`. The minimum value is `1`.

`--start` (string)
:   Pagination cursor — the value of `next` from the previous response.

    The maximum length is `512` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--all-pages` (bool)
:   Invoke multiple requests to display all pages of the collection for workload-list.

#### Example
{: #backup-recovery-migration-workload-list-examples}

```sh
ibmcloud backup-recovery-migration workload list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --limit 10 \
    --start exampleString
```
{: pre}

### `ibmcloud backup-recovery-migration workload get`
{: #backup-recovery-migration-cli-workload-get-command}

Returns a migration workload, including its state, payloads, and schedule.

```sh
ibmcloud backup-recovery-migration workload get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-get-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-workload-get-examples}

```sh
ibmcloud backup-recovery-migration workload get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890
```
{: pre}

### `ibmcloud backup-recovery-migration workload delete`
{: #backup-recovery-migration-cli-workload-delete-command}

Deletion is asynchronous. The workload moves to `state: deleting` and the call returns `202`. If deletion fails, the workload stays in `state: deleting`; repeating `DELETE` retries the cleanup. Backup resources created for the workload are removed. Source resources (Classic and VPC servers, volumes) are **not** deleted. Call `POST .../complete` first to mark hosts and volumes as migrated. Returns 409 if the workload has an active run. Cancel the run or wait for it to finish.

```sh
ibmcloud backup-recovery-migration workload delete --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-delete-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-workload-delete-examples}

```sh
ibmcloud backup-recovery-migration workload delete \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890
```
{: pre}

### `ibmcloud backup-recovery-migration workload mark-complete`
{: #backup-recovery-migration-cli-workload-mark-complete-command}

Marks the migration as complete. The workload must have at least one successful run. This call: 1. Marks the source hosts and volumes in the workload as `migrated`. 2. Removes the backup resources created for the workload. 3. If `delete_source_resources` is `true`, deletes the original source servers and volumes. This cannot be undone. The workload moves to `state: completing`, then `state: completed` on success. Poll `GET /migrations/{migration_id}/workloads/{workload_id}` to check the state. `completed_at` is set when the operation finishes.

```sh
ibmcloud backup-recovery-migration workload mark-complete --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [--delete-source-resources=DELETE-SOURCE-RESOURCES] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-mark-complete-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

`--delete-source-resources` (bool)
:   When `true`, deletes the original source servers and volumes. This cannot be undone.

    The default value is `false`.

#### Example
{: #backup-recovery-migration-workload-mark-complete-examples}

```sh
ibmcloud backup-recovery-migration workload mark-complete \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --delete-source-resources=false
```
{: pre}

### `ibmcloud backup-recovery-migration workload history-list`
{: #backup-recovery-migration-cli-workload-history-list-command}

Returns a chronological list of all completed and in-progress runs for the specified workload, including state transitions and error messages.
Note: If the `--all-pages` option is not set, the command will only retrieve a single page of the collection.

```sh
ibmcloud backup-recovery-migration workload history-list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [--limit LIMIT] [--start START | --all-pages] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-history-list-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

`--limit` (int64)
:   Maximum number of resources to return per page (1–100).

    The default value is `50`. The maximum value is `100`. The minimum value is `1`.

`--start` (string)
:   Pagination cursor — the value of `next` from the previous response.

    The maximum length is `512` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--all-pages` (bool)
:   Invoke multiple requests to display all pages of the collection for workload-history-list.

#### Example
{: #backup-recovery-migration-workload-history-list-examples}

```sh
ibmcloud backup-recovery-migration workload history-list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --limit 10 \
    --start exampleString
```
{: pre}

## Workload Schedule
{: #backup-recovery-migration-workload-schedule-cli}

Commands for WorkloadSchedule resource.

```sh
ibmcloud backup-recovery-migration workload-schedule --help
```


### `ibmcloud backup-recovery-migration workload-schedule get`
{: #backup-recovery-migration-cli-workload-schedule-get-command}

Returns the current backup-and-replication schedule for the specified workload.

```sh
ibmcloud backup-recovery-migration workload-schedule get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-schedule-get-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-workload-schedule-get-examples}

```sh
ibmcloud backup-recovery-migration workload-schedule get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890
```
{: pre}

### `ibmcloud backup-recovery-migration workload-schedule set`
{: #backup-recovery-migration-cli-workload-schedule-set-command}

Creates or replaces the schedule for a workload. If the workload is `created`, it moves to `setting_up`, then to `scheduled` when ready.

```sh
ibmcloud backup-recovery-migration workload-schedule set --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --blackout-window (BLACKOUT-WINDOW | @BLACKOUT-WINDOW-FILE) --extended-retention (EXTENDED-RETENTION | @EXTENDED-RETENTION-FILE) (--backup-policy (BACKUP-POLICY | @BACKUP-POLICY-FILE) | --backup-policy-regular (BACKUP-POLICY-REGULAR | @BACKUP-POLICY-REGULAR-FILE) --backup-policy-log (BACKUP-POLICY-LOG | @BACKUP-POLICY-LOG-FILE)) [--name NAME] [--description DESCRIPTION] [--retry-options (RETRY-OPTIONS | @RETRY-OPTIONS-FILE) | --retry-options-retries RETRY-OPTIONS-RETRIES --retry-options-retry-interval-mins RETRY-OPTIONS-RETRY-INTERVAL-MINS] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-schedule-set-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

`--blackout-window` ([`BlackoutWindow[]`](#cli-blackout-window-example-schema))
:   Time windows when new runs are not started. Required.

    The maximum length is `1000` items. The minimum length is `0` items.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--blackout-window=@path/to/file.json`.

`--extended-retention` ([`ExtendedRetentionPolicy[]`](#cli-extended-retention-policy-example-schema))
:   Extra retention rules applied on top of regular retention. Required.

    The maximum length is `1000` items. The minimum length is `0` items.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--extended-retention=@path/to/file.json`.

`--backup-policy` ([`BackupPolicy`](#cli-backup-policy-example-schema))
:   Specifies the backup schedule and retentions of a protection policy. This JSON option can instead be provided by setting individual fields with other options. It is mutually exclusive with those options.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--backup-policy=@path/to/file.json`.

`--name` (string)
:   Human-readable name for the schedule / protection policy.

    The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--description` (string)
:   Optional description of the schedule.

    The maximum length is `1024` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--retry-options` ([`RetryOptions`](#cli-retry-options-example-schema))
:   Controls how failed runs are retried. This JSON option can instead be provided by setting individual fields with other options. It is mutually exclusive with those options.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--retry-options=@path/to/file.json`.

`--backup-policy-regular` ([`RegularBackupPolicy`](#cli-regular-backup-policy-example-schema))
:   Incremental and full backup schedules with retention. If `incremental` or `full` is set, `retention` is required. If neither is set, a default daily incremental backup with 30-day retention is used. This option provides a value for a sub-field of the JSON option 'backup-policy'. It is mutually exclusive with that option.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--backup-policy-regular=@path/to/file.json`.

`--backup-policy-log` ([`LogBackupPolicy`](#cli-log-backup-policy-example-schema))
:   Specifies log backup schedule settings for database workloads. This option provides a value for a sub-field of the JSON option 'backup-policy'. It is mutually exclusive with that option.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--backup-policy-log=@path/to/file.json`.

`--retry-options-retries` (int64)
:   Number of retry attempts before the run is marked failed. This option provides a value for a sub-field of the JSON option 'retry-options'. It is mutually exclusive with that option.

    The maximum value is `10`. The minimum value is `0`.

`--retry-options-retry-interval-mins` (int64)
:   Minutes to wait between retry attempts. This option provides a value for a sub-field of the JSON option 'retry-options'. It is mutually exclusive with that option.

    The maximum value is `1440`. The minimum value is `1`.

#### Examples
{: #backup-recovery-migration-workload-schedule-set-examples}

```sh
ibmcloud backup-recovery-migration workload-schedule set \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --backup-policy '{"regular": {"incremental": {"schedule": {"unit": "days", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "weeks", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"]}, "month_schedule": {"day_of_week": ["sunday","monday","tuesday","wednesday","thursday","friday","saturday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 30}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}' \
    --blackout-window '[{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}]' \
    --extended-retention '[{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 30}, "run_type": "regular"}]' \
    --name daily-incremental-weekly-full \
    --description 'Daily incremental with weekly full backup and 30-day retention' \
    --retry-options '{"retries": 0, "retry_interval_mins": 1}'
```
{: pre}

Alternatively, granular options are available for the sub-fields of JSON string options:
```sh
ibmcloud backup-recovery-migration workload-schedule set \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --blackout-window '[blackoutWindow]' \
    --extended-retention '[extendedRetentionPolicy]' \
    --name daily-incremental-weekly-full \
    --description 'Daily incremental with weekly full backup and 30-day retention' \
    --backup-policy-regular regularBackupPolicy \
    --backup-policy-log logBackupPolicy \
    --retry-options-retries 0 \
    --retry-options-retry-interval-mins 1
```
{: pre}

### `ibmcloud backup-recovery-migration workload-schedule delete`
{: #backup-recovery-migration-cli-workload-schedule-delete-command}

Removes the replication schedule from a workload, returning it to the `created` state. Any in-progress run is allowed to finish.

```sh
ibmcloud backup-recovery-migration workload-schedule delete --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-schedule-delete-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-workload-schedule-delete-examples}

```sh
ibmcloud backup-recovery-migration workload-schedule delete \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890
```
{: pre}

## Workload Payload
{: #backup-recovery-migration-workload-payload-cli}

Commands for WorkloadPayload resource.

```sh
ibmcloud backup-recovery-migration workload-payload --help
```


### `ibmcloud backup-recovery-migration workload-payload create`
{: #backup-recovery-migration-cli-workload-payload-create-command}

Adds a payload to the workload. A payload maps a source volume to a destination. Allowed only when the workload is `created`, `succeeded`, or `failed` with no active schedule, and no run is active. Otherwise returns 409. Also returns 409 if the source host is already used by another active workload.

```sh
ibmcloud backup-recovery-migration workload-payload create --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --source-host-id SOURCE-HOST-ID --destination-host-id DESTINATION-HOST-ID --data-specs (DATA-SPECS | @DATA-SPECS-FILE) [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-payload-create-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

`--source-host-id` (string)
:   Migration service ID of the source host. Required.

    Length must be `41` characters. The value must match regular expression `/^host-[0-9a-f-]{36}$/`.

`--destination-host-id` (string)
:   Migration service ID of the destination host. Required.

    Length must be `41` characters. The value must match regular expression `/^host-[0-9a-f-]{36}$/`.

`--data-specs` ([`DataSpec[]`](#cli-data-spec-example-schema))
:   One or more data specifications for this payload. Required.

    The maximum length is `1000` items. The minimum length is `0` items.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--data-specs=@path/to/file.json`.

#### Example
{: #backup-recovery-migration-workload-payload-create-examples}

```sh
ibmcloud backup-recovery-migration workload-payload create \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --source-host-id host-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --destination-host-id host-b2c3d4e5-f6a7-8901-bcde-f01234567890 \
    --data-specs '[{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]'
```
{: pre}

### `ibmcloud backup-recovery-migration workload-payload list`
{: #backup-recovery-migration-cli-workload-payload-list-command}

Returns all data-payload mappings registered against the specified workload.
Note: If the `--all-pages` option is not set, the command will only retrieve a single page of the collection.

```sh
ibmcloud backup-recovery-migration workload-payload list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [--limit LIMIT] [--start START | --all-pages] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-payload-list-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

`--limit` (int64)
:   Maximum number of resources to return per page (1–100).

    The default value is `50`. The maximum value is `100`. The minimum value is `1`.

`--start` (string)
:   Pagination cursor — the value of `next` from the previous response.

    The maximum length is `512` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--all-pages` (bool)
:   Invoke multiple requests to display all pages of the collection for workload-payload-list.

#### Example
{: #backup-recovery-migration-workload-payload-list-examples}

```sh
ibmcloud backup-recovery-migration workload-payload list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --limit 10 \
    --start exampleString
```
{: pre}

### `ibmcloud backup-recovery-migration workload-payload delete`
{: #backup-recovery-migration-cli-workload-payload-delete-command}

Removes a payload mapping from the workload. Allowed only while the workload is `created`, `succeeded`, or `failed` without an active schedule, and has no active run; any other state returns 409.

```sh
ibmcloud backup-recovery-migration workload-payload delete --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --payload-id PAYLOAD-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-payload-delete-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

`--payload-id` (string)
:   The migration service payload ID (pl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^pl-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-workload-payload-delete-examples}

```sh
ibmcloud backup-recovery-migration workload-payload delete \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --payload-id pl-c3d4e5f6-a7b8-9012-cdef-012345678901
```
{: pre}

## Workload Run
{: #backup-recovery-migration-workload-run-cli}

Commands for WorkloadRun resource.

```sh
ibmcloud backup-recovery-migration workload-run --help
```


### `ibmcloud backup-recovery-migration workload-run create`
{: #backup-recovery-migration-cli-workload-run-create-command}

Starts a run of the workload now, without waiting for its schedule. Allowed from `created`, `scheduled`, `succeeded`, or from `failed` when no schedule is active. Returns a run ID. Poll `GET /migrations/{migration_id}/workloads/{workload_id}/runs/{run_id}` for status.

```sh
ibmcloud backup-recovery-migration workload-run create --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --backup-type (full | incremental) [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-run-create-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

`--backup-type` (string)
:   Type of backup to execute. Required.

    Allowable values are: `full`, `incremental`.

#### Example
{: #backup-recovery-migration-workload-run-create-examples}

```sh
ibmcloud backup-recovery-migration workload-run create \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --backup-type full
```
{: pre}

### `ibmcloud backup-recovery-migration workload-run list`
{: #backup-recovery-migration-cli-workload-run-list-command}

Returns the history of all runs (scheduled and on-demand) for the given workload, ordered by `started_at` descending.
Note: If the `--all-pages` option is not set, the command will only retrieve a single page of the collection.

```sh
ibmcloud backup-recovery-migration workload-run list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID [--limit LIMIT] [--start START | --all-pages] [--status accepted,running,canceling,canceled,succeeded,failed] [--run-type (scheduled | on_demand)] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-run-list-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

`--limit` (int64)
:   Maximum number of resources to return per page (1–100).

    The default value is `50`. The maximum value is `100`. The minimum value is `1`.

`--start` (string)
:   Pagination cursor — the value of `next` from the previous response.

    The maximum length is `512` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--status` ([]string)
:   Filter by run status.

    Allowable list items are: `accepted`, `running`, `canceling`, `canceled`, `succeeded`, `failed`. The maximum length is `1000` items. The minimum length is `0` items.

`--run-type` (string)
:   Filter by run type (scheduled or on-demand).

    Allowable values are: `scheduled`, `on_demand`.

`--all-pages` (bool)
:   Invoke multiple requests to display all pages of the collection for workload-run-list.

#### Example
{: #backup-recovery-migration-workload-run-list-examples}

```sh
ibmcloud backup-recovery-migration workload-run list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --limit 10 \
    --start exampleString \
    --status accepted,running,canceling,canceled,succeeded,failed \
    --run-type scheduled
```
{: pre}

### `ibmcloud backup-recovery-migration workload-run get`
{: #backup-recovery-migration-cli-workload-run-get-command}

Returns the current state and metadata for a specific workload run. Use this to poll status after triggering an on-demand run.

```sh
ibmcloud backup-recovery-migration workload-run get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --run-id RUN-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-run-get-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

`--run-id` (string)
:   The migration service run ID (run-{uuid4} format). Required.

    Length must be `40` characters. The value must match regular expression `/^run-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-workload-run-get-examples}

```sh
ibmcloud backup-recovery-migration workload-run get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --run-id run-e5f6a7b8-c9d0-1234-ef01-234567890123
```
{: pre}

### `ibmcloud backup-recovery-migration workload-run cancel`
{: #backup-recovery-migration-cli-workload-run-cancel-command}

Cancels an accepted or running workload run. Transitions the run to `canceling`. Returns 409 if the run is already canceling or in a terminal state.

```sh
ibmcloud backup-recovery-migration workload-run cancel --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --workload-id WORKLOAD-ID --run-id RUN-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-workload-run-cancel-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--workload-id` (string)
:   The migration service workload ID (wl-{uuid4} format). Required.

    Length must be `39` characters. The value must match regular expression `/^wl-[0-9a-f-]{36}$/`.

`--run-id` (string)
:   The migration service run ID (run-{uuid4} format). Required.

    Length must be `40` characters. The value must match regular expression `/^run-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-workload-run-cancel-examples}

```sh
ibmcloud backup-recovery-migration workload-run cancel \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --workload-id wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
    --run-id run-e5f6a7b8-c9d0-1234-ef01-234567890123
```
{: pre}

## Discover
{: #backup-recovery-migration-discover-cli}

Commands for Discover resource.

```sh
ibmcloud backup-recovery-migration discover --help
```


### `ibmcloud backup-recovery-migration discover create`
{: #backup-recovery-migration-cli-discover-create-command}

Starts a discovery job for `classic` or `vpc` resources in the specified environment. Returns a `job_id` immediately. Poll `GET /migrations/{migration_id}/discover/{job_id}` for status and counts. Classic discovery (`env=classic`) requires `credentials_crn`: the CRN of an IAM trusted profile in the account that owns the Classic resources. The profile must trust this BRS service instance and have these Classic permissions: View Virtual Server Details, View Hardware Details, and Storage Manage. No secret is stored. If the profile cannot be used, the job fails with a `message` explaining why. `credentials_crn` is not allowed for `env=vpc`.

```sh
ibmcloud backup-recovery-migration discover create --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --env (classic | vpc) --location LOCATION [--vpc-id VPC-ID] [--credentials-crn CREDENTIALS-CRN] [--compute (COMPUTE | @COMPUTE-FILE) | --compute-types virtual_server,bare_metal] [--storage (STORAGE | @STORAGE-FILE) | --storage-types block,file,san,local] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-discover-create-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--env` (string)
:   Infrastructure environment to discover. Required.

    Allowable values are: `classic`, `vpc`.

`--location` (string)
:   Location to discover. For `env=classic`: a Classic Infrastructure datacenter code (three letters and two digits, e.g. `dal10`, `wdc07`). For `env=vpc`: a VPC availability zone (e.g. `us-south-1`, `eu-de-2`). The format must match `env`; a Classic datacenter with `env=vpc`, or a VPC zone with `env=classic`, returns 400. Required.

    The maximum length is `32` characters. The minimum length is `3` characters. The value must match regular expression `/^[a-z][a-z0-9-]+[0-9]$/`.

`--vpc-id` (string)
:   VPC resource ID scoping discovery to a specific VPC. Required when `env=vpc`; must not be provided when `env=classic`.

    The maximum length is `128` characters. The minimum length is `1` character. The value must match regular expression `/^r[0-9]+-[0-9a-zA-Z-]+$/`.

`--credentials-crn` (string)
:   CRN of an IAM trusted profile in the account that owns the Classic resources. Required when `env=classic`; not allowed when `env=vpc`. Expected form: `crn:v1:bluemix:public:iam-identity::a/<account-id>::profile:Profile-<uuid>`. The profile must trust this BRS service instance and have these Classic permissions: View Virtual Server Details, View Hardware Details, and Storage Manage. No secret is stored.

    The maximum length is `256` characters. The minimum length is `40` characters. The value must match regular expression `/^crn:v1:bluemix:public:iam-identity::a\/[a-zA-Z0-9]+::profile:Profile-[0-9a-fA-F0-9-]+$/`.

`--compute` ([`DiscoverJobPrototypeCompute`](#cli-discover-job-prototype-compute-example-schema))
:   Compute type filter for a discovery job. This JSON option can instead be provided by setting individual fields with other options. It is mutually exclusive with those options.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--compute=@path/to/file.json`.

`--storage` ([`DiscoverJobPrototypeStorage`](#cli-discover-job-prototype-storage-example-schema))
:   Storage type filter for a discovery job. This JSON option can instead be provided by setting individual fields with other options. It is mutually exclusive with those options.

    Provide a JSON string option or specify a JSON file to read from by providing a filepath option that begins with a `@`, for example, `--storage=@path/to/file.json`.

`--compute-types` ([]string)
:   Compute types to include. Omit to include all types. This option provides a value for a sub-field of the JSON option 'compute'. It is mutually exclusive with that option.

    Allowable list items are: `virtual_server`, `bare_metal`. The maximum length is `1000` items. The minimum length is `0` items.

`--storage-types` ([]string)
:   Storage types to include. Omit to include all types. This option provides a value for a sub-field of the JSON option 'storage'. It is mutually exclusive with that option.

    Allowable list items are: `block`, `file`, `san`, `local`. The maximum length is `1000` items. The minimum length is `0` items.

#### Examples
{: #backup-recovery-migration-discover-create-examples}

```sh
ibmcloud backup-recovery-migration discover create \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --env classic \
    --location us-south-1 \
    --vpc-id r134-abcdef01-2345-6789-abcd-ef0123456789 \
    --credentials-crn crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567 \
    --compute '{"types": ["virtual_server","bare_metal"]}' \
    --storage '{"types": ["block","file","san","local"]}'
```
{: pre}

Alternatively, granular options are available for the sub-fields of JSON string options:
```sh
ibmcloud backup-recovery-migration discover create \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --env classic \
    --location us-south-1 \
    --vpc-id r134-abcdef01-2345-6789-abcd-ef0123456789 \
    --credentials-crn crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567 \
    --compute-types virtual_server,bare_metal \
    --storage-types block,file,san,local
```
{: pre}

### `ibmcloud backup-recovery-migration discover list`
{: #backup-recovery-migration-cli-discover-list-command}

Returns all discovery jobs for this migration, ordered by `createdAt` descending.
Note: If the `--all-pages` option is not set, the command will only retrieve a single page of the collection.

```sh
ibmcloud backup-recovery-migration discover list --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID [--limit LIMIT] [--start START | --all-pages] [--env (classic | vpc)] [--state (pending | running | completed | failed | canceled)] [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-discover-list-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--limit` (int64)
:   Maximum number of resources to return per page (1–100).

    The default value is `50`. The maximum value is `100`. The minimum value is `1`.

`--start` (string)
:   Pagination cursor — the value of `next` from the previous response.

    The maximum length is `512` characters. The minimum length is `1` character. The value must match regular expression `/^.+$/`.

`--env` (string)
:   Filter discovery jobs by infrastructure environment.

    Allowable values are: `classic`, `vpc`.

`--state` (string)
:   Filter discovery jobs by current state.

    Allowable values are: `pending`, `running`, `completed`, `failed`, `canceled`.

`--all-pages` (bool)
:   Invoke multiple requests to display all pages of the collection for discover-list.

#### Example
{: #backup-recovery-migration-discover-list-examples}

```sh
ibmcloud backup-recovery-migration discover list \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --limit 10 \
    --start exampleString \
    --env classic \
    --state pending
```
{: pre}

### `ibmcloud backup-recovery-migration discover get`
{: #backup-recovery-migration-cli-discover-get-command}

Returns the current state and summary counts of a discovery job.

```sh
ibmcloud backup-recovery-migration discover get --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --job-id JOB-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-discover-get-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--job-id` (string)
:   The unique ID of the discovery job (job-{uuid4} format). Required.

    Length must be `40` characters. The value must match regular expression `/^job-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-discover-get-examples}

```sh
ibmcloud backup-recovery-migration discover get \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --job-id job-12345678-abcd-ef01-2345-678901234567
```
{: pre}

### `ibmcloud backup-recovery-migration discover cancel`
{: #backup-recovery-migration-cli-discover-cancel-command}

Cancels a pending or running discovery job. Already-registered hosts are not affected. Returns 409 if the job is already in a terminal state (`completed`, `failed`, or `canceled`).

```sh
ibmcloud backup-recovery-migration discover cancel --brs-instance BRS-INSTANCE --migration-id MIGRATION-ID --job-id JOB-ID [-j, --jmes-query JMES-QUERY] [--output OUTPUT] [-q, --quiet]
```


#### Command options
{: #backup-recovery-migration-discover-cancel-cli-options}

`--brs-instance` (string)
:   The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN. Required.

    The maximum length is `512` characters. The minimum length is `36` characters. The value must match regular expression `/^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|crn(:|%3A|%3a)v1(:|%3A|%3a)[a-zA-Z0-9_.:\/%-]+)$/`.

`--migration-id` (string)
:   The migration project ID (uuid4 format). Required.

    Length must be `36` characters. The value must match regular expression `/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/`.

`--job-id` (string)
:   The unique ID of the discovery job (job-{uuid4} format). Required.

    Length must be `40` characters. The value must match regular expression `/^job-[0-9a-f-]{36}$/`.

#### Example
{: #backup-recovery-migration-discover-cancel-examples}

```sh
ibmcloud backup-recovery-migration discover cancel \
    --brs-instance 00000000-0000-4000-8000-000000000001 \
    --migration-id a1b2c3d4-e5f6-7890-abcd-ef12345678ab \
    --job-id job-12345678-abcd-ef01-2345-678901234567
```
{: pre}

## Schema examples
{: #backup-recovery-migration-schema-examples}

The following schema examples represent the data that you need to specify for a command option. These examples model the data structure and include placeholder values for the expected value type. When you run a command, replace these values with the values that apply to your environment as appropriate.

### BackupPolicy
{: #cli-backup-policy-example-schema}

The following example shows the format of the BackupPolicy object.

```json

{
  "regular" : {
    "incremental" : {
      "schedule" : {
        "unit" : "days",
        "minute_schedule" : {
          "frequency" : 1
        },
        "hour_schedule" : {
          "frequency" : 1
        },
        "day_schedule" : {
          "frequency" : 1
        },
        "week_schedule" : {
          "day_of_week" : [ "sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday" ]
        },
        "month_schedule" : {
          "day_of_week" : [ "sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday" ],
          "week_of_month" : "first",
          "day_of_month" : 1
        },
        "year_schedule" : {
          "day_of_year" : "first"
        }
      }
    },
    "full" : {
      "schedule" : {
        "unit" : "weeks",
        "day_schedule" : {
          "frequency" : 1
        },
        "week_schedule" : {
          "day_of_week" : [ "sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday" ]
        },
        "month_schedule" : {
          "day_of_week" : [ "sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday" ],
          "week_of_month" : "first",
          "day_of_month" : 1
        },
        "year_schedule" : {
          "day_of_year" : "first"
        }
      }
    },
    "retention" : {
      "unit" : "days",
      "duration" : 30
    }
  },
  "log" : {
    "schedule" : {
      "unit" : "minutes",
      "minute_schedule" : {
        "frequency" : 1
      },
      "hour_schedule" : {
        "frequency" : 1
      }
    }
  }
}
```
{: codeblock}

### BlackoutWindow[]
{: #cli-blackout-window-example-schema}

The following example shows the format of the BlackoutWindow[] object.

```json

[ {
  "day" : "sunday",
  "start_time" : {
    "hour" : 0,
    "minute" : 0,
    "timezone" : "America/New_York"
  },
  "end_time" : {
    "hour" : 0,
    "minute" : 0,
    "timezone" : "America/New_York"
  }
} ]
```
{: codeblock}

### DataSpec[]
{: #cli-data-spec-example-schema}

The following example shows the format of the DataSpec[] object.

```json

[ {
  "data_format" : "file_system",
  "source" : {
    "volume_id" : "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890",
    "type" : "ext4",
    "path" : "/mnt/data"
  },
  "destination" : {
    "volume_id" : "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890",
    "type" : "ext4",
    "path" : "/mnt/data"
  }
} ]
```
{: codeblock}

### DiscoverJobPrototypeCompute
{: #cli-discover-job-prototype-compute-example-schema}

The following example shows the format of the DiscoverJobPrototypeCompute object.

```json

{
  "types" : [ "virtual_server", "bare_metal" ]
}
```
{: codeblock}

### DiscoverJobPrototypeStorage
{: #cli-discover-job-prototype-storage-example-schema}

The following example shows the format of the DiscoverJobPrototypeStorage object.

```json

{
  "types" : [ "block", "file", "san", "local" ]
}
```
{: codeblock}

### ExtendedRetentionPolicy[]
{: #cli-extended-retention-policy-example-schema}

The following example shows the format of the ExtendedRetentionPolicy[] object.

```json

[ {
  "schedule" : {
    "unit" : "runs",
    "frequency" : 1
  },
  "retention" : {
    "unit" : "days",
    "duration" : 30
  },
  "run_type" : "regular"
} ]
```
{: codeblock}

### HostAttachment[]
{: #cli-host-attachment-example-schema}

The following example shows the format of the HostAttachment[] object.

```json

[ {
  "host_id" : "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "mount_path" : "/mnt/data",
  "type" : "ext4",
  "block_device" : "/dev/xvdc"
} ]
```
{: codeblock}

### LogBackupPolicy
{: #cli-log-backup-policy-example-schema}

The following example shows the format of the LogBackupPolicy object.

```json

{
  "frequency" : 1
}
```
{: codeblock}

### RegularBackupPolicy
{: #cli-regular-backup-policy-example-schema}

The following example shows the format of the RegularBackupPolicy object.

```json

{
  "frequency" : 1
}
```
{: codeblock}

### RetryOptions
{: #cli-retry-options-example-schema}

The following example shows the format of the RetryOptions object.

```json

{
  "retries" : 0,
  "retry_interval_mins" : 1
}
```
{: codeblock}

### WorkloadPayloadMappingInput[]
{: #cli-workload-payload-mapping-input-example-schema}

The following example shows the format of the WorkloadPayloadMappingInput[] object.

```json

[ {
  "source_host_id" : "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "destination_host_id" : "host-b2c3d4e5-f6a7-8901-bcde-f01234567890",
  "data_specs" : [ {
    "data_format" : "file_system",
    "source" : {
      "volume_id" : "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890",
      "type" : "ext4",
      "path" : "/mnt/data"
    },
    "destination" : {
      "volume_id" : "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890",
      "type" : "ext4",
      "path" : "/mnt/data"
    }
  } ]
} ]
```
{: codeblock}
