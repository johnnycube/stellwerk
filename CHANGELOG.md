# Changelog

## [Unreleased]

### Fixed

- No more `ignored STELLWERK_WATCH: not a config key` at start. The variable worked all along, only the warning was wrong. The same goes for `STELLWERK_URL`, `STELLWERK_SOURCE`, `STELLWERK_TOKEN` and `STELLWERK_INIT_PASSWORD`, the variables of `stellwerk send` and `stellwerk init`.

## [0.1.4] - 2026-12-14

### Security

- The answer to a sender whose message could not be delivered names the configured target only: `delivery failed: push`. It used to contain the error, and with it the URL of a webhook, an ntfy topic, or what the target answered. The log and the audit log have the reason.
- Errors in the log, the audit log, the UI and the self ping no longer contain URLs, tokens, passwords, header values or the topics and paths of `ntfy` and `webhook` destinations, also when the target repeats them in its answer.
- `-print-config` also hides path, query and user info of URLs, the values under `headers` except for format headers such as `Accept` and `Content-Type`, and the `address` of `ntfy` and `webhook` destinations. It writes out YAML anchors, which could end in `unknown anchor`, and leaves out comments.
- `ntfy`, `webhook`, Matrix, cluster peers and `stellwerk send` follow a redirect only if it is a `307` or `308` to the same host name and not from `https` to `http`. Any other one is a failure. After a 301, 302 or 303 a message was lost and counted as delivered, and a 307 or 308 took it to another host together with its credentials. The self ping follows redirects as before, without telling the new host the address it came from.
- Helm chart: the web UI listens inside the pod only. `ui.expose: true` opens it on port 8081 of the pod and the Service, and needs `ui.password` in `secrets` or a statement in `ui.protectedBy`. `ui.enabled: false` turns it off also with a `config.ui.listen`. `deploy/kubernetes/stellwerk.yaml` listens inside the pod, too.
- stellwerk warns at start when the web UI listens beyond loopback without a password.
- Helm chart: an empty value in `secrets` is refused by name. It used to become an empty token or password.
- Lines the Matrix library logs no longer contain the path of a request, nor credentials in the `homeserver` URL.

### Fixed

- Helm chart: the default image is the one of the release. Chart 0.1.3 asked for the tag `v0.1.3`, which does not exist. The new value `image.digest` pins a digest, alone or next to `image.tag`.
- Helm chart: the default `config` is empty. Helm merged its example into every configuration, and stellwerk did not start without a Matrix account. An install without a `config` stops with a message.
- Helm chart: a key removed from `secrets` is removed from the Secret. It used to stay, and stellwerk did not start with the token of a source that was gone. The Secret is now called `<name>-secrets`, because the old one would keep such keys for good.
- `settings` and `accounts` of a target can be YAML aliases, and merge keys in both are combined. An alias for all settings passed `-check` and stopped stellwerk at start with `settings must be a mapping`.
- A new volume for `/data` belongs to the user stellwerk runs as, so the container starts with it.
- `deploy/docker-compose.yaml` starts as shipped, with the configuration in `deploy/config/stellwerk.yaml` and an ntfy topic as its destination.

### Upgrading

- **Redirects**: a 307 or 308 on the same host, such as from `http` to `https`, works as before. A 301, 302 or 303, or another host name, is now a failed delivery or a failed Matrix login. Look for `a redirect to` in the log and configure the final URL. A 301 does not show in `/readyz` or the self ping, see [Operations](docs/operations.md#reliability).
- **Scripts that read the text of a `502`** find the name of the target in it, not the reason.
- **Helm chart, `config`**: write down everything you use. If your values relied on the example, these parts are gone: the source `alertmanager`, the target `matrix`, the destination `alerts`, the route `everything` and the heartbeat `watchdog`. The heartbeat was part of every release that set no `heartbeats` of its own. `helm get values --all` shows what a release uses. Entries set to `null` to get rid of the example do no harm and can go. `helm upgrade --reuse-values` keeps the old defaults, use `--reset-then-reuse-values`.
- **Helm chart, `secrets`**: the Secret gets a new name, and Helm deletes the one called like the release. Adjust what refers to it by name, and add keys you put there by hand to `secrets`. Remove empty values, such as a `recovery_key` that is still to come, and put numbers in quotes. `existingSecret` is not affected, unless it names a Secret called `<name>-secrets`: the chart refuses that, give yours another name.
- **Helm chart, web UI**: if an Ingress, a Gateway or another pod reaches port 8081, set `ui.expose: true` and `ui.password` in `secrets`. A password in `config` or in `existingSecret` needs `ui.protectedBy` next to it. `kubectl port-forward` needs no change.
- **Helm chart, image**: a values file that sets `image.tag: 0.1.3` as a workaround can drop it. `0.1.3@sha256:...` in `image.tag` still works.
- **Compose**: `deploy/docker-compose.yaml` mounts `deploy/config/` in place of `deploy/stellwerk.yaml`. Move your file to `deploy/config/stellwerk.yaml`. The UI listens on `:8081` of the container without a setting of your own, so the file asks for `STELLWERK_UI__PASSWORD` in `.env` and does not start without it.
- **Volumes that belong to root and have files in them**: `docker run --rm -v <volume>:/data alpine:3 chown -R 65532:65532 /data`. An empty one is fixed by the new image.

## [0.1.3] - 2026-11-18

### Fixed

- On big screens the UI keeps a fixed content width instead of stretching the yard to the full window, so the whole graph fits on screen with its side panel next to it.

## [0.1.2] - 2026-11-18

### Added

- UI tabs for the yard, the payload tracer, the audit log and silences, each with its own URL, instead of one long page. Audit entries can be linked directly.
- A legend under every graph for its lines and markers: dotted for dropped or unmatched, dashed for heartbeat alarms, diamonds for rules with `continue`, filled markers for loud rules.
- Pages for every source, rule, heartbeat, destination and target with a graph of only their connections. Clicking a part of any graph shows its details in the side panel, the ↗ next to its name opens its page.
- The payload tracer draws the path of the traced payload in its own graph.

## [0.1.1] - 2026-11-17

### Added

- Template text helpers `firstLine`, `lines`, `trim`, `trunc`, `replace` and `regexFind`, for messages whose useful part sits inside a longer text, such as the release name on the first line of a cleanuparr notification.

### Changed

- Digests list identical messages once, with `×N` at the end of their first line, instead of repeating them.

## [0.1.0] - 2026-11-15

First release.

### Added

- Webhook ingest at `POST /in/{source}` with per-source tokens (Bearer, Basic auth password, `?token=` or a fixed `token_header`) and HMAC-SHA256 signatures with presets for GitHub, Gitea and Forgejo.
- Source kinds `alertmanager` (with optional `split_alerts`), `generic` (JSON or plain text) and `cloudevents` (structured, batch and binary mode).
- Ordered routing rules: source globs, status, labels and JSON fields as anchored regexes with `!` negation, optional expressions, `drop`, `continue`, several destinations per rule, `priority` (low, normal, high, urgent).
- Pluggable expression engines behind `domain.Engine` with a contract suite. CEL is built in and the default, `engine:` selects one globally or per route.
- Go templates rendered as Markdown, built-in templates per source kind.
- Targets `matrix` (end-to-end encrypted bots, cross-signing, one device per node), `email` (SMTP with STARTTLS or implicit TLS), `ntfy` and `webhook`, all with multiple accounts per target.
- Fallback destinations: when delivery finally fails, the destination's fallbacks get the message. Shown in the audit log as `delivered via fallback`.
- Durable spool (`delivery.spool`, SQLite): accepted deliveries survive restarts and crashes and are resumed on start.
- Heartbeats with alert and recovery messages.
- Delivery in `sync` or `async` mode with per-account queues, retries with backoff, dedupe window and a drained shutdown.
- Optional high availability with static peers, leader election, shared heartbeats and dedupe. `-tags noha` builds without it.
- Dataflow UI with live counters and a payload tracer.
- Configuration in three layers: YAML file and fragments, then `STELLWERK_*` environment variables (with `_FILE`), then secret files such as mounted Kubernetes Secrets. `-print-config` shows the merged result with secrets redacted.
- Audit log of every received message: payload, labels, each rule's verdict and every send attempt with its error. In the UI with filters and detail view, as JSON API, and optionally as a rotated JSON lines file or log lines.
- Prometheus metrics on their own listener.
- Rate limits per source with `429` and `Retry-After`.
- End-to-end test against a real Synapse, run in CI.
- JSON logging, `/healthz`, `/readyz`, Kubernetes manifests, Docker image.
- `ROADMAP.md` with the backlog towards high volume and critical use, and architecture decision records in `docs/adr`.
- Silences: mute by matchers for a time, from the UI, the API or the chat. Stored in the spool, shown in the audit log and the simulator, also for heartbeat alarms.
- Chat commands for Matrix accounts with `commands: true`: `!stellwerk mute`, `unmute`, `silences`, `status`, `canary`.
- Digests: `digest: 1h` on a route sends one summary per destination and window.
- Ping URLs for heartbeats with a `token`: `/ping/<name>` and `/ping/<name>/fail`, like healthchecks.io.
- Canary: a scheduled test message through the whole chain, optionally read back and decrypted by a second Matrix account.
- `self_ping`: stellwerk reports to an outside service that it is alive, or what keeps it from delivering.
- Matrix health checks: rooms the bot is not in, unencrypted rooms and a device without cross-signing are reported in the UI, metrics and the self ping.
- Smarter retries: permanent errors are not retried, `Retry-After` and Matrix rate limits are honoured, jitter, a circuit breaker per account, a note on late messages and an optional maximum age.
- Reload without restart: SIGHUP, the UI button or `-watch` for changed files. Changes that need a restart are refused whole.
- Send again from the audit log, all deliveries or only the failed ones.
- ntfy and Gotify compatible endpoints (`/ntfy`, `/gotify`) and source kinds, so apps that speak them work by changing the server URL.
- Rule tests in the config (`tests:`), run with `stellwerk -test`.
- `stellwerk init` sets up a Matrix bot, an encrypted room and a working config. `stellwerk send` posts from scripts.
- JSON Schema for the config (`stellwerk -schema`, `docs/stellwerk.schema.json`) for editor completion.
- Recipes for Alertmanager, Grafana, Uptime Kuma, the *arr apps, Proxmox, TrueNAS, Home Assistant, Watchtower, Diun, Git platforms and cron jobs.
- Releases with Linux binaries for amd64 and arm64, a cosign-signed image with SBOM and provenance, signed checksums, build provenance attestations for the binaries and the chart, and a Helm chart in ghcr.io.
- `make check` as the definition of green, run by CI and the pre-push hook: golangci-lint, tests with the race detector, with and without HA, a SIGKILL and restart test, a coverage floor, govulncheck, a license allowlist, gitleaks, schema and example config checks and fleetlint. Also in CI: fuzzing of decoders and parsers, CodeQL, Helm lint and schema validation, weekly mutation testing of the domain core, Renovate. Workflows are pinned to commit SHAs and checked with actionlint and zizmor.
- License: Apache 2.0.

### Fixed

- Audit entries created in the same millisecond by different parts (an event and a heartbeat alarm) could get the same ID.
