---
title: Destinations and fallbacks
seoTitle: Send alerts to mail, ntfy or a webhook
description: Set up mail, ntfy and webhook targets, name destinations in them, and let a second channel take over when the first one is down.
weight: 80
---

A **target** is a system that messages go out through: a mail server, an ntfy server, a homeserver. A **destination** is
a named place in it, and the name is what rules use:

```yaml
# stellwerk.yaml
targets:
  mail:
    type: email
    settings: { host: smtp.example.org, username: alerts@example.org, password: "${SMTP_PASSWORD}", from: "stellwerk <alerts@example.org>" }
  push:
    type: ntfy
    settings: { url: https://ntfy.sh }

destinations:
  inbox: { target: mail, address: me@example.org }
  phone: { target: push, address: choose-an-unguessable-topic, fallback: inbox }
```

| Type | `address` is |
|---|---|
| [`matrix`](/docs/matrix) | a room ID, `!abc:example.org` |
| `email` | one or several mail addresses, separated by commas |
| `ntfy` | a topic |
| `webhook` | a path that is appended to the target's `url`, or nothing |

There is no target for Slack, Discord, Telegram or Gotify. Automation tools such as n8n or Node-RED can pass on what a
`webhook` target sends them.

## Fallbacks

`fallback` names one or several destinations that get the message when this one finally fails. Choose a channel that
does not share the cause: a fallback in another room of the same homeserver helps against nothing.

```yaml
# stellwerk.yaml
destinations:
  alerts: { target: matrix, account: alerts, address: "!alerts:example.org", fallback: [phone, inbox] }
```

When the homeserver refuses connections, the phone gets this after five attempts, which take about 15 seconds:

```text
🔥 NodeFilesystemAlmostOutOfSpace FIRING · critical
- /srv on nas.example.org has 3 % left

↪ Fallback: could not deliver to `alerts`.
```

Every rule and heartbeat that sends to `alerts` has the fallback. All destinations in the list get the message, not only
the first that works. A fallback's own fallback is not used. The sender gets `200` if one of them took the message, and
the audit log shows the verdict `fallback`.

**A server that accepts the connection and then says nothing takes longer**, because every attempt waits for its
timeout first: about a minute for ntfy and webhooks, two for mail and a quarter of an hour for Matrix.
[How delivery works](/docs/delivery#attempts) has the numbers and how to shorten them.

After three failed messages in a row an account is skipped for a minute, and fallbacks get their messages at once. See
[the circuit breaker](/docs/delivery#the-circuit-breaker).

## Mail

| Setting | Default | |
|---|---|---|
| `host` | | required |
| `port` | `587`, with `tls: implicit` `465` | |
| `tls` | `starttls` | `implicit` for TLS from the start, `none` for a relay on the same machine |
| `username`, `password` | empty | without a user name there is no login |
| `from` | | required, such as `stellwerk <alerts@example.org>` |
| `subject_prefix` | `[stellwerk] ` | |
| `timeout` | `20s` | for the whole conversation with the server |
| `insecure_skip_verify` | `false` | accepts any certificate |

With `starttls`, a server that does not offer STARTTLS is an error; the password is never sent in plain text. The
subject is the first line of the message. The body is plain text, so Markdown stays visible:

```text
From: "stellwerk" <alerts@example.org>
To: <me@example.org>
Subject: [stellwerk] mail: Disk check
X-Stellwerk-Route: mail
X-Stellwerk-Source: mail
X-Priority: 1
Importance: high

**mail**: Disk check
sda: 3 reallocated sectors

--
sent by stellwerk on a
```

`X-Stellwerk-Route` and `X-Stellwerk-Source` are there for filters in your mailbox.

## ntfy

| Setting | Default | |
|---|---|---|
| `url` | `https://ntfy.sh` | your server. Enter the final address, see [redirects](#redirects) |
| `token` | empty | access token, or |
| `username`, `password` | empty | a login; not together with `token` |
| `tags` | empty | tags for every message |
| `timeout` | `10s` | |

If a message has several lines, the first becomes the title. The priorities `low`, `normal`, `high` and `urgent` become
2, 3, 4 and 5.

**An ntfy server takes about 4,000 bytes per message**, unless it is configured for more. It refuses a longer one for
good, so stellwerk does not try again and the fallback gets it. Cut long texts in the
[template](/docs/templates#helpers):

```yaml
# stellwerk.yaml
templates:
  report: |-
    **{{ get .Data "title" }}**
    {{ get .Data "message" | trunc 1000 }}
```

`trunc` counts characters, and one outside of ASCII takes two to four bytes.

Messages to ntfy are not end-to-end encrypted: the server reads them, and on ntfy.sh everybody who knows the topic does
as well. As a fallback on ntfy.sh, use an unguessable topic.

## Webhook

| Setting | Default | |
|---|---|---|
| `url` | | required. Enter the final address, see [redirects](#redirects) |
| `headers` | empty | a map, for example for a token |
| `timeout` | `10s` | |

stellwerk posts the rendered message as JSON. Every answer with a status below 300 counts as delivered:

```json
{
  "source": "alertmanager",
  "route": "critical",
  "markdown": "🔥 **DiskFull** FIRING · critical\n\n- /srv on nas.example.org has 1 % left",
  "loud": true,
  "account": "default",
  "node": "a",
  "time": "2026-12-12T23:53:03.942897963Z"
}
```

A `mentions` list is added when the rule has `mention`. The priority is not part of the body.

## Redirects

The address of a target has to be the final one. stellwerk follows a redirect only if the message and its credentials
get through unchanged: with status `307` or `308`, to the same host name, and not from `https` to `http`. A proxy that
answers `308` to send `http` to `https` on the same host is fine.

Any other redirect is a failed delivery. After a `301`, `302` or `303` the request would arrive without the message, and
another host would get the message and the token. The log and the [audit log](/docs/ui#audit-log) say where the redirect
leads:

```text
webhook answered 301 Moved Permanently, a redirect to https://hooks.example.org/<redacted> that is not followed: configure the final URL
```

ntfy and webhook targets give up at once after a `301` or `308` and try again after the others. The same redirects are
refused for Matrix, where stellwerk [does not start](/docs/troubleshooting#crypto-init--login), between the
[nodes of a cluster](/docs/high-availability) and by `stellwerk send`. The [self ping](/docs/canary#self-ping) has no
message to lose and follows redirects.

## Several accounts

One target can have several accounts, for example two Matrix bots, one that pages and one that chats. `settings` are
shared, and each account adds or replaces its own. Every account has its own login, its own queue and its own circuit
breaker, so a blocked one does not hold up the others.

```yaml
# stellwerk.yaml
targets:
  matrix:
    type: matrix
    settings: { homeserver: https://matrix.example.org }
    accounts:
      alerts: { user_id: "@stellwerk:example.org", password: "${ALERTS_PASSWORD}", pickle_key: "${ALERTS_KEY}" }
      media:  { user_id: "@mediabot:example.org",  password: "${MEDIA_PASSWORD}",  pickle_key: "${MEDIA_KEY}" }

destinations:
  alerts: { target: matrix, account: alerts, address: "!alerts:example.org" }
  media:  { target: matrix, account: media,  address: "!media:example.org" }
```

A target without `accounts` has one, named `default`. `account` can be left out when a target has only one.
