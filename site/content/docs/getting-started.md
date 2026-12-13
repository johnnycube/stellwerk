---
title: Getting started
seoTitle: Getting started with stellwerk
description: Run stellwerk in a container, send a first webhook to your phone through ntfy, add a rule for critical alerts and test it.
weight: 10
---

In this guide you run stellwerk in a container and route two kinds of messages to your phone. You need Docker,
`curl` and the [ntfy app](https://ntfy.sh). ntfy works without an account, which makes it the shortest way to
a first message; [Matrix](/docs/matrix) comes later.

## Write the configuration

stellwerk reads one YAML file. Make a directory for it, and a `.env` file with a token for the senders, a name for
the ntfy topic and a password for the web UI. All three are random, because anyone who knows a topic on ntfy.sh can
read it.

```sh
mkdir -p stellwerk/data && cd stellwerk
cat > .env <<EOF
TOKEN=$(openssl rand -hex 16)
TOPIC=stellwerk-$(openssl rand -hex 6)
UI_PASSWORD=$(openssl rand -hex 8)
EOF
cat .env
```

Save this as `stellwerk.yaml` next to it:

```yaml
# stellwerk.yaml
sources:
  alertmanager: { kind: alertmanager, token: "${TOKEN}" }
  "*": { kind: generic, token: "${TOKEN}" }

targets:
  push: { type: ntfy, settings: { url: https://ntfy.sh } }

destinations:
  phone: { target: push, address: "${TOPIC}" }

routes:
  - name: critical
    match: { source: alertmanager, labels: { severity: critical } }
    to: phone
    loud: true
  - name: everything-else
    to: phone

delivery: { spool: /data/spool.db }
ui: { listen: ":8081", password: "${UI_PASSWORD}" }
```

Read it from top to bottom, it is the way of a message. A **source** is a sender with its token. `"*"` takes every
sender name that is not listed. A **target** is a system messages can be sent through, a **destination** a named place
in it. **Routes** are checked in order, and the first one that matches decides.

## Start it

```sh
docker run -d --name stellwerk --restart unless-stopped \
  --user "$(id -u):$(id -g)" --env-file .env \
  -p 8080:8080 -p 127.0.0.1:8081:8081 \
  -v "$PWD/stellwerk.yaml:/etc/stellwerk.yaml:ro,Z" -v "$PWD/data:/data:Z" \
  ghcr.io/johnnycube/stellwerk:{{< version >}} -config /etc/stellwerk.yaml
docker logs stellwerk
```

```text
time=2026-12-12T23:48:06.425Z level=INFO msg=starting node=00b1a5ce7358 version=v{{< version >}}
time=2026-12-12T23:48:06.427Z level=INFO msg=started node=00b1a5ce7358 ha=false endpoints=1 rules=2
time=2026-12-12T23:48:06.427Z level=INFO msg=listening node=00b1a5ce7358 addr=:8081
time=2026-12-12T23:48:06.427Z level=INFO msg=listening node=00b1a5ce7358 addr=:8080
```

`--user` lets the container read your files and write to the `data` directory. Rootless Podman needs
`--userns=keep-id` as well. Port 8080 takes the webhooks. Port 8081 is the
[web UI](/docs/ui). It shows every message, so it has a password and is published on this machine only.

## Send the first message

Subscribe to the topic from `.env` in the ntfy app. Then send something. The part of the address after `/in/` is the
name of the source, and you can make one up:

```sh
. ./.env
curl -i -H "Authorization: Bearer $TOKEN" -d 'hello from stellwerk' http://localhost:8080/in/test
```

```text
HTTP/1.1 200 OK
```

The phone shows "test" with the text below it. `200` means that ntfy has accepted the message: stellwerk answers after
the delivery, so a sender that gets an error can try again.

## Send an alert

This is what Alertmanager posts when a disk fills up, shortened to the fields that matter here:

```sh
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/in/alertmanager -d '{
  "version": "4", "status": "firing",
  "commonLabels": {"alertname": "DiskFull", "severity": "critical"},
  "alerts": [{"status": "firing", "labels": {"alertname": "DiskFull"},
              "annotations": {"summary": "/srv has 1 % left"}}]
}'
```

It matches the route `critical`. `loud: true` gives it the priority `high`, and ntfy lets the phone make more noise:

```text
🔥 DiskFull FIRING · critical
- /srv has 1 % left
```

Open <http://localhost:8081> and log in with any user name and the `UI_PASSWORD` from `.env`. Under **Audit log**, each
message is there with the rule that took it and every attempt to send it.

## Test the rules

Add what you expect from the rules to the end of `stellwerk.yaml`:

```yaml
tests:
  - name: critical alerts are loud
    source: alertmanager
    body: '{"version":"4","status":"firing","commonLabels":{"severity":"critical"},"alerts":[]}'
    expect: { routes: [critical], to: [phone], loud: true }
  - name: a warning is quiet
    source: alertmanager
    body: '{"version":"4","status":"firing","commonLabels":{"severity":"warning"},"alerts":[]}'
    expect: { routes: [everything-else], loud: false }
```

```sh
docker run --rm --user "$(id -u):$(id -g)" --env-file .env \
  -v "$PWD/stellwerk.yaml:/etc/stellwerk.yaml:ro,Z" \
  ghcr.io/johnnycube/stellwerk:{{< version >}} -config /etc/stellwerk.yaml -test
```

```text
ok    critical alerts are loud
ok    a warning is quiet

2 of 2 tests passed
```

Nothing is sent, and the command exits with 1 when a test fails, so it can [run in CI](/docs/test-rules).

## Before you rely on it

- Put a TLS proxy in front of port 8080 before senders use it over a network. Tokens travel in the request.
- Connect your senders. The [recipes](/docs/recipes) say what to enter in each application.
- Give important destinations a [fallback](/docs/destinations#fallbacks) on a different channel.
- Make Alertmanager's watchdog a [heartbeat](/docs/heartbeats), and let an outside service
  [watch stellwerk itself](/docs/canary). Without them a broken alerting path looks like a quiet day.
