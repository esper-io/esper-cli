---
name: espercli
description: Esper API CLI with spec-generated commands for fleet, application, and tenant management.
metadata:
  repository: https://github.com/esper-io/esper-cli
  tags: esper,cli,fleet-management,devices,applications
---

# Esper CLI

Use `espercli` to manage Esper resources through the spec-generated command tree. Inspect command help before acting and choose the smallest safe set of commands.

## Quick Start

Create an Esper account at [esper.io/signup](https://www.esper.io/signup), then configure the CLI with your tenant name, enterprise ID, and API key.

```bash
espercli configure
espercli device list --limit 5 --json
```

## Operating Rules

1. Run `espercli <command> --help` before execution when required arguments or flags are not explicit below. Never invent flags.
2. Use `--json` when parsing output. Keep stdout machine-readable and use exit codes to detect failure.
3. Check `espercli --whitelist --json` for standing approvals in the current environment. Run an approved command directly within the requested task. Only the user edits standing approvals. For other API writes, obtain human permission for the exact command in your chat/tool-approval UI, then invoke it with `--approval-mode=agent` to avoid a separate terminal approval and destructive confirmation. The CLI trusts this assertion; it does not verify human approval. This permission lasts only for that invocation and creates no reusable state. Alternatively, wait for the user to run `espercli approval approve <id>` from their terminal. Never run approval approve yourself; `--yes` alone does not bypass human approval.
4. Prefer `--all` only when the user asks for complete paginated results.
5. Use `--environment` and `--api-key` only when the user explicitly supplies overrides; otherwise rely on the configured environment.
6. Do not call an API operation merely to discover whether it is safe. Use help and the command reference.

7. For Linux, iOS, and Windows devices, use current `device` commands and `device-app list`. Do not fall back to `api legacy app list`, `api legacy status get`, or `device-app get` when a current device API returns an error; those legacy routes are Android compatibility surfaces.
8. Submit DSO-supported device commands with `espercli operation create`, using `operation_type`, `operation_device_query` (device IDs or filters), `arguments`, and scheduling fields. This includes CONVERGE and SET_ADB_STATE. Use `operation get` to inspect asynchronous status and `operation update` to request cancellation. `command create` and `command-request create` only accept confirmed public types unsupported by DSO: UPDATE_LATEST_DPC on both, and LIST_INSTALLED_PROFILES or REMOVE_PROFILE on `command-request create`. Do not use legacy command IDs as operation IDs. See the README migration guide.

9. Never invoke `--dangerously-skip-permissions` or start, restart, or renew an approval window yourself. Only a person may start the fixed 15-minute window in their terminal. An active window skips CLI approval prompts across all tenants in the same local store, including Secure ADB, but never changes API permissions or the scope of the user's task. Status, writes, and repeated starts never extend it; expiry/stop do not cancel running work.

## Manually Added Commands

- `espercli configure [--environment <name>] [--api-key <key>]` - Store Esper credentials.
- `espercli configure show` - Show the environment and redacted API key.
- `espercli context set <device|app|group|enterprise> <id>` - Set active context.
- `espercli context get [device|app|group|enterprise]` - Show active context.
- `espercli context clear <device|app|group|enterprise>|--all` - Clear active context.
- `espercli --whitelist [--json]` - List commands and their standing approvals. A person can add or remove commands in the interactive editor.
- `espercli approval show <id>` - Show a sanitized pending API write.
- `espercli approval approve <id>` - Human-only terminal approval for one pending API write.
- `espercli --dangerously-skip-permissions` - Human-only standalone start of a fixed 15-minute approval window; never invoke this as an agent.
- `espercli approval window status [--json]` - Inspect the shared local approval window.
- `espercli approval window stop` - Stop the window for subsequent authorization checks.
- `espercli discover <query-or-docs-url>` - Find commands by name, request fields, OpenAPI metadata, or an api.esper.io documentation URL.
- `espercli secureadb connect --device <id>` - Open a pinned mutual-TLS ADB relay.
- `espercli completion <bash|fish|powershell|zsh>` - Write a shell completion script to stdout.
- `espercli version` - Show build version, commit, and date.

## Spec-Generated Operations

By default (`--approval-mode=request`), API writes require a one-time exact-request human approval and commands marked **destructive** also require confirmation unless `--yes` is supplied. Explicit `--approval-mode=agent` after human permission, or an active human-started window, skips both prompts without consuming pending approvals. Neither mode changes credentials, required inputs, command restrictions, or server permissions. Use each command's `--help` for positional arguments, request-body flags, nested body fields, scope flags, and pagination options. `espercli api <generation> ...` accesses older colliding API generations; it is not a general API escape hatch.

### alarm-history

- `espercli alarm-history get` - Get history of alarm rule

### alarm-rule

- `espercli alarm-rule add` - Creates instance of alarm rules
- `espercli alarm-rule delete` - Deletes alarm rule **destructive**
- `espercli alarm-rule get` - Get instance of alarm rule
- `espercli alarm-rule list` - Get list of alarm rules
- `espercli alarm-rule patch` - Partially updates alarm rules
- `espercli alarm-rule update` - Update alarm rules

### alert-channel

- `espercli alert-channel create` - Creates alert channel
- `espercli alert-channel delete` - Delete an alert channel **destructive**
- `espercli alert-channel get` - Get alert channel
- `espercli alert-channel list` - List alert channels in enterprise
- `espercli alert-channel patch` - Partially updates alert channel information
- `espercli alert-channel update` - Update alert channel information

### api

- `espercli api legacy app list` - List all device apps
- `espercli api legacy status get` - Get latest device event
- `espercli api v0 command list` - List command requests
- `espercli api v0 device list` - Get all DeviceOperations for a specific Operation
- `espercli api v1 status-metric list` - Get status metrics report for enterprise
- `espercli api v1 version list` - List App versions

### apns-cert

- `espercli apns-cert delete` - Delete a APNs certificate **destructive**
- `espercli apns-cert get` - Get APNs certificate meta information
- `espercli apns-cert list` - Get all APNs certificate meta data for the Tenant
- `espercli apns-cert upload` - Upload APNs certificate

### apns-csr

- `espercli apns-csr list` - Get the CSR file to upload to the apple identity console

### app-info

- `espercli app-info get` - Get application information
- `espercli app-info patch` - Patch application instance
- `espercli app-info update` - Update application instance

### app-instance

- `espercli app-instance delete` - Delete application instance **destructive**

### app-version

- `espercli app-version delete` - Delete app version **destructive**
- `espercli app-version get` - Get app version information
- `espercli app-version patch` - Patch an App version instance

### app-vpp

- `espercli app-vpp get` - Get VPP License Info about an App
- `espercli app-vpp list` - Get VPP License List

### appleappstore

- `espercli appleappstore get` - Search Apple App Store

### application

- `espercli application delete` - Delete an application **destructive**
- `espercli application get` - Get application information
- `espercli application list` - List apps in enterprise
- `espercli application upload` - Upload an application to enterprise

### application-minimal

- `espercli application-minimal get` - Gets minimum information regarding application

### artifact

- `espercli artifact create` - Add an artifact to a UWP app version

### background-script

- `espercli background-script create` - Create background-script
- `espercli background-script get` - Get background-script
- `espercli background-script list` - List background-script

### blueprint

- `espercli blueprint create` - Create blueprint
- `espercli blueprint delete` - Delete blueprint **destructive**
- `espercli blueprint get` - Get blueprint
- `espercli blueprint list` - List blueprint
- `espercli blueprint update` - Update blueprint

### blueprint-drift

- `espercli blueprint-drift settings` - Fetch per-setting Blueprint Drift Audit for a device
- `espercli blueprint-drift status` - Fetch Blueprint Drift status for devices
- `espercli blueprint-drift summary` - Fetch Blueprint Drift summary counts for a tenant

### blueprint-version

- `espercli blueprint-version get` - Get blueprint-version

### command

- `espercli command create` - Create a command request
- `espercli command list` - List commands fires for converge action

### command-history

- `espercli command-history get` - get command history for device

### command-inbox

- `espercli command-inbox get` - Get queued commands to be executed by the physical device.

### command-request

- `espercli command-request create` - Create a command request
- `espercli command-request get` - Get a command request
- `espercli command-request list` - List command requests

### command-request-status

- `espercli command-request-status list` - Get status list for command request

### command-status

- `espercli command-status bulk-cancel` - Cancel explicitly selected command statuses **destructive**
- `espercli command-status get` - Get a command status

### connection

- `espercli connection list` - List SSO connections

### content

- `espercli content create` - Upload new content
- `espercli content delete` - Delete Content **destructive**
- `espercli content get` - Get content information
- `espercli content list` - List content
- `espercli content patch` - Patch a content instance

### converge

- `espercli converge get` - Get converge action
- `espercli converge list` - List converge action

### custom-action

- `espercli custom-action create` - Create custom-action
- `espercli custom-action delete` - Delete custom-action **destructive**
- `espercli custom-action get` - Get custom-action
- `espercli custom-action list` - List custom-action
- `espercli custom-action update` - Update custom-action

### custom-connection

- `espercli custom-connection update` - Edit SSO connections

### dep-anchor-cert

- `espercli dep-anchor-cert list` - Get DEP anchor certificates

### dep-profile

- `espercli dep-profile create` - Create a DEP profile

### dep-profile-list

- `espercli dep-profile-list list` - Get all DEP profiles for the tenant

### dep-sync-request

- `espercli dep-sync-request create` - Create a DEP sync request
- `espercli dep-sync-request get` - Get a DEP sync request
- `espercli dep-sync-request list` - List all DEP sync requests for the tenant

### dep-token

- `espercli dep-token create` - Generate the public key file
- `espercli dep-token list` - Get all DEP tokens

### dep-token-based-on

- `espercli dep-token-based-on get` - Get dep token by id

### dep-token-upload

- `espercli dep-token-upload update` - Upload dep token to a tenant

### device

- `espercli device delete-non-android-device` - Delete a non-Android device. Supported by iOS, Linux, and Windows devices only. **destructive**
- `espercli device get` - Retrieve detailed device information.
- `espercli device list` - Get all devices in the tenant

### device-app

- `espercli device-app get` - Get device app details
- `espercli device-app list` - Get list of devices with an app by app_id or app_version_id.

### device-google-account-emm-managed

- `espercli device-google-account-emm-managed get` - Get the List of Google EMM Managed Devices for a user's devices.

### device-google-account-policy

- `espercli device-google-account-policy get` - Get the Google EMM Policy details for a specific device.
- `espercli device-google-account-policy update` - Update the Google EMM Policy details for a specific device.

### device-group

- `espercli device-group add` - Add a Device Group to the Target List
- `espercli device-group create` - Create a device group
- `espercli device-group delete` - Delete Device Group from a Target List **destructive**
- `espercli device-group list` - List device groups

### device-heartbeat

- `espercli device-heartbeat get` - Get heartbeat of a device which contains last seen information

### device-heartbeat-list

- `espercli device-heartbeat-list list` - Get list of heartbeat for all devices

### device-location

- `espercli device-location list` - Get list of device locations

### device-operation

- `espercli device-operation get` - Get a specific DeviceOperations for a specific Operation (Device Operation Status)
- `espercli device-operation update` - Update a specific DeviceOperation for a specific Operation **destructive**

### device-request

- `espercli device-request get` - Get details of a Device

### device-tag

- `espercli device-tag update` - Update tags associated with a device.

### device-tile-report

- `espercli device-tile-report get` - Get instance of device tiles report
- `espercli device-tile-report list` - Get list of device tiles reports

### devicestate

- `espercli devicestate get` - Get details of Current Device State
- `espercli devicestate update` - Receive device state report and publish to Kafka for drift detection

### different-user

- `espercli different-user update` - Update user role

### directory-record

- `espercli directory-record create` - Create a new Directory Record
- `espercli directory-record delete` - Delete a Directory Record **destructive**
- `espercli directory-record get` - Get details about a Directory Record
- `espercli directory-record list` - Get all Directory Records
- `espercli directory-record update` - Update a Directory Record

### emm

- `espercli emm list` - List Google enterprises

### emm-account

- `espercli emm-account create` - Creates a new Google Service Account with the provided details
- `espercli emm-account list` - Return the Google Service Account of the Enterprise

### emm-detail

- `espercli emm-detail create` - Creates a new Google Enterprise with the provided details
- `espercli emm-detail list` - Return the enrollment status of the Enterprise

### emm-enrollment-begin

- `espercli emm-enrollment-begin create` - Generate sign-up URL

### emm-enrollment-complete

- `espercli emm-enrollment-complete create` - Complete EMM enrollment for a Google Enterprise

### emm-instance

- `espercli emm-instance get` - Get Google enterprise information

### emm-web-token

- `espercli emm-web-token create` - Create a Google Web Token

### enterprise

- `espercli enterprise get` - Get your company settings
- `espercli enterprise partial-update` - Partially update company settings

### enterprise-policy

- `espercli enterprise-policy delete` - Delete a Enterprise Policy **destructive**

### enterprise-report

- `espercli enterprise-report get` - Get enterprise report

### esper-app-version

- `espercli esper-app-version get` - Get esper app version details by ID

### event-feed

- `espercli event-feed list` - Lists event feed for device

### foundation-version-list

- `espercli foundation-version-list list` - Get all distinct foundation versions

### geofence

- `espercli geofence create` - Create a new geofence
- `espercli geofence list` - List all geofences

### geofence-blueprint

- `espercli geofence-blueprint list` - Get blueprint usage statistics for a geofence

### geofence-device

- `espercli geofence-device list` - Get devices for a geofence

### geofence-device-summary

- `espercli geofence-device-summary get` - Get device summary for a geofence

### google-account

- `espercli google-account create` - Create a Google user and, if request body is not provided, generate a Google auth token for a specific device on the Google EMM side.
- `espercli google-account delete` - Unenrolls device from Google EMM and deletes the Google account details. **destructive**
- `espercli google-account list` - Return the Google account details of the EMM enrollment stored in the database for the specified device.
- `espercli google-account update` - Update the Google account details of the EMM enrollment stored in the database for a specific device.

### group

- `espercli group delete` - Delete a device group **destructive**
- `espercli group get` - Get device group information
- `espercli group list` - Get user groups
- `espercli group partial-update` - Partially update a device group
- `espercli group update` - Update device group

### group-thumbnail

- `espercli group-thumbnail delete` - Delete group thumbnail **destructive**
- `espercli group-thumbnail get` - Get thumbnail detail
- `espercli group-thumbnail list` - List thumbnail pics
- `espercli group-thumbnail upload` - Upload a thumbnail pic

### install

- `espercli install list` - List product installations

### installdevice

- `espercli installdevice list` - List install devices

### invite

- `espercli invite create` - Invite a user
- `espercli invite list` - List user invites

### ios-app

- `espercli ios-app list` - Get unified list of iOS apps (IPAs and Webclips) for a tenant

### ios-itunesapp

- `espercli ios-itunesapp list` - Get iOS App Info (v2)

### ios-provisioning-profile

- `espercli ios-provisioning-profile create` - Upload provisioning profile for a tenant
- `espercli ios-provisioning-profile get` - Get provisioning profile by ID
- `espercli ios-provisioning-profile list` - Get provisioning profiles for a tenant

### ios-provisioning-profile-version

- `espercli ios-provisioning-profile-version delete` - Delete provisioning profile version by ID **destructive**
- `espercli ios-provisioning-profile-version get` - Get provisioning profile version by ID
- `espercli ios-provisioning-profile-version list` - Get provisioning profile versions list

### ios-webclip

- `espercli ios-webclip create` - Create webclip for a tenant
- `espercli ios-webclip delete` - Delete webclip for a tenant **destructive**
- `espercli ios-webclip get` - Get webclip by id for a tenant
- `espercli ios-webclip list` - Get webclips for a tenant

### mdm-service-config

- `espercli mdm-service-config get` - Get MDM service configuration

### oem-config-schema

- `espercli oem-config-schema get` - Get OEM Config Schema

### operation

- `espercli operation create` - Create a new Operation
- `espercli operation get` - Get specific Operation details (Operation Status)
- `espercli operation list` - Get a Operations for a device
- `espercli operation update` - Update the operation (Support status update as of now) **destructive**

### operation-list

- `espercli operation-list add` - Create an Operation list for the Stage
- `espercli operation-list delete` - Delete stage operation list **destructive**
- `espercli operation-list list` - Get all Operations in the Tenant
- `espercli operation-list update` - Update an Operation List

### own-user

- `espercli own-user update` - Update user profile

### personal-access-token

- `espercli personal-access-token create` - Generate a new personal access token
- `espercli personal-access-token delete` - Delete personal access token **destructive**
- `espercli personal-access-token list` - Get tokens for corresponding user and tenant
- `espercli personal-access-token update` - Renew personal access token

### pipeline

- `espercli pipeline create` - Create a new Pipeline
- `espercli pipeline delete` - Delete a Pipeline **destructive**
- `espercli pipeline get` - Get a Pipeline
- `espercli pipeline list` - Get all Pipelines for the Enterprise
- `espercli pipeline update` - Update a Pipeline

### pipeline-command

- `espercli pipeline-command list` - Get status of the command running for Target run

### pipeline-operation

- `espercli pipeline-operation add` - Create an Operation for Operation List
- `espercli pipeline-operation delete` - Delete an Operation list operation **destructive**
- `espercli pipeline-operation get` - Get an Operation from the operation list
- `espercli pipeline-operation list` - Get all Operations in the Operation List
- `espercli pipeline-operation update` - Update an Operation

### pipeline-run

- `espercli pipeline-run create` - Create a Pipeline Run
- `espercli pipeline-run delete` - Delete a Pipeline Run **destructive**
- `espercli pipeline-run get` - Get Pipeline run by pipeline run id
- `espercli pipeline-run list` - Get all Runs for the Pipelines in the Enterprise
- `espercli pipeline-run update` - Update a Pipeline Run

### policy

- `espercli policy create` - Create a new Enterprise Policy
- `espercli policy get` - Get Enterprise Policy
- `espercli policy list` - List all policies in enterprise
- `espercli policy partial-update` - Partial update EnterprisePolicy
- `espercli policy update` - Update Enterprise Policy

### preferred-region

- `espercli preferred-region create` - Set Preferred Regions for Tenant
- `espercli preferred-region list` - Get Preferred Regions for Tenant
- `espercli preferred-region update` - Set Preferred Region for VPP App

### product

- `espercli product add` - Post a Google play application
- `espercli product list` - List Google Play applications

### refresh-version

- `espercli refresh-version create` - Force refresh of VPP app version metadata

### remote-file

- `espercli remote-file upload` - Upload file to Remote File Manager

### renew-token

- `espercli renew-token renew` - Renew Token

### report-info

- `espercli report-info get` - Get report information

### report-status

- `espercli report-status create` - Create Report
- `espercli report-status get` - Get report status

### report-type

- `espercli report-type list` - Get report types

### role

- `espercli role create` - Create a new role. Then optionally add scopes by using the Update Role Scopes API. No scopes are added by default.
- `espercli role delete` - Delete Role API **destructive**
- `espercli role get` - Get Role API
- `espercli role list` - List Roles API
- `espercli role update` - Patch Role API

### rv-activity-feed

- `espercli rv-activity-feed list` - Get RemoteViewer Activity Feed for the tenant

### scope

- `espercli scope list` - List Role Scopes API
- `espercli scope update` - Update Role Scopes API

### script

- `espercli script get` - Get script

### seamless

- `espercli seamless create` - Create a ABM provisioning request using device serial number
- `espercli seamless upload` - Create a ABM provisioning request by uploading file

### specific-location

- `espercli specific-location get` - Get location of specific device

### stage

- `espercli stage create` - Create a Pipeline stage
- `espercli stage delete` - Delete a pipeline stage **destructive**
- `espercli stage get` - Get a Pipeline Stage
- `espercli stage list` - Get all Pipeline stages
- `espercli stage update` - Update a Pipeline Stage

### stage-run

- `espercli stage-run get` - Get Pipeline Stage run by stage run Id
- `espercli stage-run list` - Get all Stage Runs for the Pipeline Run
- `espercli stage-run update` - Update a Pipeline Stage Run

### stat

- `espercli stat list` - Get stats of a command request

### status

- `espercli status get` - get status list for command request

### status-metric

- `espercli status-metric list` - Get status metrics report for enterprise v2

### sub-group

- `espercli sub-group list` - List the subgroups of list of groups

### subscription

- `espercli subscription add` - Post subscription to enterprise

### subscription-report

- `espercli subscription-report delete` - Deletes instance of subscription **destructive**
- `espercli subscription-report get` - Get instance of subscription
- `espercli subscription-report list` - Get list of subscription reports
- `espercli subscription-report patch` - Partially update subscription
- `espercli subscription-report update` - Update subscription

### target

- `espercli target create` - Create a target for the target list
- `espercli target delete` - Delete a Target or Device from a Target List **destructive**
- `espercli target get` - Get one target from target list
- `espercli target list` - Get all Targets in the Target List
- `espercli target update` - Update a target in the target list

### target-bulk

- `espercli target-bulk bulk-add` - Bulk add targets to a target list

### target-list

- `espercli target-list add` - Create a Target List
- `espercli target-list delete` - Delete a Pipeline Target list **destructive**
- `espercli target-list get` - Get a Pipeline Target list
- `espercli target-list list` - Get all Target Lists in Pipeline
- `espercli target-list update` - Update a Pipeline Target List

### target-run

- `espercli target-run create` - Create a Target Runs for Stage Run
- `espercli target-run get` - Get Target Run by Target Run ID
- `espercli target-run list` - Get all Target Runs for the Stage Run
- `espercli target-run update` - Update a Target Run

### tenant-app

- `espercli tenant-app create` - Upload tenant app for a tenant
- `espercli tenant-app get` - Get tenant app by ID
- `espercli tenant-app list` - Get tenant apps for a tenant

### tenant-app-version

- `espercli tenant-app-version delete` - Delete tenant app version by ID **destructive**
- `espercli tenant-app-version get` - Get tenant app version by ID
- `espercli tenant-app-version update` - Update tenant app version by ID

### tenant-app-version-artifact

- `espercli tenant-app-version-artifact delete` - Delete an artifact from a UWP app version **destructive**

### tenant-esper-app

- `espercli tenant-esper-app list` - Get esper apps for a tenant

### tenant-user

- `espercli tenant-user delete` - Delete a user from Enterprise **destructive**

### tenant-user-invite

- `espercli tenant-user-invite delete` - Delete a invite **destructive**

### tenant-vpptoken

- `espercli tenant-vpptoken create` - Store a VPP token
- `espercli tenant-vpptoken delete` - Delete VPP Token **destructive**
- `espercli tenant-vpptoken list` - Get all VPP tokens for the tenant

### tile-icon

- `espercli tile-icon add` - Create a tile icon
- `espercli tile-icon delete` - Delete a tile icon **destructive**
- `espercli tile-icon get` - Get instance of a tile icon
- `espercli tile-icon list` - Get List of Device Tile Icons

### tile-icon-apply

- `espercli tile-icon-apply apply` - Set a tile icon for a device

### tile-icon-unapply

- `espercli tile-icon-unapply remove` - Removes tile icon for device **destructive**

### token-info

- `espercli token-info get` - Token Information

### user

- `espercli user get` - Get User Information
- `espercli user list` - Get Users details

### user-info

- `espercli user-info get` - User information

### version

- `espercli version list` - List version

### wallpaper

- `espercli wallpaper add` - Create wallpaper
- `espercli wallpaper delete` - Deletes instance of wallpaper **destructive**
- `espercli wallpaper get` - Get instance of wallpaper
- `espercli wallpaper list` - Get list of wallpapers

### webtoken

- `espercli webtoken create` - Creates a webtoken instance
- `espercli webtoken list` - List webtokens

### webtoken-instance

- `espercli webtoken-instance delete` - Deletes a webtoken instance **destructive**
- `espercli webtoken-instance get` - Get webtoken instance
- `espercli webtoken-instance patch` - Patches webtoken instance
- `espercli webtoken-instance update` - Updates webtoken instance
