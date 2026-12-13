---
title: Recipes
seoTitle: Recipes for Grafana, Uptime Kuma, Sonarr and more
description: What to enter in Alertmanager, Grafana, Uptime Kuma, Sonarr, Proxmox, TrueNAS and others so that they send to stellwerk, and the rules for it.
weight: 140
---

A recipe has what you enter in the application, the part for `stellwerk.yaml`, and [tests](/docs/test-rules) with a
payload of that application. Where a page says *Tried with*, that version has sent to stellwerk {{< version >}}. The
other recipes are made from the source code of the application.

| Application | How it sends |
|---|---|
| [Alertmanager](/docs/recipes/alertmanager) | webhook receiver, with the watchdog as heartbeat |
| [Grafana](/docs/recipes/grafana) | webhook contact point |
| [Uptime Kuma](/docs/recipes/uptime-kuma) | ntfy notification |
| [Sonarr, Radarr and Lidarr](/docs/recipes/arr) | webhook connection |
| [Proxmox VE](/docs/recipes/proxmox) | Gotify notification target |
| [TrueNAS](/docs/recipes/truenas) | Slack alert service |
| [Home Assistant](/docs/recipes/home-assistant) | `rest_command` |
| [Watchtower](/docs/recipes/watchtower) | generic shoutrrr address |
| [Diun](/docs/recipes/diun) | webhook notifier |
| [GitHub, Gitea, Forgejo and GitLab](/docs/recipes/git) | repository webhooks and workflow steps |
| [Cron jobs and scripts](/docs/recipes/cron) | ping URLs and `stellwerk send` |
| [Kubernetes events](/docs/recipes/kubernetes-events) | kubernetes-event-exporter |

## The destinations in the recipes

The rules send to four destinations. Define them once, or replace the names with your own:

```yaml
# stellwerk.yaml
sources:
  "*": { kind: generic, token: "${TOKEN_DEFAULT}" }

targets:
  matrix:
    type: matrix
    settings:
      homeserver: https://matrix.example.org
      user_id: "@stellwerk:example.org"
      password: "${MATRIX_PASSWORD}"
      pickle_key: "${MATRIX_PICKLE_KEY}"
      allowed_inviters: ["@me:example.org"]

destinations:
  critical: { target: matrix, address: "!aaaa:example.org" }   # wakes you
  warning:  { target: matrix, address: "!bbbb:example.org" }   # look at it today
  media:    { target: matrix, address: "!cccc:example.org" }   # nice to know
  misc:     { target: matrix, address: "!dddd:example.org" }   # everything else

routes:
  - { name: everything-else, to: misc }
```

Put the sources of a recipe under `sources`, and its rules above `everything-else`.

## An application that is not here

Look at what it can send:

| It can | Address in the application | Source |
|---|---|---|
| post JSON to a URL | `https://stellwerk.example.org/in/<name>` | `kind: generic` |
| notify an ntfy server | `https://stellwerk.example.org/ntfy`, with the source's name as topic | `kind: ntfy` |
| notify a Gotify server | `https://stellwerk.example.org/gotify`, with the source's token as app token | `kind: gotify` |
| notify Slack by webhook | `https://stellwerk.example.org/in/<name>?token=<token>` | `kind: generic` |

Send a test message from the application and open the [audit log](/docs/ui#audit-log). It has the body as it came in,
and **Try a payload** shows what your rules make of it.
