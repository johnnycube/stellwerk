---
title: Security
seoTitle: Security – who can send and who can read
description: What stellwerk encrypts and what it does not, which ports may be reachable, where message contents are stored, and how to report a problem.
weight: 230
---

Alerts contain host names, addresses and error messages, and the one who can write into your alert room can send you
anywhere. This page says what protects both.

## Who can read a message

| Way | |
|---|---|
| sender to stellwerk | HTTP without encryption. [Put a TLS proxy in front](/docs/install#reverse-proxy) |
| stellwerk to Matrix | end-to-end encrypted. Members of the room can read it, the homeserver cannot. It does see the room, the time and the sender |
| stellwerk to a mail server | TLS on the way; the mail server and everyone after it can read the mail |
| stellwerk to ntfy | TLS if the address is `https`; the ntfy server can read the message, and so can everybody who knows the topic, unless the server restricts it |
| stellwerk to a webhook | TLS if the address is `https` |

A [fallback](/docs/destinations#fallbacks) sends the full text. If nothing may leave your network readable, choose a
fallback you host yourself.

## Who can send

Every source needs a token or a signature; stellwerk does not start with one that has neither. Tokens are compared in
constant time. Prefer [signatures](/docs/sources#signature) where a sender offers them.

Whoever has the token of a source can send as that source:

- With the token of `"*"`, under every name that is not listed under `sources`.
- To a `generic` source, with any labels, since they can come from the query of the address.

So give every sender a source and a token of its own, at least those that can reach a loud destination. A sender whose
message fails learns the configured name of the target, `delivery failed: push`, and nothing else about it.

Text from a sender is not trusted: raw HTML in a message is escaped. Markdown is not, so a sender can put links into a
message. A template that prints only the fields you need keeps them out.

## Which ports

| Port | Reachable for |
|---|---|
| 8080 | senders, through the proxy. `/healthz` and `/readyz` need no token |
| 8081, web UI | only you. It shows every message with its payload and can mute alerts |
| 9090, metrics | your Prometheus. No password |

The binary opens the web UI on `127.0.0.1`, and the [Helm chart](/docs/kubernetes#open-the-web-ui) inside the pod only.
Set `ui.password` before you open it further. stellwerk warns at start when it listens on another address without a
password, and the chart refuses to expose it.

## What errors say

An error from a target can repeat what it was sent. stellwerk cuts the secrets of the target out of it before the error
goes into the log, the audit log, the web UI or the self ping: URLs, tokens, passwords, the values of `headers`, and the
topics and paths of `ntfy` and `webhook` destinations.

It finds a secret as it is configured, in upper and lower case, and URL-encoded, HTML-escaped, as JSON or as Base64. Some
get through:

- a secret that the target shortens, hashes or encodes in another way
- a secret of fewer than four characters
- a short word in the middle of a path, if the target repeats it alone

Request bodies, messages and the configured address of a destination are not changed. If the bodies hold secrets, set
`audit.payload: false`.

## What is on disk

| File | Holds |
|---|---|
| Matrix databases | the keys of the bot, encrypted with `pickle_key` |
| spool | messages that are not delivered yet, in plain text, until they are |
| audit file, if turned on | every message, with request bodies unless `audit.payload` is `false` |

Keep the data directory readable for stellwerk alone, and secrets out of the configuration file: use
[variables or mounted files](/docs/configuration).

Read the output of `stellwerk -print-config` before you pass it on, see
[what it hides](/docs/operate#what--print-config-hides).

## The process

The container image has no shell, runs as user 65532 and needs no capabilities. Its root file system can be read-only
as long as `/data` is writable. stellwerk opens connections to its targets, to `self_ping.url` and to the other nodes of
a cluster, and to nothing else. It does not look for updates.

Images, archives and the chart are built by a public workflow and [signed](/docs/install#verify-a-download).

## Report a vulnerability

Please do it privately, as described in
[SECURITY.md](https://github.com/johnnycube/stellwerk/blob/main/SECURITY.md).
