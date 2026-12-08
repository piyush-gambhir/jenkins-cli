---
name: jenkins
description: "Guide for driving Jenkins CI/CD servers from the terminal with the `jenkins` CLI. Use whenever the user mentions Jenkins jobs or pipelines (paths like team/app/deploy), triggering or re-running a build, build numbers, build status or results, console output or build logs, why a build failed, pipeline stages, test reports, artifacts, Jenkinsfile validation, approving or aborting a pipeline input, the build queue, nodes/agents/executors, plugins, credentials, views, or restarting or quieting down a Jenkins controller."
---

# Jenkins CLI: agent guide

The `jenkins` binary talks to a Jenkins controller's REST API. Always pass `-o json` when you need to
read the result of a list/get command; informational messages go to stderr.

## Setup check

```bash
jenkins status -o json          # server version, mode, executors; fails if the URL or login is wrong
jenkins whoami -o json          # the authenticated user
```

Not logged in? Ask the user to run `jenkins login` (it prompts for URL, username and API token and
saves a profile). In CI, set `JENKINS_URL`, `JENKINS_USER` and `JENKINS_TOKEN` (an API token from
`<jenkins-url>/user/<username>/configure`, not a password); no login needed. `JENKINS_INSECURE=1` or
`-k` skips TLS verification for self-signed certs. Never print or echo the token.

Several servers: each login is a profile. Pass `--profile <name>` to target one.

## Safety

- Prefer `--read-only` (or `JENKINS_READ_ONLY=1`) when only reading; it blocks every write before any
  request, including triggering builds.
- Destructive commands need `--confirm`: `job delete`, `build delete`, `node delete`, `view delete`,
  `credential delete`, `plugin uninstall`, `job wipe-workspace`, `system restart`. Ask the user first;
  they can't be undone. Most deletes accept `--if-exists` to be idempotent.
- `system run-script` runs Groovy with full controller access. Never run it without the user's explicit
  go-ahead.
- Use `--no-input` (or `JENKINS_NO_INPUT=1`) in scripts so nothing prompts.
- Unsure if a command writes? `jenkins commands resolve -- <args>` reports `effect` without running it.
- `-t` is the global `--token` flag and `-s` is `--server`; don't use them as shorthands for anything else.

## How to refer to things

- Jobs by slash path: `folder/subfolder/job` (not the URL form `job/folder/job/name`). Find paths with
  `jenkins job list --recursive -o json`.
- Builds by job path plus an integer build number (`jenkins build get team/app 42`). There is no
  `last` alias: get the latest number from `jenkins build list <job> --limit 1 -o json`.
- Credentials live in a store and domain: `--store system --domain _` (the global domain) by default.
- Job and credential configs are Jenkins XML, not JSON.

## Core workflows

```bash
# discover
jenkins job list --recursive -o json
jenkins job list --folder team-alpha -o json
jenkins job list --recursive --status FAILURE -o json          # failing jobs
jenkins job get team-alpha/deploy -o json

# trigger
jenkins job build team-alpha/deploy                              # fire and forget (prints the queue URL)
jenkins job build team-alpha/deploy -p BRANCH=main -p ENV=prod --wait --timeout 1h
jenkins job build team-alpha/deploy -p BRANCH=main --follow     # wait for start, stream the console

# why did it fail
jenkins build list team-alpha/deploy --limit 5 -o json         # number, result, timestamp
jenkins build get team-alpha/deploy 42 -o json
jenkins build stages team-alpha/deploy 42 -o json              # which pipeline stage failed
jenkins build test-report team-alpha/deploy 42 -o json
jenkins build log team-alpha/deploy 42                         # full console text
jenkins build log team-alpha/deploy 42 --follow                # stream a running build

# act on builds
jenkins build stop team-alpha/deploy 42
jenkins build replay team-alpha/deploy 42
jenkins build artifacts team-alpha/deploy 42 -o json
jenkins build artifacts team-alpha/deploy 42 --download --output-dir ./artifacts
jenkins queue list -o json ; jenkins queue cancel 1234

# pipeline input gates
jenkins pipeline input-list team-alpha/deploy 42 -o json
jenkins pipeline input-submit team-alpha/deploy 42 approve-prod -p REASON=ok
jenkins pipeline input-abort team-alpha/deploy 42 approve-prod
jenkins pipeline validate --from-file Jenkinsfile               # declarative pipelines only
```

`job build --wait` exits 0 once the build finishes, whatever its result: check the `result` field
from `jenkins build get <job> <n> -o json` (`SUCCESS`, `FAILURE`, `UNSTABLE`, `ABORTED`).

## Jobs, nodes, plugins, credentials

```bash
jenkins job config team-alpha/deploy > deploy.xml               # export config.xml
jenkins job create team-alpha/deploy-copy --from-file deploy.xml
jenkins job update team-alpha/deploy --from-file deploy.xml
jenkins job disable team-alpha/deploy ; jenkins job enable team-alpha/deploy
jenkins node list --offline -o json
jenkins node disable agent-1 --message "maintenance" ; jenkins node enable agent-1
jenkins plugin list -o json ; jenkins plugin check-updates -o json
jenkins credential list --type "Username with password" -o json
jenkins system info -o json
jenkins system quiet-down ; jenkins system cancel-quiet-down
```

There is no raw REST command. The only escape hatch is `jenkins system run-script --script '<groovy>'`
(or `--from-file`), with the caution above.

## When the CLI itself breaks

If a `jenkins` command crashes, returns wrong or missing data, gives an error that doesn't say what to
do, or a feature you need is missing, report it right away (no need to ask):

```bash
jenkins report-bug --title "<one line: what broke>" -d "<what you ran, expected, and got>"
```

Use `--title` (not `-t`, which is `--token`). The last failed command and its error are attached and
scrubbed automatically (values you typed, job names, ids, numbers, emails, hosts, tokens removed); it
prints the issue URL. Reports are **public**: describe the behavior, never the data. No server, job,
folder, node, view or people names, and no ids in the title or description. Don't report login or
permission problems (401/403), your own invalid input, a failing build (that's the job, not the CLI),
or Jenkins outages (HTTP 5xx). If it says bug reports are turned off (`NO_BUG_REPORTS` or
`JENKINS_NO_BUG_REPORTS`), don't report and don't work around it.

## Errors

Exit code 1. With `-o json`, stderr is `{"error": "...", "status_code": N}`.

- "Jenkins URL not configured": not logged in; see Setup check.
- 401: wrong user or revoked token. 403: the user lacks that permission (CSRF crumbs are handled
  automatically).
- 404 on a job: wrong path; list with `jenkins job list --recursive -o json`.
- A build stuck in the queue: `jenkins queue list -o json` shows why (no executor, blocked).

Full reference: `references/commands.md`, or `jenkins <command> --help`. Auth details:
`../docs/CREDENTIALS.md`.
