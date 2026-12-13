---
title: How delivery works
seoTitle: How delivery works – retries and circuit breaker
description: What stellwerk does when a target is down, what the sender is told, which messages survive a crash, and what can arrive twice or late.
weight: 150
---

Every account of a target has its own queue and sends one message after the other. What happens when a message does not
go through is the same for all targets.

## What the sender is told

With `delivery.mode: sync`, the default, stellwerk answers when the message is delivered or given up. A sender that
repeats failed requests, as Alertmanager does, then covers the case that stellwerk cannot help itself:

| Answer | Meaning |
|---|---|
| `200` | delivered, possibly through a fallback, or collected for a digest |
| `204` | nothing to send: dropped, unmatched, muted, a duplicate or a heartbeat |
| `502` | given up. The body names the targets that failed, `delivery failed: push`, and not the reason |
| `503` | the queue is full or the spool cannot be written |
| `504` | not finished within `delivery.timeout`, 20 seconds |

The reason for a `502` is in the log and the [audit log](/docs/ui#audit-log). The sender does not learn it, since the
answer of a target can tell where the messages go.

After a `504` the message stays in the queue and is still sent. If the sender repeats the request, it can arrive twice;
`delivery.dedupe_window` catches that only once the first one is delivered.

With `mode: async` the answer is `202` as soon as the message is queued, and with a spool that means it is on disk. Use
it for senders that cannot wait, or that give up after the first error.

## Attempts

A failed attempt is repeated up to five attempts in total (`max_retries`). The waits between them are about 1, 2, 4 and
8 seconds, each 20 percent longer or shorter by chance. `max_backoff` is the longest wait, which matters when you allow
more attempts.

How long it takes until a message is given up depends on how the target fails. A refused connection fails at once, so
only the waits count, about 15 seconds. A server that does not answer uses up the timeout in every attempt as well:

| Target | Timeout | Given up after |
|---|---|---|
| ntfy, webhook | 10 s | about 1 min |
| mail | 20 s | about 2 min |
| Matrix | 180 s, fixed | about 15 min |

Only then the [fallback](/docs/destinations#fallbacks) gets the message. To get there earlier, lower `max_retries`, and
`timeout` in the settings of an ntfy, webhook or mail target. With `max_retries: 2`, a silent homeserver costs six
minutes.

- When the server says how long to wait, with `Retry-After` or Matrix's rate limit, stellwerk waits that long, up to 10
  minutes.
- Errors that no repetition can fix are given up at once: most `4xx` answers such as `403` and `404`, a permanent
  [redirect](/docs/destinations#redirects) that is not followed, or a `5xx` reply of a mail server.

While a message waits for its next attempt, the messages behind it in the same account wait as well. Other accounts go
on.

## The circuit breaker

After three messages in a row were given up (`breaker_failures`), the account is skipped for a minute
(`breaker_cooldown`). During that time its messages fail at once, with `endpoint keeps failing, skipped for now`, and go
to the fallback without the wait. After the minute the next message tries the account again.

A message that the server refuses for good does not count, since the server works. **So a wrong address or token
does not show in the health of stellwerk**: `/readyz`, the self ping and `stellwerk_endpoint_breaker_open` stay fine
while every message there fails. Alert on
[`stellwerk_deliveries_total{result="error"}`](/docs/metrics#alerting-rules), give the destination a fallback, or let
the [canary](/docs/canary) test it.

**A Matrix room that does not exist, or that the bot is not in, does count.** stellwerk cannot tell it from a room the bot
is about to join, so it tries five times, and three messages to such a room hold up all rooms of that account for a
minute. Remove destinations you no longer use; the [log and the web UI](/docs/matrix#is-it-working) name rooms that do
not work.

## The spool

```yaml
# stellwerk.yaml
delivery:
  spool: /data/spool-{node}.db
```

The spool is a SQLite file with every accepted message until it is sent or given up. After a crash or a restart
stellwerk sends what is left first. Without it, messages are held in memory only. It is off by default because
stellwerk cannot know where it may write; **set it wherever a message matters**.

It stores [silences](/docs/silences) as well. It does not store open [digests](/docs/routing#digests), which are lost
in a crash, and the time of the last [heartbeat](/docs/heartbeats).

When the disk is full, stellwerk answers `503` instead of accepting a message it could lose.

A message can be sent twice if stellwerk is killed between sending it and noting that down. It is not lost.

## Late messages

A message that goes out more than 10 minutes after it came in (`late_after`) says so at its end:

```text
⏱ Late: this was received … ago.
```

After a long outage, old alerts may be worth nothing. `max_age: 24h` drops messages older than that. There is no such
limit by default.

## Stopping

On `SIGTERM` stellwerk takes no new requests, sends open digests and finishes its queue for up to 25 seconds
(`drain_timeout`). What is left stays in the spool. Give the service manager more time than that before it kills the
process.

All settings are in the [reference](/docs/reference#delivery).
