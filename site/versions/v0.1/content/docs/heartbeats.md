---
title: Heartbeats and ping URLs
seoTitle: Heartbeats – an alert when something stays silent
description: Get an alert when Alertmanager, a backup or a cron job stops reporting. stellwerk watches events and offers ping URLs like healthchecks.io.
weight: 100
---

A failed backup can send a message. A backup that never started cannot. A heartbeat turns this around: something has to
report regularly, and stellwerk sends an alert when it stays silent for longer than `timeout`.

```yaml
# stellwerk.yaml
heartbeats:
  - name: nightly-backup                 # a job calls a URL
    token: "${TOKEN_BACKUP}"
    timeout: 25h
    to: alerts

  - name: watchdog                       # an event has to keep coming
    source: alertmanager
    labels: { alertname: Watchdog }
    timeout: 10m
    to: alerts
```

## A URL for a job

A heartbeat with a `token` has an address the job calls when it is done:

```sh
curl -fsS "https://stellwerk.example.org/ping/nightly-backup?token=$TOKEN_BACKUP"
```

It answers `ok`, for `GET`, `POST` and `HEAD`. The token can also be sent as `Authorization: Bearer`. A wrong name and a
wrong token get the same answer, `404` with `unknown heartbeat or wrong token`, so nobody can guess names.

When the job failed, call the address with `/fail`. The alert goes out at once,
urgent and loud, with the request's body in it:

```sh
curl -fsS --data-binary "repository is locked" \
  "https://stellwerk.example.org/ping/nightly-backup/fail?token=$TOKEN_BACKUP"
```

```text
❌ nightly-backup failed
repository is locked
```

The next normal ping sends the all-clear. The [recipe for cron jobs](/docs/recipes/cron) has a script that calls both.

## An event that has to keep coming

With `source`, an event from this source with exactly these `labels` counts as a sign of life. The name of the source is
compared literally, `"*"` and patterns do not work here. Such an event is used up: it does not go through the rules and
nothing is sent.

Alertmanager's `Watchdog` is the usual one. It is an alert that always fires, so as long as it arrives, Prometheus and
Alertmanager work. [The recipe](/docs/recipes/alertmanager) has the settings.

A heartbeat can have both a `source` and a `token`.

## When it stays silent

stellwerk looks every 15 seconds. After `timeout` without a report it sends this, with the priority `urgent` and loud:

```text
🚨 nightly-backup did not check in for 25h0m12s.
```

For a heartbeat with a `source` the text names the event and where it should come from. The alert is sent once, and not
repeated. When the job reports again, a quiet message says so.

Choose a `timeout` above the longest normal gap: a job that runs daily and takes between ten minutes and an hour needs
25 hours. A heartbeat without `timeout` gets 10 minutes.

**The clock starts anew when stellwerk starts**, since the last report is kept in memory. After a restart a missing
daily backup is noticed 25 hours later, not at its normal time.

## Pause one

[Mute](/docs/silences) it by name during planned work. In the chat:

```text
!stellwerk mute 1d heartbeat=nightly-backup -- moving the server
```

**A heartbeat that goes missing while it is muted stays silent after the mute as well.** The alert is sent once, at the
moment the time is over, and that moment has passed. Check that the job reported again when the mute ends:
`!stellwerk status` and the web UI show what is missing.
