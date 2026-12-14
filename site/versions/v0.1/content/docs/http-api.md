---
title: HTTP API
seoTitle: HTTP API – webhooks, ping URLs and audit log
description: Every HTTP endpoint of stellwerk with its status codes, from the webhook address and ping URLs to the audit log, silences and reload.
weight: 190
---

stellwerk has three listeners: one for senders (`listen`, port 8080), one for the web UI and its API (`ui.listen`, port
8081) and one for [metrics](/docs/metrics) (`metrics.listen`, off).

## For senders

| Request | |
|---|---|
| `POST /in/{source}` | a webhook for a [source](/docs/sources) |
| `GET`, `POST`, `HEAD /ping/{name}` | a [heartbeat](/docs/heartbeats) reports |
| `GET`, `POST`, `HEAD /ping/{name}/fail` | it reports a failure, with the body as detail |
| `POST`, `PUT /ntfy/{topic}`, `POST /ntfy` | publish like to an ntfy server |
| `GET`, `POST`, `PUT /ntfy/{topic}/publish`, `/send`, `/trigger` | the same, with the message in the query |
| `POST /gotify/message` | publish like to a Gotify server |
| `GET /healthz` | `200` while the process runs |
| `GET /readyz` | `200` when all accounts are logged in, else `503`, also while stopping |

### Status codes

| Code | Meaning |
|---|---|
| `200` | delivered, also through a fallback, or collected for a digest |
| `202` | queued, with `delivery.mode: async` |
| `204` | nothing to send: dropped, unmatched, muted, duplicate or heartbeat |
| `400` | the kind cannot read the body, or the name of the source is invalid |
| `401` | wrong token or signature |
| `404` | unknown source and no `"*"`; unknown heartbeat or wrong token |
| `413` | body above 1 MiB |
| `429` | over the rate limit, with `Retry-After` |
| `500` | a template failed |
| `502` | not delivered. The body names the targets: `delivery failed: matrix, push` |
| `503` | queue full, spool not writable, or not ready |
| `504` | not delivered within `delivery.timeout`; still in the queue |

The ntfy and Gotify addresses answer in the JSON of these servers.

The body of a `502` has the configured names of the targets that failed. The reason is in the
[audit log](/docs/ui#audit-log). [Security](/docs/security#who-can-send) says what the token of a source allows.

## For the web UI

These are on the listener of the [web UI](/docs/ui). With `ui.password` they need Basic authentication. The requests
marked with * change something and need a header `X-Stellwerk-Action` with any value, so that no foreign web page can
trigger them from your browser; without it the answer is `403`.

| Request | |
|---|---|
| `GET /api/audit` | entries, newest first. Filters: `source`, `verdict`, `q` for text, `limit` |
| `GET /api/audit/{id}` | one entry with body, rules and attempts |
| `POST /api/audit/{id}/resend` * | send it again, with `?failed=true` only what failed |
| `POST /api/simulate` | `{"source", "body", "query"}`: what the rules would do |
| `GET /api/silences` | active silences |
| `POST /api/silences` * | `{"matchers", "for", "comment"}`: [mute](/docs/silences) |
| `DELETE /api/silences/{id}` * | end a silence |
| `POST /api/reload` * | [reload](/docs/operate#reload-the-configuration); `422` with the reason if it is refused |
| `POST /api/canary` * | send the [canary](/docs/canary) and wait for the result |
| `GET /api/flows` | the configuration and counters the UI draws |

This API belongs to the UI and can change with any release.

## Between nodes

With [high availability](/docs/high-availability), `/cluster/` on the listener for senders is how nodes talk to each
other, with `ha.secret` as bearer token. Without it the address does not exist.
