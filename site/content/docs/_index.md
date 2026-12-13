---
title: Docs
seoTitle: stellwerk documentation
description: How to install stellwerk, connect senders, write and test routing rules, and notice when the alerting path itself is broken.
weight: 1
sidebar:
  open: true
---

This is the documentation of stellwerk {{< version >}}. stellwerk receives webhooks, matches them against ordered rules
and delivers the result to Matrix, mail, ntfy or another webhook.

## First steps

- [Getting started](/docs/getting-started): a container, a first message on your phone, a first rule and its test
- [Install](/docs/install): binary, container or source, and how to verify a download
- [Run it on Kubernetes](/docs/kubernetes): the Helm chart

## Set it up

- [Sources](/docs/sources): who may send, and how each payload is read
- [Routing rules](/docs/routing): matching, expressions, priorities, digests
- [Templates](/docs/templates): what a message looks like
- [Test the rules](/docs/test-rules): on the command line, in CI and in the browser
- [Destinations and fallbacks](/docs/destinations): mail, ntfy, webhooks, and what happens when one is down
- [Matrix](/docs/matrix): the bot, encryption and cross-signing
- [Recipes](/docs/recipes): Alertmanager, Grafana, Uptime Kuma, Sonarr, Proxmox and others

## Notice silence

- [Heartbeats and ping URLs](/docs/heartbeats): an alert when something stops calling
- [Canary and self ping](/docs/canary): an alert when stellwerk or a channel stops working
- [Silences and chat commands](/docs/silences): mute what you already know

## Run it

- [Web UI and audit log](/docs/ui)
- [How delivery works](/docs/delivery): retries, the spool, the circuit breaker
- [Operate](/docs/operate): reload, back up, upgrade
- [Metrics](/docs/metrics)
- [High availability](/docs/high-availability)
- [Security](/docs/security)
- [Troubleshooting](/docs/troubleshooting), by error message

## Look it up

- [Where configuration comes from](/docs/configuration): files, environment, mounted secrets
- [Configuration reference](/docs/reference): every key with its default
- [Command line](/docs/command-line)
- [HTTP API](/docs/http-api)
