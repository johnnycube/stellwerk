---
title: Canary and self ping
seoTitle: Monitor the alerting path itself
description: Send a daily test message through the whole chain, let a second Matrix account decrypt it, and tell an outside service that stellwerk is alive.
weight: 110
---

A broken alerting path is silent, and silence looks like good news. Two settings close that gap. The canary proves that
a message arrives. The self ping lets somebody else notice when stellwerk is gone.

## Canary

```yaml
# stellwerk.yaml
canary:
  to: alerts
  at: "09:00"
  verify_with: matrix/media
```

Once a day stellwerk sends a quiet message through the same queue and the same encryption as an alert:

```text
🐤 Canary `canary-f71d467f`: stellwerk checks that messages get here.
```

If it cannot be delivered, the destination's fallbacks get it, marked as a failure and loud. `alert` names other
destinations for this. Without either there is nowhere to report to, and only the log, the web UI and the metric
`stellwerk_canary_ok` show it.

### Read it back

A server that accepts a message has not shown it to anyone. `verify_with` names a second Matrix account of stellwerk,
as `target/account`, that has to receive the message and decrypt it within `timeout`. That finds broken encryption, a
bot that was removed from the room and a homeserver that has stopped passing messages on. Invite the second account to
the room first. For mail, ntfy and webhooks there is no way to read back, and the canary proves that the server
accepted the message.

| Key | Default | |
|---|---|---|
| `to` | | one or several destinations; empty turns the canary off |
| `at` | | time of day, `"09:00"`, in the time zone of the process. In a container that is UTC unless `TZ` is set |
| `every` | `24h` | an interval, used without `at` |
| `verify_with` | empty | the account that reads back, Matrix only |
| `timeout` | `2m` | how long the message may take |
| `alert` | the fallbacks of `to` | where a failure is reported |

Prefer `at`. An interval starts anew with every restart, so on a machine that restarts daily the canary never runs.

Send one now with the button in the [web UI](/docs/ui) or with `!stellwerk canary`.

## Self ping

stellwerk cannot report its own death. `self_ping` calls an address of an outside service every minute, and that service
raises the alarm when the calls stop:

```yaml
# stellwerk.yaml
self_ping:
  url: https://hc-ping.com/00000000-0000-0000-0000-000000000000
```

When stellwerk runs but cannot deliver, because an account is not logged in, is being skipped or is missing from a room,
it calls `fail_url` with the reason as the body. The default is `url` with `/fail` at the end, which is what
[healthchecks.io](https://healthchecks.io) uses.

| Key | Default | |
|---|---|---|
| `url` | | has to start with `http://` or `https://`; empty turns it off. It works like a password, so the log never shows it |
| `fail_url` | `url` + `/fail` | |
| `every` | `1m` | |

Run the outside service on another machine, at best in another network.

### With Uptime Kuma

A push monitor of Uptime Kuma 2 works. It takes the state from the query, so set both addresses:

```yaml
# stellwerk.yaml
self_ping:
  url: "https://kuma.example.org/api/push/abcdefgh?status=up&msg=OK"
  fail_url: "https://kuma.example.org/api/push/abcdefgh?status=down&msg=cannot+deliver"
```

Uptime Kuma 1 accepts only `GET` at this address, and stellwerk sends `POST`. The log then says `self ping answered`
with `404 Not Found`.

## Changes need a restart

A [reload](/docs/operate#reload-the-configuration) neither applies nor reports changes in `canary` and `self_ping`.
Restart stellwerk after you change them.
