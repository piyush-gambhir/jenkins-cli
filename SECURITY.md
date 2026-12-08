# Security policy

Report vulnerabilities privately through GitHub's "Report a vulnerability"
([Security tab](https://github.com/piyush-gambhir/jenkins-cli/security/advisories/new)) rather than a
public issue. You'll get a reply within a week.

## How the CLI handles credentials

- `jenkins login` saves the server URL, username and API token in
  `~/.config/jenkins-cli/config.yaml` (or `$XDG_CONFIG_HOME/jenkins-cli/config.yaml`), mode `0600` in a
  `0700` directory, written atomically under a file lock. The token prompt does not echo.
- Values passed with `--server`/`--user`/`--token` or `JENKINS_URL`/`JENKINS_USER`/`JENKINS_TOKEN` are
  used for that run only and are never written to the config file.
- Requests use HTTP basic auth with the API token; use an API token, not your password. There is no
  logout command: remove the profile from the config file and revoke the token in Jenkins
  (`<jenkins-url>/user/<username>/configure`).
- `--verbose` prints request lines and headers with `Authorization` and `Cookie` replaced by
  `[REDACTED]`.
- `--insecure` / `JENKINS_INSECURE` turns off TLS certificate verification; use it only for servers
  you trust on a network you trust.
- `jenkins update` verifies the SHA-256 checksum of the downloaded release.
- `jenkins report-bug` files public GitHub issues. It scrubs tokens, emails, URLs, hosts, IPs, ids,
  long numbers, names and quoted text, removes the values you passed (job paths, names) from error
  text, keeps only command words and flag names, and never includes your server, jobs or credentials.
  Turn it off with `NO_BUG_REPORTS=1` or `JENKINS_NO_BUG_REPORTS=1`.
