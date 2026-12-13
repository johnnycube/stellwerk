---
title: Routing rules
seoTitle: Routing rules for alerts and webhooks
description: Match events by source, status, labels, JSON fields or a CEL expression, send, drop or collect them, and set how loud they are.
weight: 50
---

`routes` is a list of rules. stellwerk checks an event against them from top to bottom, and the first one that matches
decides what happens:

```yaml
# stellwerk.yaml
routes:
  - name: critical                       # wakes somebody up
    match: { source: alertmanager, status: firing, labels: { severity: "critical|page" } }
    to: [alerts, pager]
    loud: true

  - name: arr-tests                      # nobody needs these
    match: { source: "*arr", status: Test }
    drop: true

  - name: downloads                      # once per hour is enough
    match: { source: "*arr" }
    to: media
    digest: 1h

  - name: everything-else
    to: misc
```

Put the specific rules first and end with one that has no `match`, so that nothing is lost. An event that no rule
matches is not sent. It is in the [audit log](/docs/ui#audit-log) as `unmatched`, and the sender gets `204`.

## Match

Everything inside `match` has to hold:

| Key | Compares | Pattern |
|---|---|---|
| `source` | the name of the sender | a glob: `sonarr`, `*arr`, `*` |
| `status` | the status the [kind](/docs/sources#kinds) found | a regular expression |
| `labels` | labels of the event | a regular expression per label |
| `fields` | fields of the payload, by path: `release.tag_name`, `alerts.0.status` | a regular expression per field |

A regular expression has to match the whole value: `warn` does not match `warning`, `warn.*` does. `!` in front
reverses it: `severity: "!info"`. A label or field that is missing matches only a reversed pattern, so `"!info"` takes
events without a severity as well, and `".+"` asks for any value.

Rules know nothing about the time of day. To keep a warning from waking anyone at night, do not make it `loud`, and let
the phone's quiet hours or the notification settings of the room do the rest.

## Expressions

For a comparison that `match` cannot express, add `expr` in [CEL](https://cel.dev). Both have to hold:

```yaml
# stellwerk.yaml
routes:
  - name: many-alerts
    match: { source: alertmanager }
    expr: 'size(data.alerts) >= 3'
    to: alerts

  - name: proxmox-errors
    match: { source: proxmox }
    expr: 'int(labels.priority) >= 8'
    to: alerts
```

An expression sees `source` and `status` as strings, `labels` as a map of strings and `data` as the payload. Whole
numbers in the payload are integers; labels are always text, so a comparison needs `int(labels.priority) >= 8`.

**A missing field makes the expression fail, and a failed expression is no match.** The audit log shows the error. Ask
for optional fields with `data.?field.orValue(…)` or `has(data.field)`. Types and syntax are checked when the
configuration is loaded.

## What a rule does

| Key | Effect |
|---|---|
| `to` | one or several [destinations](/docs/destinations) |
| `drop: true` | ends here, nothing is sent |
| `continue: true` | send, then go on with the rules below |
| `template` | the [template](/docs/templates) for the message; without it, the built-in one for the source's kind |
| `digest` | collect for this long, then send one summary |
| `loud`, `priority`, `mention` | how much noise it makes |

With `continue` an event can reach the same destination through two rules. It gets both messages.

## Loud, priority, mention

`loud: true` says that a person should notice now. What that means depends on the target:

| | Quiet | `loud: true` |
|---|---|---|
| Matrix | `m.notice`, which clients do not notify about | `m.text`, a normal message |
| ntfy | priority 3 | priority 4 |
| Mail | a normal mail | marked as important |

`priority` can be `low`, `normal`, `high` or `urgent`. Without it, a loud message is `high` and any other `normal`.
ntfy maps the four to its priorities 2 to 5, mail marks `high` and `urgent` as important, and Matrix has no priorities.

`mention` takes Matrix user IDs and makes a message loud by itself: `mention: ["@me:example.org"]`.

## Digests

`digest: 1h` holds back the messages of a rule and sends one per destination when the hour is over. It starts with the
first message. Identical messages are counted:

```text
📬 Digest: 2 messages from images in the last 10.652s
---
🐳 docker.io/diun/testnotif:latest is new on diun.example.org ×2
```

Open digests are kept in memory. A regular stop sends them early, **a crash loses them**. Use them for downloads and
image updates, and not for alerts. A summary that gets too long ends with the number of messages that did not fit; all
of them are in the audit log.

## The same event twice

`delivery.dedupe_window: 2m` drops a request whose source and body are the same as one that was delivered within the
last two minutes. It is off by default. It helps with senders that repeat a request after a timeout, or when two
Alertmanagers send the same group.
