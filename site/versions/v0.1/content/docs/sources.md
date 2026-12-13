---
title: Sources
seoTitle: Sources – who may send webhooks to stellwerk
description: Let a sender in by token or HMAC signature, choose the kind that decodes its payload, and limit how much it may send.
weight: 40
---

A source is a system that sends to stellwerk. It has a name, a way to prove who it is and a **kind**, which says how its
payload is read. A sender posts to `/in/<name>`:

```yaml
# stellwerk.yaml
sources:
  alertmanager: { kind: alertmanager, token: "${TOKEN_ALERTMANAGER}" }
  backup:       { kind: generic, token: "${TOKEN_BACKUP}", rate_limit: 60/m }
  "*":          { kind: generic, token: "${TOKEN_DEFAULT}" }
```

`"*"` takes every name that is not listed, so `/in/garage-door` works without another line. The name in the address is
kept, and rules can match it. Without `"*"`, an unknown name gets `404`.

Names consist of letters, digits, `_`, `.` and `-`, at most 64 characters.

## Token

stellwerk looks for the token in three places, so that nearly every application has a field for it:

| Sender offers | Put the token |
|---|---|
| an HTTP header | `Authorization: Bearer <token>` |
| user name and password | as the password, the user name does not matter |
| only a URL | `?token=<token>` at its end |
| a header of its own, such as GitLab | in that header, named by `token_header` |

A token in the URL ends up in the logs of every proxy on the way. Use it for senders that offer nothing else, with a
token for that source alone. With `token_header` the other places no longer count.

## Signature

GitHub, Gitea and Forgejo sign the body with a shared secret. The secret itself never travels, so nothing in the URL or
the headers is worth stealing:

```yaml
# stellwerk.yaml
sources:
  github: { kind: generic, signature: { preset: github, secret: "${GITHUB_SECRET}" } }
  custom: { kind: generic, signature: { header: X-Signature, prefix: "sha256=", secret: "${CUSTOM_SECRET}" } }
```

Presets are `github`, `gitea` and `forgejo`. Any sender that puts a hex-encoded HMAC-SHA256 of the body into a header
works with `header` and `prefix`. With `token` and `signature` both set, both have to be right.

## Kinds

Every kind turns a request into an event with four parts that rules and templates use: `source`, `status`, `labels` and
the payload as `data`.

| Kind | Reads | Status | Labels |
|---|---|---|---|
| `alertmanager` | webhooks of Alertmanager (version 4) and Grafana | `firing` or `resolved` | the labels all alerts of the group share, the group's labels, `receiver` |
| `generic` | any JSON; anything else becomes `{"text": "…"}` | the field named in `status_field` | the query parameters, and fields named in `labels` |
| `cloudevents` | CloudEvents 1.0: structured, batch and binary | the field in `status_field`, else the extension `status` | `type`, `source`, `subject`, `time` and the extensions |
| `ntfy` | what applications send to an ntfy server | | `topic`, `priority` (1 to 5, 3 if missing), `tags` (comma separated) |
| `gotify` | what applications send to a Gotify server | | `priority`, as sent |

### Pick labels out of JSON

A generic source knows nothing about the payload until you tell it. `options` name the fields by path:

```yaml
# stellwerk.yaml
sources:
  sonarr:
    kind: generic
    token: "${TOKEN_SONARR}"
    options:
      status_field: eventType            # .status = "Download"
      labels: { series: series.title }   # .labels.series = "Example Series"
```

Rules can match fields of the payload without this, with [`fields`](/docs/routing#match). Labels are shorter to write,
show up in the audit log's search and can be [silenced](/docs/silences).

### One event per alert

Alertmanager sends a group of alerts as one webhook, and stellwerk makes one message of it. Labels that differ inside
the group, such as `instance`, are then no labels of the event. `options: { split_alerts: true }` makes one event per
alert, each with its own labels and its own way through the rules.

## Applications that know ntfy or Gotify

Many applications can notify an ntfy or a Gotify server and nothing else. stellwerk answers like both, so only the
server address changes:

| The application has | Server address | Source |
|---|---|---|
| ntfy | `https://stellwerk.example.org/ntfy`, with the source's name as topic | `kind: ntfy`, the token as access token or password |
| Gotify | `https://stellwerk.example.org/gotify`, with the source's token as app token | `kind: gotify` |

A Gotify application sends no name. stellwerk finds the source by its token, so every Gotify source needs its own.

## Rate limit

`rate_limit: 60/m` lets a source send 60 requests a minute; `/s` and `/h` work too. `burst` is how many may come at
once, and defaults to the same number. Over the limit the sender gets `429` with the seconds to wait:

```text
HTTP/1.1 429 Too Many Requests
Retry-After: 30

rate limit exceeded, retry later
```

The limit applies to each name by itself, also under `"*"`, and is checked after the token. Nobody without a token can
use it up.

## Size

A body can have up to 1 MiB; a larger one gets `413`. Messages are cut at 12,000 bytes, whatever the template makes of
the body.
