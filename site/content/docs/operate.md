---
title: Operate
seoTitle: Operate stellwerk – reload, back up, upgrade
description: Change the configuration without a restart, know which changes need one, back up the right files and upgrade to a new release.
weight: 210
---

## Reload the configuration

stellwerk can take over a changed configuration while it runs. Messages on their way finish with the old one. There are
three ways:

- `kill -HUP <pid>`, or `systemctl reload stellwerk` with the [unit from the install page](/docs/install#binary)
- the button **Reload config** in the [web UI](/docs/ui)
- `-watch 30s`, or `STELLWERK_WATCH=30s`: stellwerk looks at the files every 30 seconds and reloads when they changed. The
  [Helm chart](/docs/kubernetes) turns this on

| Section | |
|---|---|
| `sources`, `routes`, `templates`, `destinations`, `heartbeats`, `engine` | reloaded |
| `listen`, `node_id`, `targets`, `delivery`, `ha`, `ui`, `log`, `metrics`, `audit` | need a restart |
| `canary`, `self_ping` | need a restart, **and the reload does not say so** |

A new configuration is taken over completely or not at all. If it is invalid, or changes a section that needs a
restart, the old one stays in force:

```text
these sections changed and need a restart, nothing was reloaded: targets
```

### In a container

**Mount the directory of the configuration, not the file alone.** Most editors save by writing a new file and renaming
it. A container with a mounted file keeps the old one, and a reload reads that again. The
[Compose file](/docs/install#container) mounts a directory. With a single file, `docker restart stellwerk` finds the new
one.

Variables from the environment are those of the running process, so a reload does not see a changed `.env`. Neither does
`docker restart`: the variables belong to the container. `docker compose up -d` makes a new one, and with `docker run`
you remove the old one first. For systemd a restart is enough.

## Check a change first

```sh
stellwerk -config stellwerk.yaml -check          # keys, rules, expressions, templates
stellwerk -config stellwerk.yaml -test           # the rule tests
stellwerk -config stellwerk.yaml -print-config   # the merged result, secrets hidden
```

```text
config ok: 2 sources, 2 targets with 2 accounts, 3 destinations, 3 routes, 1 heartbeats, ha: false
```

None of them connects to anything, so they run in CI. They do not look into the `settings` of a target or the `options`
of a source. If a required setting is missing, stellwerk stops when it starts; a misspelled optional one is ignored, so
compare it with the [reference](/docs/reference#targets).

### What `-print-config` hides

The output has `<redacted>` in place of

- values whose key contains `password`, `token`, `secret`, `key` or `authorization`
- the values under `headers`, except for format headers such as `Accept` and `Content-Type`
- everything in a URL but its scheme and host
- the `address` of `ntfy` and `webhook` destinations, which works like a password

YAML aliases are written out, and comments are left out. Read the output before you pass it on all the same: mail
addresses, room IDs and user names stay, and a secret can hide in a rule or a template.

## Back up

| What | Why |
|---|---|
| the configuration and the secrets | above all `pickle_key` and `recovery_key` |
| the Matrix databases, `database` of each account | the keys of the bot. Useless without the `pickle_key` |
| the audit file, if you keep one | |

The spool needs no backup: it holds messages that have not been sent yet, and a restored one would send them again.

The databases are SQLite files that are in use. Stop stellwerk for the copy, take a snapshot of the volume, or let
SQLite make the copy:

```sh
sqlite3 /data/matrix-alerts-a.db ".backup '/backup/matrix-alerts-a.db'"
```

Never run two instances from copies of the same database. Both would use the same encryption session, and members of
the room could no longer decrypt some of the messages.

## Upgrade

Read the [changelog](https://github.com/johnnycube/stellwerk/blob/main/CHANGELOG.md), replace the binary or the image
tag and restart. Run `-check` with the new version first:

```sh
docker run --rm --user "$(id -u):$(id -g)" --env-file .env \
  -v "$PWD/stellwerk.yaml:/etc/stellwerk.yaml:ro,Z" \
  ghcr.io/johnnycube/stellwerk:{{< version >}} -config /etc/stellwerk.yaml -check
```

stellwerk is below version 1.0, so a minor release can change the configuration. An unknown key is an error, except in
`settings` and `options`, so read the changelog for those.

With Matrix, restart while the homeserver is reachable: stellwerk
[does not start without it](/docs/matrix#when-the-homeserver-is-down).

### From 0.1.3 or older

- **Redirects**: a `307` or `308` to the same host name works as before. Any other one is now a failed delivery or a
  failed Matrix login. Look for `a redirect to` in the log and enter the [final address](/docs/destinations#redirects). A
  wrong address [does not show](/docs/delivery#the-circuit-breaker) in `/readyz` or the self ping.
- **Scripts that read the text of a `502`** find the name of the target in it, not the reason.
- **Container volumes**: a new or empty volume for `/data` belongs to the user of the image. One with files of root in it
  needs [one command](/docs/install#container).
- **Web UI**: stellwerk warns at start when it listens beyond loopback without a password. Set `ui.password`.
- **Helm chart**: `config`, `secrets` and the web UI have changed, see
  [the list for the chart](/docs/kubernetes#upgrade-from-013).
- **`deploy/docker-compose.yaml`** mounts `deploy/config/` in place of `deploy/stellwerk.yaml`. Move your file to
  `deploy/config/stellwerk.yaml`, and set `STELLWERK_UI__PASSWORD` in `.env`.

## Logs

stellwerk logs to standard error, as text or with `log.format: json` as JSON. It does not log requests that were
delivered; `audit.log: true` adds a line for each. Messages of the Matrix library have a format of their own, also with
`json`.
