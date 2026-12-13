---
title: Uptime Kuma
seoTitle: Uptime Kuma to Matrix, end-to-end encrypted
description: Send Uptime Kuma notifications to an end-to-end encrypted Matrix room through stellwerk's ntfy endpoint, loud for down and quiet for up.
weight: 30
---

The Matrix notification of Uptime Kuma sends without encryption. Its ntfy notification works with stellwerk
as the server, and stellwerk encrypts. Tried with Uptime Kuma 1.23 and 2.

## In Uptime Kuma

**Settings, Notifications, Setup Notification**, type **ntfy**:

| Field | Value |
|---|---|
| Server URL | `https://stellwerk.example.org/ntfy` |
| ntfy Topic | `uptime`, the name of the source in stellwerk |
| Priority | any, 5 is the default. Version 2 has a second one for monitors that are down |
| Authentication Method | Access Token |
| Access Token | the token of the source |

**Test** sends a message. Turn on **Default enabled** and **Apply on all existing monitors** if every monitor should use
it.

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  uptime: { kind: ntfy, token: "${TOKEN_UPTIME}" }

routes:
  - name: uptime-down
    match: { source: uptime, labels: { tags: ".*red_circle.*" } }
    to: critical
    loud: true
  - name: uptime
    match: { source: uptime }
    to: misc

tests:
  - name: down is loud
    source: uptime
    body: |
      {"topic": "uptime", "title": "intranet Down [Uptime-Kuma]",
       "message": "timeout of 5000ms exceeded", "priority": 5, "tags": ["red_circle"],
       "actions": [{"action": "view", "label": "Open intranet", "url": "http://web:80/"}]}
    expect: { routes: [uptime-down], loud: true }
  - name: up is quiet
    source: uptime
    body: |
      {"topic": "uptime", "title": "intranet Up [Uptime-Kuma]",
       "message": "200 - OK", "priority": 4, "tags": ["green_circle"],
       "actions": [{"action": "view", "label": "Open intranet", "url": "http://web:80/"}]}
    expect: { routes: [uptime], to: [misc], loud: false }
```

Uptime Kuma marks a monitor that went down with the tag `red_circle` and one that came back with `green_circle`. The
tag is the safest thing to match: the priority depends on your setting, and the word "Down" is in the title and not in
the message.

```text
intranet Down [Uptime-Kuma]
timeout of 5000ms exceeded
```

## The other way round

A push monitor of Uptime Kuma 2 can watch stellwerk: [self ping](/docs/canary#with-uptime-kuma).
