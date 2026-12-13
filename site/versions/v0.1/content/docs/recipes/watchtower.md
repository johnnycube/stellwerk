---
title: Watchtower
seoTitle: Watchtower notifications to Matrix
description: Send Watchtower container updates to a Matrix room through the generic webhook of shoutrrr, and collect them into one message every six hours.
weight: 80
---

Watchtower sends through shoutrrr, and its generic service can post to stellwerk. The address format is tried with
shoutrrr; the Watchtower project itself is
[archived](https://github.com/containrrr/watchtower) since December 2025 and gets no more updates. For a new setup look
at [Diun](/docs/recipes/diun), which tells you about new images and leaves the update to you.

## In Watchtower

```yaml
# compose.yaml
services:
  watchtower:
    image: containrrr/watchtower
    volumes: ["/var/run/docker.sock:/var/run/docker.sock"]
    environment:
      WATCHTOWER_NOTIFICATIONS: shoutrrr
      WATCHTOWER_NOTIFICATION_URL: "generic+https://stellwerk.example.org/in/watchtower?@authorization=Bearer+<token>"
```

`@authorization` becomes a header of the request, so the token is not part of the address stellwerk sees. shoutrrr's
ntfy service does not work here, because it cannot use an address with a path such as `/ntfy`.

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  watchtower: { kind: generic, token: "${TOKEN_WATCHTOWER}" }

routes:
  - { name: updates, match: { source: watchtower }, to: misc, digest: 6h }

tests:
  - name: an update
    source: watchtower
    body: "Found new image"
    expect: { to: [misc], contains: ["Found new image"] }
```

The body is plain text, which the `generic` kind accepts.
