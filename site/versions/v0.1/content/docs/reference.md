---
title: Configuration reference
seoTitle: Configuration reference – every key of stellwerk.yaml
description: Every key of stellwerk.yaml with its default and its effect, from sources and routes to delivery, audit, canary and high availability.
weight: 170
---

All keys of the configuration, in the order of a typical file. `sources`, `targets` and `routes` are required. An
unknown key is an error, except inside `settings` of a target and `options` of a source: there it is ignored, so compare
these with the tables below. Durations are written `30s`, `5m`, `24h` or `1h30m`; there is no unit for days.

## Top level

| Key | Default | |
|---|---|---|
| `listen` | `:8080` | address for webhooks, pings and health checks |
| `node_id` | host name | name of this instance, in file names, logs and the cluster. Should stay the same |
| `engine` | `cel` | language of `expr`. `cel` is the only one |

## sources

A map of [sources](/docs/sources). The key is the name in `/in/<name>`; `"*"` takes every other name.

| Key | Default | |
|---|---|---|
| `kind` | | `alertmanager`, `generic`, `cloudevents`, `ntfy` or `gotify`, required |
| `token` | | a token or a signature is required |
| `token_header` | empty | take the token from this header only |
| `signature.preset` | | `github`, `gitea` or `forgejo` |
| `signature.header`, `signature.prefix` | from the preset | header with the signature, and the text before it |
| `signature.secret` | | shared secret for the HMAC-SHA256 |
| `rate_limit` | unlimited | `60/m`, also `/s` and `/h` |
| `burst` | the count of `rate_limit` | requests allowed at once |
| `options` | | depends on the kind |

| Kind | Option | Default | |
|---|---|---|---|
| `alertmanager` | `split_alerts` | `false` | one event per alert instead of one per group |
| `generic` | `status_field` | empty | path of the field that becomes the status |
| `generic` | `labels` | empty | map of label name to field path |
| `cloudevents` | `status_field` | the extension `status` | path of the field that becomes the status |

## targets

A map of systems messages go out through. See [destinations](/docs/destinations) and [Matrix](/docs/matrix) for the
settings in detail.

| Key | Default | |
|---|---|---|
| `type` | | `matrix`, `email`, `ntfy` or `webhook`, required |
| `settings` | | settings for all accounts |
| `accounts` | one, named `default` | map of account name to settings, merged over `settings` |

| Type | Settings |
|---|---|
| `matrix` | `homeserver`, `user_id`, `password`, `pickle_key`, `recovery_key`, `database`, `device_name`, `allowed_inviters`, `commands`, `command_users` |
| `email` | `host`, `port`, `tls`, `username`, `password`, `from`, `subject_prefix`, `timeout`, `insecure_skip_verify` |
| `ntfy` | `url`, `token`, `username`, `password`, `tags`, `timeout` |
| `webhook` | `url`, `headers`, `timeout` |

`homeserver` and `url` have to be final addresses: most [redirects](/docs/destinations#redirects) are a failure.

## destinations

A map of named places. [More about them](/docs/destinations).

| Key | Default | |
|---|---|---|
| `target` | | name of a target, required |
| `account` | the only one | required when the target has several |
| `address` | | room ID, mail addresses, topic or path |
| `fallback` | none | one destination or a list |

## routes

A list of [rules](/docs/routing), checked from top to bottom.

| Key | Default | |
|---|---|---|
| `name` | `route-1`, `route-2`, … | shown everywhere, has to be unique |
| `match.source` | any | glob for the source's name |
| `match.status` | any | regular expression, `!` in front reverses it |
| `match.labels`, `match.fields` | any | map of label or field path to regular expression |
| `expr` | empty | CEL expression that has to be true as well |
| `engine` | `engine` of the top level | |
| `to` | | one destination or a list; required without `drop` |
| `drop` | `false` | send nothing and stop |
| `continue` | `false` | go on with the next rules after sending |
| `template` | the one named like the source's kind | name of a template |
| `loud` | `false` | notify |
| `priority` | `high` if loud, else `normal` | `low`, `normal`, `high`, `urgent` |
| `mention` | empty | list of Matrix user IDs; makes the message loud |
| `digest` | off | collect for this long and send one summary |

## templates

A map of name to [template](/docs/templates). The names `alertmanager`, `generic`, `cloudevents`, `ntfy` and `gotify`
replace the built-in ones.

## heartbeats

A list of things that [have to report](/docs/heartbeats).

| Key | Default | |
|---|---|---|
| `name` | `heartbeat-1`, … | the name in `/ping/<name>` |
| `token` | empty | opens the ping URLs. A `token` or a `source` is required |
| `source` | empty | exact name of a source |
| `labels` | empty | labels the event has to have, compared literally |
| `timeout` | `10m` | longest silence |
| `to` | | one destination or a list, required |
| `mention` | empty | Matrix user IDs |

## delivery

[How delivery works](/docs/delivery) explains the behavior.

| Key | Default | |
|---|---|---|
| `mode` | `sync` | `sync` answers after the delivery, `async` once queued |
| `timeout` | `20s` | longest time a `sync` request waits |
| `queue_size` | `500` | messages per account; when it is full the sender gets `503` |
| `max_retries` | `5` | attempts in total, the first one included |
| `max_backoff` | `1m` | longest wait between two attempts |
| `dedupe_window` | off | drop the same body from the same source within this time |
| `spool` | off | SQLite file for accepted messages and silences. `{node}` is replaced |
| `late_after` | `10m` | a message older than this gets a note. `0s` turns it off |
| `max_age` | no limit | an older message is not sent |
| `breaker_failures` | `3` | failed messages in a row before an account is skipped. `-1` turns it off |
| `breaker_cooldown` | `1m` | how long it is skipped |
| `drain_timeout` | `25s` | time to finish the queue when stopped |

## canary

The [test message](/docs/canary) through the whole chain.

| Key | Default | |
|---|---|---|
| `to` | off | one destination or a list |
| `at` | empty | time of day, `"09:00"`, local time |
| `every` | `24h` | interval, used without `at` |
| `verify_with` | empty | Matrix account, `target/account`, that has to decrypt it |
| `timeout` | `2m` | |
| `alert` | the fallbacks of `to` | where a failure is reported |

## self_ping

Tells an [outside service](/docs/canary#self-ping) that stellwerk is alive.

| Key | Default | |
|---|---|---|
| `url` | off | called with `POST`, follows redirects |
| `fail_url` | `url` + `/fail` | called with the reason when stellwerk cannot deliver |
| `every` | `1m` | |

## ui

The [web UI](/docs/ui) has its own listener.

| Key | Default | |
|---|---|---|
| `listen` | `127.0.0.1:8081` | address of the web UI. `""` turns it off |
| `password` | none | asked for with any user name. Without one, stellwerk warns at start unless `listen` is a loopback address |

## metrics

The [series](/docs/metrics) stellwerk counts.

| Key | Default | |
|---|---|---|
| `listen` | off | address for Prometheus, at `/metrics` |

## audit

The [audit log](/docs/ui#audit-log).

| Key | Default | |
|---|---|---|
| `enabled` | `true` | |
| `size` | `1000` | entries kept in memory |
| `payload` | `true` | keep the request bodies |
| `payload_max` | `16384` | bytes kept per body |
| `file` | off | append finished entries as JSON lines |
| `file_max_mb` | `50` | above this the file is renamed to `<file>.1` |
| `log` | `false` | a log line per finished entry |

## log

| Key | Default | |
|---|---|---|
| `level` | `info` | `debug`, `info`, `warn` or `error` |
| `format` | `text` | or `json` |

## ha

[Several nodes](/docs/high-availability).

| Key | Default | |
|---|---|---|
| `enabled` | `false` | |
| `secret` | | shared by all nodes, required |
| `peers` | | list of all nodes with `id` and `url`, this one included; at least two |
| `interval` | `3s` | how often nodes talk to each other |

## tests

A list of [rule tests](/docs/test-rules) for `stellwerk -test`: `name`, `source`, `body`, `query`, `header` and
`expect` with `routes`, `to`, `dropped_by`, `unmatched`, `heartbeat`, `contains`, `loud` and `priority`.
