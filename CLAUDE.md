# Jenkins CLI - Agent Guide

## Quick Reference

- **Binary:** `jenkins`
- **Config file:** `~/.config/jenkins-cli/config.yaml`
- **Env vars:** `JENKINS_URL`, `JENKINS_USER`, `JENKINS_TOKEN`, `JENKINS_INSECURE`, `JENKINS_READ_ONLY`,
  `JENKINS_NO_INPUT`, `JENKINS_QUIET`, `JENKINS_NO_UPDATE_NOTIFIER`, `JENKINS_NO_BUG_REPORTS`
- **Agent safety:** `--read-only` (or `JENKINS_READ_ONLY=1`, or `read_only` in the profile) blocks every
  write; destructive commands need `--confirm`; `jenkins commands resolve -- <args>` shows a command's
  effect without running it
- **CLI bugs:** `jenkins report-bug --title "what broke"` (see "Bug reports from agents")
- **Auth method:** Username + API token (not password; generate at `<jenkins-url>/user/<username>/configure`)
- **Config priority:** CLI flags > environment variables > profile config
- **Updates:** `jenkins update --yes` installs the latest release (macOS, Linux, Windows); `jenkins update --check -o json` only reports. The once-a-day update notice prints on stderr only in interactive terminals; it is off when stderr is not a terminal, `CI` is set, `JENKINS_NO_UPDATE_NOTIFIER=1` or `NO_UPDATE_NOTIFIER=1` is set, or `--quiet` is on.

## Setup

```bash
# Interactive login (prompts for URL, username, API token, profile name)
jenkins login

# Or set environment variables for non-interactive use
export JENKINS_URL=https://jenkins.example.com
export JENKINS_USER=admin
export JENKINS_TOKEN=11xxxxxxxxxxxxxxxxxx
```

## Job Path Notation

Jenkins organizes jobs in folders using slash-separated paths:

```
my-job                        # root-level job
my-folder/my-job              # job inside a folder
team/project/deploy-pipeline  # nested folders
```

All job commands accept this path format. Use `jenkins job list --recursive` to discover paths.

## Output Formats

All list/get commands support three output formats via `-o`:

- `-o table` (default) -- human-readable tabular output
- `-o json` -- JSON, ideal for programmatic parsing with jq
- `-o yaml` -- YAML, useful for config management

**For agents:** Always use `-o json` when you need to parse or process output programmatically.

## Common Workflows

### Check server connectivity

```bash
# Show server status (version, mode, executors, etc.)
jenkins status -o json

# Show current authenticated user
jenkins whoami -o json
```

### List and inspect jobs

```bash
# List all root-level jobs
jenkins job list -o json

# List jobs in a specific folder
jenkins job list --folder my-team -o json

# List all jobs recursively across all folders
jenkins job list --recursive -o json

# Filter by status (SUCCESS, FAILURE, UNSTABLE, DISABLED, ABORTED, NOT_BUILT, RUNNING)
jenkins job list --recursive --status FAILURE -o json

# Get detailed info about a specific job
jenkins job get my-folder/deploy-pipeline -o json

# Get the raw config.xml for a job
jenkins job config my-folder/deploy-pipeline
```

### Trigger a build, wait, and follow logs

```bash
# Simple trigger (fire and forget)
jenkins job build my-folder/deploy-pipeline

# Trigger with parameters
jenkins job build my-folder/deploy-pipeline --param BRANCH=main --param ENV=staging

# Trigger and wait for completion
jenkins job build my-folder/deploy-pipeline --wait

# Trigger and stream console output in real time
jenkins job build my-folder/deploy-pipeline --follow

# Full workflow: trigger with params, wait, and stream output
jenkins job build my-folder/deploy-pipeline --param BRANCH=main --wait --follow

# Set a custom timeout (default is 30m)
jenkins job build my-folder/deploy-pipeline --wait --timeout 1h
```

### View build details and logs

```bash
# List builds for a job
jenkins build list my-folder/deploy-pipeline -o json

# Get details for a specific build
jenkins build get my-folder/deploy-pipeline 42 -o json

# View the full console log
jenkins build log my-folder/deploy-pipeline 42

# Stream the log of a running build in real time
jenkins build log my-folder/deploy-pipeline 42 --follow

# View pipeline stage breakdown
jenkins build stages my-folder/deploy-pipeline 42 -o json

# View test results
jenkins build test-report my-folder/deploy-pipeline 42 -o json

# List build artifacts
jenkins build artifacts my-folder/deploy-pipeline 42 -o json

# View build environment variables
jenkins build env my-folder/deploy-pipeline 42 -o json

# Stop a running build
jenkins build stop my-folder/deploy-pipeline 42

# Replay a pipeline build
jenkins build replay my-folder/deploy-pipeline 42

# Open a build in the browser
jenkins build open my-folder/deploy-pipeline 42
```

### Manage the build queue

```bash
# List items waiting in the build queue
jenkins queue list -o json

# Cancel a pending build by queue ID
jenkins queue cancel <queue-id>
```

### Pipeline validation and input handling

```bash
# Validate a declarative Jenkinsfile (scripted pipelines not supported)
jenkins pipeline validate --from-file Jenkinsfile

# List pending input actions for a pipeline build
jenkins pipeline input-list my-pipeline 42 -o json

# Submit (proceed with) a pending input
jenkins pipeline input-submit my-pipeline 42 <input-id>

# Submit with parameters
jenkins pipeline input-submit my-pipeline 42 deploy-approval --param APPROVE=yes --param ENV=prod

# Abort a pending input
jenkins pipeline input-abort my-pipeline 42 <input-id>
```

### Credential management

```bash
# List all system credentials (default store=system, domain=_ for global)
jenkins credential list -o json

# List credentials in a specific store and domain
jenkins credential list --store system --domain my-domain -o json

# Filter by credential type (case-insensitive substring match)
jenkins credential list --type "SSH" -o json

# Get details about a specific credential
jenkins credential get <credential-id> -o json
jenkins credential get <credential-id> --store system --domain _ -o json

# Create a credential from XML config
jenkins credential create --store system --domain _ --from-file credential.xml

# Update a credential
jenkins credential update <credential-id> --store system --domain _ --from-file credential.xml

# Delete a credential (requires --confirm)
jenkins credential delete <credential-id> --store system --domain _ --confirm
```

### Node/agent management

```bash
# List all nodes
jenkins node list -o json

# List only offline or online nodes
jenkins node list --offline -o json
jenkins node list --online -o json

# Get details about a specific node
jenkins node get my-agent -o json

# Create a new permanent agent node
jenkins node create my-agent --remote-fs /home/jenkins --executors 2

# Take a node offline with a reason
jenkins node disable my-agent --message "Maintenance window"

# Bring a node back online
jenkins node enable my-agent

# View node agent log
jenkins node log my-agent

# Delete a node (requires --confirm)
jenkins node delete my-agent --confirm
```

### Plugin management

```bash
# List installed plugins
jenkins plugin list -o json

# List only active/enabled plugins
jenkins plugin list --active -o json
jenkins plugin list --enabled -o json

# Get details about a specific plugin
jenkins plugin get <plugin-short-name> -o json

# Install a plugin by name
jenkins plugin install <plugin-short-name>

# Uninstall a plugin (requires --confirm)
jenkins plugin uninstall <plugin-short-name> --confirm

# Check for available plugin updates
jenkins plugin check-updates -o json
```

### View management

```bash
# List all views
jenkins view list -o json

# Get view details including its jobs
jenkins view get <view-name> -o json

# Create a new view
jenkins view create <view-name>

# Add a job to a view
jenkins view add-job <view-name> <job-path>

# Remove a job from a view
jenkins view remove-job <view-name> <job-path>

# Delete a view (requires --confirm)
jenkins view delete <view-name> --confirm
```

### User management

```bash
# List all known users
jenkins user list -o json

# Get details about a specific user
jenkins user get <user-id> -o json
```

### System administration

```bash
# Show Jenkins system info (version, mode, executors, etc.)
jenkins system info -o json

# Restart Jenkins (graceful -- waits for running builds)
jenkins system restart --safe --confirm

# Restart Jenkins immediately
jenkins system restart --confirm

# Enter quiet-down mode (no new builds start)
jenkins system quiet-down

# Cancel quiet-down mode
jenkins system cancel-quiet-down

# Execute a Groovy script on the Jenkins controller
jenkins system run-script --script 'println Jenkins.instance.numExecutors'

# Execute a Groovy script from a file
jenkins system run-script --from-file maintenance-script.groovy
```

### Job lifecycle management

```bash
# Create a new job from XML config
jenkins job create new-pipeline --folder my-folder --from-file config.xml

# Copy an existing job
jenkins job copy source-pipeline target-pipeline --folder my-folder

# Rename a job
jenkins job rename my-folder/old-name new-name

# Disable a job
jenkins job disable my-folder/deploy-pipeline

# Enable a disabled job
jenkins job enable my-folder/deploy-pipeline

# Update a job's XML config
jenkins job update my-folder/deploy-pipeline --from-file config.xml

# Wipe the workspace directory (requires --confirm)
jenkins job wipe-workspace my-folder/deploy-pipeline --confirm

# Delete a job permanently (requires --confirm)
jenkins job delete my-folder/deploy-pipeline --confirm
```

## Tips for Agents

- Always use `-o json` when you need to parse output programmatically.
- Job paths use `/` as separator for folders: `team/project/pipeline`.
- Use `jenkins job list --recursive -o json` to discover all job paths across all folders.
- For CI/CD workflows, the typical pattern is: `job build --wait --follow --param KEY=VALUE`.
- The `--follow` flag on `job build` streams console output in real time -- great for monitoring.
- The `--timeout` flag on `job build` defaults to 30 minutes; increase it for long-running builds.
- Build numbers are integers. Use `build list <job> -o json` to find recent build numbers.
- Credentials use `--store` (default: `system`) and `--domain` (default: `_` for global).
- Credential configs and job configs use Jenkins XML format, not JSON.
- `pipeline validate` only works with declarative pipelines, not scripted pipelines.
- `system run-script` executes Groovy with full controller access -- use with caution.
- The CLI supports multiple profiles via `--profile` flag. Profiles are created during `jenkins login`.

## Common CI/CD Agent Patterns

### Trigger build, wait for result, check status

```bash
# Trigger and wait
jenkins job build team/deploy-pipeline --param BRANCH=main --wait

# If you need to check the latest build result separately
jenkins build list team/deploy-pipeline --limit 1 -o json
jenkins build get team/deploy-pipeline <build-number> -o json
```

### Find failing jobs across the instance

```bash
jenkins job list --recursive --status FAILURE -o json
```

### Handle pipeline approval gates

```bash
# Check for pending inputs
jenkins pipeline input-list team/deploy-pipeline 42 -o json

# Approve the deployment
jenkins pipeline input-submit team/deploy-pipeline 42 deploy-approval --param APPROVE=yes
```

## Complete Command Reference

### Top-level commands

| Command | Description |
|---------|-------------|
| `jenkins login` | Interactively authenticate with a Jenkins server |
| `jenkins status` | Show Jenkins server status |
| `jenkins whoami` | Show current authenticated user |
| `jenkins version` | Print CLI version (plus the cached latest release, if known) |
| `jenkins update` | Check for and install CLI updates (`--check`, `-y/--yes`; macOS, Linux, Windows) |
| `jenkins commands resolve -- <args>` | Show the command, effect and flags arguments would run, offline |
| `jenkins report-bug --title <text>` | Report a CLI bug as a scrubbed GitHub issue (`-d`, `--dry-run`) |

### `jenkins job` (alias: `jobs`) -- Manage jobs

| Command | Description |
|---------|-------------|
| `jenkins job list` | List jobs (--folder, --recursive, --status) |
| `jenkins job get <path>` | Get detailed info about a job |
| `jenkins job create <name> --from-file <xml>` | Create a new job from XML config |
| `jenkins job update <path> --from-file <xml>` | Update a job's XML config |
| `jenkins job copy <source> <target>` | Copy an existing job |
| `jenkins job rename <old> <new>` | Rename a job |
| `jenkins job delete <path>` | Permanently delete a job |
| `jenkins job enable <path>` | Enable a disabled job |
| `jenkins job disable <path>` | Disable a job |
| `jenkins job config <path>` | Retrieve the raw config.xml |
| `jenkins job wipe-workspace <path>` | Wipe the workspace directory |
| `jenkins job build <path>` | Trigger a build (--param, --wait, --follow, --timeout) |

### `jenkins build` (alias: `builds`) -- Manage builds

| Command | Description |
|---------|-------------|
| `jenkins build list <path>` | List builds for a job (--status) |
| `jenkins build get <path> <number>` | Get detailed info about a build |
| `jenkins build log <path> <number>` | View console output (--follow) |
| `jenkins build stop <path> <number>` | Stop a running build |
| `jenkins build delete <path> <number>` | Delete a build record |
| `jenkins build artifacts <path> <number>` | List or download build artifacts |
| `jenkins build test-report <path> <number>` | View test results |
| `jenkins build env <path> <number>` | View injected environment variables |
| `jenkins build stages <path> <number>` | View pipeline stage breakdown |
| `jenkins build replay <path> <number>` | Replay a pipeline build |
| `jenkins build open <path> <number>` | Open a build in the browser |

### `jenkins queue` -- Manage the build queue

| Command | Description |
|---------|-------------|
| `jenkins queue list` | List items in the build queue |
| `jenkins queue cancel <queue-id>` | Cancel a pending build |

### `jenkins pipeline` -- Pipeline operations

| Command | Description |
|---------|-------------|
| `jenkins pipeline validate` | Validate a declarative Jenkinsfile (--from-file) |
| `jenkins pipeline input-list <path> <number>` | List pending input actions |
| `jenkins pipeline input-submit <path> <number> <id>` | Proceed with a pending input (--param) |
| `jenkins pipeline input-abort <path> <number> <id>` | Abort a pending input |

### `jenkins credential` (aliases: `credentials`, `cred`, `creds`) -- Manage credentials

| Command | Description |
|---------|-------------|
| `jenkins credential list` | List credentials (--store, --domain, --type) |
| `jenkins credential get <id>` | Get credential details (--store, --domain) |
| `jenkins credential create --from-file <xml>` | Create a credential (--store, --domain) |
| `jenkins credential update <id> --from-file <xml>` | Update a credential (--store, --domain) |
| `jenkins credential delete <id>` | Delete a credential (--store, --domain) |

### `jenkins node` (aliases: `nodes`, `agent`, `agents`) -- Manage nodes/agents

| Command | Description |
|---------|-------------|
| `jenkins node list` | List all nodes (--offline, --online) |
| `jenkins node get <name>` | Get node details |
| `jenkins node create <name> --remote-fs <dir>` | Create a permanent agent node |
| `jenkins node delete <name>` | Delete a node |
| `jenkins node enable <name>` | Bring a node online |
| `jenkins node disable <name>` | Take a node offline (--message) |
| `jenkins node log <name>` | View agent log |

### `jenkins plugin` (alias: `plugins`) -- Manage plugins

| Command | Description |
|---------|-------------|
| `jenkins plugin list` | List installed plugins (--active, --enabled) |
| `jenkins plugin get <name>` | Get plugin details |
| `jenkins plugin install <name>` | Install a plugin |
| `jenkins plugin uninstall <name>` | Uninstall a plugin |
| `jenkins plugin check-updates` | Check for plugin updates |

### `jenkins view` (alias: `views`) -- Manage views

| Command | Description |
|---------|-------------|
| `jenkins view list` | List all views |
| `jenkins view get <name>` | Get view details including jobs |
| `jenkins view create <name>` | Create a new view |
| `jenkins view delete <name>` | Delete a view |
| `jenkins view add-job <view> <job>` | Add a job to a view |
| `jenkins view remove-job <view> <job>` | Remove a job from a view |

### `jenkins user` (alias: `users`) -- Manage users

| Command | Description |
|---------|-------------|
| `jenkins user list` | List all known users |
| `jenkins user get <id>` | Get user details |

### `jenkins system` -- System administration

| Command | Description |
|---------|-------------|
| `jenkins system info` | Show server info (version, mode, executors) |
| `jenkins system restart` | Restart Jenkins (--safe for graceful) |
| `jenkins system quiet-down` | Enter quiet-down mode |
| `jenkins system cancel-quiet-down` | Exit quiet-down mode |
| `jenkins system run-script` | Execute a Groovy script (--script or --from-file) |

## Global Flags

| Flag | Description |
|------|-------------|
| `-o, --output <format>` | Output format: table (default), json, yaml |
| `--profile <name>` | Configuration profile to use |
| `-s, --server <url>` | Jenkins server URL override |
| `-u, --user <name>` | Jenkins username override |
| `-t, --token <token>` | Jenkins API token override |
| `-k, --insecure` | Skip TLS certificate verification |
| `--no-color` | Disable color output |
| `-v, --verbose` | Enable verbose output |
| `--read-only` | Block write operations (safety mode for agents) |
| `--no-input` | Disable all interactive prompts (for CI/agents) |
| `-q, --quiet` | Suppress informational output |

## Bug reports from agents

`jenkins report-bug` (`cmd/report.go`, `internal/report`) files scrubbed GitHub issues labeled
`agent-report` on piyush-gambhir/jenkins-cli. `Execute` (called from `main.go`) records every failed
command (masked, with its typed values such as job paths and names removed from the error via
`MaskArgsValues` and `Config.Values`) and panic for it. `NO_BUG_REPORTS` or `JENKINS_NO_BUG_REPORTS`
turns all of it off (`report.Disabled`). Reports are public, so scrubbing errs toward removing too
much. The title flag is `--title` only, because `-t` is the global `--token`. `internal/report` is
dependency-free and copied verbatim from linear-cli, which holds the reference copy: change it there
first and keep the copies in sync. `reportAllowedHosts` is only `github.com`: Jenkins is self-hosted, so every server
host is private. Triage with `gh issue list -R piyush-gambhir/jenkins-cli --label agent-report`.

## Maintainer note

When you change commands, flags or auth, update this file, `README.md`, `jenkins/SKILL.md`,
`docs/llms.txt` and `jenkins/references/commands.md` in the same change. CI runs
`cli-go/scripts/check-llms.sh`, which fails if a top-level command is missing from `docs/llms.txt`.
