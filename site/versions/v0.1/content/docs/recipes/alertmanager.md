---
title: Alertmanager
seoTitle: Alertmanager to Matrix, mail or ntfy
description: Send Prometheus Alertmanager alerts to encrypted Matrix rooms, mail or ntfy with a webhook receiver, and get an alert when Alertmanager stops.
weight: 10
---

Alertmanager has no receiver for encrypted Matrix rooms. It sends a webhook to stellwerk, and stellwerk passes it on.
Tried with Alertmanager 0.35.1.

## In Alertmanager

```yaml
# alertmanager.yml
route:
  receiver: stellwerk
  group_by: [alertname, namespace, severity]
  routes:
    - receiver: stellwerk              # the heartbeat
      matchers: [alertname = Watchdog]
      group_wait: 0s
      group_interval: 1m
      repeat_interval: 1m

receivers:
  - name: stellwerk
    webhook_configs:
      - url: https://stellwerk.example.org/in/alertmanager
        send_resolved: true
        http_config:
          authorization: { credentials: "<token>" }
```

Group by `severity`. stellwerk makes one message of a group and can only see labels that all its alerts share, so a
group with a critical and a warning alert has no severity at all.

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  alertmanager: { kind: alertmanager, token: "${TOKEN_ALERTMANAGER}" }

routes:
  - name: critical
    match: { source: alertmanager, status: firing, labels: { severity: "critical|page" } }
    to: critical
    loud: true
  - name: alerts
    match: { source: alertmanager }
    to: warning

heartbeats:
  - { name: watchdog, source: alertmanager, labels: { alertname: Watchdog }, timeout: 10m, to: critical }

tests:
  - name: a critical alert is loud
    source: alertmanager
    body: |
      {"version": "4", "status": "firing", "receiver": "stellwerk",
       "groupLabels": {"alertname": "DiskAlmostFull"},
       "commonLabels": {"alertname": "DiskAlmostFull", "severity": "critical"},
       "alerts": [{"status": "firing", "labels": {"alertname": "DiskAlmostFull", "severity": "critical"},
                   "annotations": {"summary": "/srv on nas.example.org has 3 % left"}}]}
    expect: { to: [critical], loud: true, contains: ["/srv on nas.example.org has 3 % left"] }
  - name: the watchdog is a sign of life
    source: alertmanager
    body: '{"version":"4","status":"firing","commonLabels":{"alertname":"Watchdog"},"alerts":[]}'
    expect: { heartbeat: watchdog }
```

The message has the `summary` of every alert, so write one into your rules:

```text
🔥 DiskAlmostFull FIRING · critical
- /srv on nas.example.org has 3 % left
```

The message that an alert is resolved goes to `warning`, since the first rule asks for `firing`. To see it in the same
room, leave out `status` and it is as loud as the alert, or add a quiet rule for the critical ones below.

## The watchdog

`Watchdog` is an alert that always fires; kube-prometheus-stack brings it along. As long as it arrives, Prometheus,
Alertmanager and the way to stellwerk work. When it has been missing for ten minutes, you get this:

```text
🚨 Heartbeat missing: no `watchdog` from `alertmanager` for 10m0s. Alerts from there are not reaching you.
```

Set `group_interval` as well as `repeat_interval`. Alertmanager repeats only when a group interval ends, so with the
default of 5 minutes the watchdog comes every 5 minutes, whatever `repeat_interval` says. With the values above it came
every 2 minutes.

If you have no such alert, add one to Prometheus:

```yaml
groups:
  - name: watchdog
    rules:
      - alert: Watchdog
        expr: vector(1)
```

## One message per alert

`options: { split_alerts: true }` on the source makes an event of every alert. Each has its own labels, including those
the group does not share, and finds its own way through the rules.
