---
title: Command line
seoTitle: Command line – flags, send and init
description: All flags of the stellwerk binary, sending messages from scripts with stellwerk send, and creating a Matrix setup with stellwerk init.
weight: 180
---

Without a subcommand, `stellwerk` runs the server until it gets `SIGTERM` or `SIGINT`. `SIGHUP` reloads the
configuration.

## stellwerk

| Flag | Variable | |
|---|---|---|
| `-config FILE` | `STELLWERK_CONFIG` | configuration file, default `stellwerk.yaml` |
| `-config-dir DIR,…` | `STELLWERK_CONFIG_DIR` | [directories](/docs/configuration#files) with more YAML and secret files |
| `-watch 30s` | `STELLWERK_WATCH` | look for changed files this often and reload; off by default |
| `-debug` | | log level `debug` |
| `-check` | | check the configuration and exit |
| `-test` | | run the [rule tests](/docs/test-rules) and exit, with 1 if one fails |
| `-print-config` | | print the merged configuration with [secrets hidden](/docs/operate#what--print-config-hides) and exit |
| `-schema` | | print the JSON schema of the configuration and exit |
| `-bootstrap-cross-signing TARGET/ACCOUNT` | | create the identity of a [Matrix](/docs/matrix#set-it-up-by-hand) bot, print its recovery key and exit |
| `-version` | | print the version and exit |

A flag wins over its variable.

## stellwerk send

Sends a message from a script to a running stellwerk:

```sh
export STELLWERK_URL=https://stellwerk.example.org STELLWERK_SOURCE=scripts STELLWERK_TOKEN=…
stellwerk send -title "Backup done" "42 GB"
smartctl -a /dev/sda | stellwerk send -title "SMART report" -
```

```text
delivered
```

`-` reads the message from standard input. It posts `title`, `message` and `status` as JSON to `/in/<source>`, so the
source has to be of `kind: generic`.

| Flag | Variable | |
|---|---|---|
| `-url` | `STELLWERK_URL` | default `http://127.0.0.1:8080` |
| `-source` | `STELLWERK_SOURCE` | name of the source, required |
| `-token` | `STELLWERK_TOKEN` | its token. Use the variable: other users of the machine can see flags |
| `-title` | | |
| `-status` | | matched by rules if the source has `options: { status_field: status }` |
| `-label key=value` | | a label for the rules, can be repeated |
| `-timeout` | | default `30s` |

The exit code is 0 when stellwerk took the message, also when no rule sends it. That case prints:

```text
nothing to do: no rule sends it, or it was dropped or silenced
```

With an error the exit code is 1, and the message has the answer of stellwerk:

```text
level=ERROR msg=fatal err="send: stellwerk answered 502 Bad Gateway: delivery failed: phone"
```

`-url` is the final address of stellwerk. A [redirect](/docs/destinations#redirects) to another host, or with a status
other than `307` or `308`, is an error too.

## stellwerk init

Creates a [Matrix](/docs/matrix#let-init-do-it) setup: logs the bot in, creates its identity and an encrypted room,
and writes `stellwerk.yaml` and `stellwerk.env`.

| Flag | Default | |
|---|---|---|
| `-homeserver` | | address of the homeserver, required |
| `-user` | | the bot's existing account, required |
| `-invite` | | who gets the alerts, separated by commas, required |
| `-room-name` | `stellwerk` | |
| `-dir` | `.` | where to write the files |
| `-force` | `false` | overwrite files that exist |

The password comes from `STELLWERK_INIT_PASSWORD` or a prompt.
