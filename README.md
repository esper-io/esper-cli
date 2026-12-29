<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/esper-logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="assets/esper-logo-light.svg">
    <img src="assets/esper-logo-light.svg" alt="Esper" width="252" height="80">
  </picture>
</p>

# Esper CLI 2.0

## Give your Agent a Helper Andi

`espercli` is a command-line interface (CLI) for Esper. People and AI agents can
use it to send requests to the public Esper API.

## What Is espercli?

Esper CLI is an AI-agent-ready command-line interface for device management.
It gives people and agents access to Esper APIs for devices, apps, blueprints,
and pipelines. Your agents can check device state, manage apps, run operations,
and find issues without working out each API request.

AI agents need clear commands and results to manage devices. Esper CLI lets
agents find the right command, read results as JSON, and use them in workflows.
Built-in help explains each command. Human approval keeps you in control of
changes to your devices and data.

## Features

- Use `--help` to see the available commands and flags.
- Use `--json` to get the full API response as JSON.
- Use flags such as `--enterprise`, `--device`, and `--pipeline` to select resources.
- Get human approval before a command changes data through the API.
- Give a second confirmation before an operation that can delete data or reset a device.
- Use shell completion to enter commands.
- Use exit codes to check the result in a script.

## Try It

Create an Esper account at [esper.io/signup](https://www.esper.io/signup).
Run `configure` without flags. Enter the tenant name, enterprise ID, and API key
when the CLI asks for them.

```bash
espercli configure
espercli configure show
```

Show the device commands:

```bash
espercli device --help
```

Get up to five devices as JSON. Use `jq` to select the fields:

```bash
espercli device list --limit 5 --json |
  jq '.content.results[] | {id, name, state}'
```

`configure` sets the active enterprise for scoped commands. Use `context set`
to select a different enterprise or a device for later commands.

```bash
espercli context set enterprise <enterprise-id>
espercli context set device <device-id>
espercli context get
```

Use this command format:

```text
espercli <singular-noun> <verb> [positional IDs] [flags]
```

For example:

```bash
espercli device get <device-id>
espercli application upload <enterprise-id> --app-file ./app.apk
espercli geofence list --limit 20
```

### Check Blueprint Drift

Start with a tenant summary, then check up to 100 device UUIDs in one request.
Use `settings` to see which settings differ from the assigned blueprint.

```bash
espercli blueprint-drift summary --json
espercli device list --fields id,name --limit 2 --json
espercli blueprint-drift status --device-ids "$DEVICE_ID,$SECOND_DEVICE_ID" --json
espercli blueprint-drift settings "$DEVICE_ID" --json
```

### Update device tags or cancel queued commands

Both commands require [write approval](#safe-writes) by default. To update an
Apple, Linux, or Windows device, supply tag UUIDs in `add`, `remove`, or both.
Each list accepts up to five tags. Keep the lists disjoint.

```bash
espercli device-tag update "$DEVICE_ID" --body '{"add":["550e8400-e29b-41d4-a716-446655440001"]}'
```

Bulk cancellation accepts 1 to 1,000 **command status UUIDs**. Only queued or
scheduled statuses can be cancelled. Review the selected statuses before
confirming, then compare `cancelled_count` with `requested_count` in the response.

```bash
espercli command-status bulk-cancel --body '{"command_status_ids":["550e8400-e29b-41d4-a716-446655440002"],"reason":"Maintenance window closed"}' --json
```

## Migration from the Python CLI

This Go CLI is a brand-new implementation. It is not an update from the Python CLI.
There is no migration path from the Python CLI to this version. Do not assume
that existing commands or scripts work without changes.

The Python CLI is not abandoned. You can continue to use the
[Python version on `develop`](https://github.com/esper-io/esper-cli/tree/develop).
You do not need to switch to the Go CLI.

## Install

Release files are available for Linux, macOS, and Windows on x86 (64-bit Intel/AMD)
and arm64.

### macOS

Use the install script on Apple Silicon or Intel Macs:

```bash
curl -fsSL https://raw.githubusercontent.com/esper-io/esper-cli/main/install.sh | sh
```

The script uses Homebrew if it is available. Otherwise, it downloads the correct
Mac binary, verifies its checksum, and installs to `~/.local/bin`.

To download directly without Homebrew, set the install directory first:

```bash
export ESPERCLI_INSTALL_DIR="$HOME/.local/bin"
curl -fsSL https://raw.githubusercontent.com/esper-io/esper-cli/main/install.sh | sh
```

Add `~/.local/bin` to `PATH` if needed. The direct download does not require Xcode
or Apple's Command Line Tools.

You can also install with Homebrew directly:

```bash
brew install esper-io/tap/espercli
```

To update an existing installation:

```bash
brew update
brew upgrade espercli
```

You can also download a macOS release archive from GitHub releases. Extract the
archive. Put `espercli` in a directory on `PATH`.

### Linux

```bash
curl -fsSL https://raw.githubusercontent.com/esper-io/esper-cli/main/install.sh | sh
```

The script detects x86 or arm64, verifies the release checksum, and installs
to `~/.local/bin`. Add this directory to `PATH` if it is not already there.
Run the same command to update.

### Windows

Run in PowerShell:

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/esper-io/esper-cli/main/install.ps1 | Invoke-Expression
```

The script detects x86 or arm64, verifies the release checksum, and installs
to `%LOCALAPPDATA%\Programs\espercli`. It adds this directory to your user `PATH`.
Run the same command to update.

### Go install

Install Go 1.23 or a later version.

```bash
go install github.com/esper-io/esper-cli/cmd/espercli@latest
```

## Safe Writes

Read commands do not need approval. By default, before an API write, the CLI stops and shows
an approval ID. It does not send the write request:

```text
approval required for POST /v2/blueprints/
review: espercli approval show <id>
human approval: espercli approval approve <id>
```

1. Run `espercli approval show <id>` to examine the request. The CLI hides secret values.
2. Run `espercli approval approve <id>` in an interactive terminal. A human must give the approval.
3. Run the original command again without changes.

Approval applies only to that request method, target, query, body, and environment.
Approval expires after 15 minutes. You can use it only once.

An operation that can delete data or reset a device needs a second target confirmation.
Use `--yes` to omit only this second confirmation. It does not give human approval
or remove the approval requirement.

### Pre-approve a command for automation

Run `espercli --whitelist` in your terminal to see write commands for the current
environment. A check mark (`[x]`) identifies a command with standing approval.
Read-only API commands already run without approval.

For example, enter these lines in the whitelist editor to find blueprint commands
and allow future blueprint updates:

```text
find blueprint
allow blueprint update
done
```

The next `espercli blueprint update` runs without an approval prompt. The entry
covers **all targets, scopes, and payloads** accepted by that command at the
displayed API base URL, subject to the caller's API permissions. For a destructive
command, standing approval also skips the target confirmation. Secure ADB lists
`secureadb connect --force-enable` separately because it performs an additional write.

Entries persist in the local approval store until removed. Enter
`remove blueprint update` in the same editor to withdraw approval.
Agents and scripts can use `espercli --whitelist --json` to inspect the environment
and each command's `approved` and `destructive` fields. Only interactive input
can edit entries. Use `--environment` to select a different environment.

### Human-started 15-minute window

A person can start a fixed approval window from their terminal:

```bash
espercli --dangerously-skip-permissions
espercli approval window status --json
espercli approval window stop
```

The standalone flag requires a real terminal and typing `start unrestricted window`.
It skips all API-write approvals and destructive confirmations, including Secure ADB,
across all tenants using the same local approval store. It cannot be combined with
a write command. `--yes` and agent mode cannot replace the typed confirmation.

The window expires exactly 15 minutes after its saved start time. Activity, status,
and repeated flag invocations never extend it. Stop is idempotent. Expiry/stop affect
subsequent authorization checks, not running commands or existing ADB sessions.
Pending exact-request approvals remain unchanged and keep their original expiry.
Tenant reconfiguration and `--environment` overrides do not end the window.
Separate approval-store directories selected through `ESPER_CREDS_FILE` stay separate.
Credentials, required-input questions, command restrictions, and API permissions still apply.

### Inline agent approval

An agent can obtain permission for the intended command through its own chat or
tool-approval UI, then run that exact command with `--approval-mode=agent`:

```bash
espercli blueprint delete <blueprint-id> --approval-mode=agent
```

This skips terminal approval and destructive confirmation only for that invocation,
including composite Secure ADB writes. It creates no reusable permission, consumes
no pending approvals, and never starts or extends a window. The default is
`--approval-mode=request`; there is no environment/config switch for agent mode.

**Trust boundary:** Anyone who can invoke agent mode can bypass the terminal gate.
The CLI trusts the agent to obtain permission; it does not verify human approval.
The local terminal/file model is not OS-authenticated human identity either.
Agents must obtain permission before using agent mode and must never invoke
`--dangerously-skip-permissions` or start, restart, or renew a window themselves.
An active window removes CLI approval prompts, not the obligation to stay within
the user's requested task.

## Agent Guidance

[`SKILL.md`](SKILL.md) gives AI agents instructions for the CLI. It explains how
to select commands, read JSON, and get human approval. Automation generates this
file from the same command data as the CLI. Automated checks find differences
between the guide and the command data.

## Releases

To publish a release, push a new `vMAJOR.MINOR.PATCH` tag to GitHub. Tag a
commit on `main` and match the major and minor version in
`internal/version/version.go` at that commit. Use a numeric patch without leading
zeros.

For example, to release `v2.0.3` from the latest `main`:

```bash
git fetch origin main
git tag v2.0.3 origin/main
git push origin refs/tags/v2.0.3
```

The tag starts Go tests, verification checks, and installer tests. After they
pass, GoReleaser publishes the platform archives and checksums to GitHub Releases
and updates the Homebrew formula. Pull requests and pushes to `main`, including
version changes, produce ordinary CI snapshots.

## License

Apache-2.0. See [LICENSE](LICENSE).
