---
title: Silences and chat commands
seoTitle: Mute alerts from the chat, the web UI or the API
description: Mute alerts for planned work from a Matrix room, the web UI or the API, for a limited time, and see in the audit log what was held back.
weight: 120
---

A silence holds back matching messages for a while. Use it for planned work, or for the alert you already know about.
Everything it catches is still in the [audit log](/docs/ui#audit-log), with who muted it and why.

## In the chat

Turn the commands on for one Matrix account per room:

```yaml
# stellwerk.yaml
targets:
  matrix:
    type: matrix
    settings:
      homeserver: https://matrix.example.org
      allowed_inviters: ["@me:example.org"]
    accounts:
      alerts: { user_id: "@stellwerk:example.org", password: "${PW}", pickle_key: "${KEY}", commands: true }
```

Then write into the room:

```text
!stellwerk mute 2h source=alertmanager severity=warning -- cluster upgrade
```

```text
🔕 Muted `source=alertmanager severity=warning` until Sun 02:37 CET (`s-b0e1bbd0`). End it with `!stellwerk unmute s-b0e1bbd0`.
```

| Command | |
|---|---|
| `!stellwerk mute 2h source=… severity=… -- why` | mute what matches all conditions |
| `!stellwerk unmute <id>` | end a silence |
| `!stellwerk silences` | what is muted |
| `!stellwerk status` | heartbeats, silences and the last canary |
| `!stellwerk canary` | send the [canary](/docs/canary) now |
| `!stellwerk help` | this list |

`!sw` is the short form. `silence` and `unsilence` work like `mute` and `unmute`. Only `command_users` may use them, by
default the `allowed_inviters`. Everyone else gets no answer.

## Conditions

`source=`, `status=` and any label name, each with a value like in a [rule](/docs/routing#match): a regular expression
for the whole value, `!` in front to reverse it. At least one is required.

`heartbeat=<name>` mutes the alert of a [heartbeat](/docs/heartbeats). If it goes missing during that time, there is no
alert afterwards either, see [how to pause one](/docs/heartbeats#pause-one).

Durations are written `30m`, `2h` or `3d`, up to 30 days. There is no silence without an end.

## In the web UI and by HTTP

The tab **Silences** of the [web UI](/docs/ui) lists, adds and ends them. The same over HTTP, on the listener of the UI:

```sh
curl -X POST -H 'X-Stellwerk-Action: 1' http://127.0.0.1:8081/api/silences \
  -d '{"matchers": "source=backup", "for": "2h", "comment": "upgrade"}'
```

```json
{"id":"s-14e6deb9","match":{"source":"backup"},"starts":"2026-12-13T00:49:44.972449867+01:00","ends":"2026-12-13T02:49:44.972449867+01:00","createdBy":"ui","comment":"upgrade"}
```

## What the sender sees

A muted request gets `204`, like a dropped one, so Alertmanager does not send it again. It does repeat the alert after
its `repeat_interval` if it still fires, and that one arrives once the silence has ended.

Silences are stored in the [spool](/docs/delivery#the-spool) and survive a restart. Without a spool they are gone with
it. In a [cluster](/docs/high-availability), mute from the chat: every node reads the room, but the web UI reaches only
the node you opened.
