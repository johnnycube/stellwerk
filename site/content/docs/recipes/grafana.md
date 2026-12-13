---
title: Grafana
seoTitle: Grafana alerts to Matrix, mail or ntfy
description: Send Grafana alerts to an end-to-end encrypted Matrix room, mail or ntfy with a webhook contact point and two routing rules.
weight: 20
---

Grafana Alerting has no contact point for encrypted Matrix rooms. Its webhook contact point sends almost the same JSON
as Alertmanager, so stellwerk reads it with `kind: alertmanager`. Tried with Grafana 13.0.2.

## In Grafana

**Alerting, Contact points, Create contact point**, with the integration **Webhook**:

| Field | Value |
|---|---|
| URL | `https://stellwerk.example.org/in/grafana` |
| HTTP Method | POST |
| Authorization Header, Scheme | `Bearer` |
| Authorization Header, Credentials | the token of the source |

The authorization fields are under **Optional Webhook settings**. **Test** sends a sample alert. Then choose the contact
point in **Notification policies**, or in the alert rule itself.

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  grafana: { kind: alertmanager, token: "${TOKEN_GRAFANA}" }

routes:
  - name: grafana-critical
    match: { source: grafana, status: firing, labels: { severity: critical } }
    to: critical
    loud: true
  - name: grafana
    match: { source: grafana }
    to: warning

tests:
  - name: a critical Grafana alert is loud
    source: grafana
    body: |
      {"receiver": "stellwerk", "status": "firing", "version": "1", "orgId": 1,
       "commonLabels": {"alertname": "DiskAlmostFull", "grafana_folder": "hosts", "severity": "critical"},
       "alerts": [{"status": "firing", "labels": {"alertname": "DiskAlmostFull", "severity": "critical"},
                   "annotations": {"summary": "/srv on nas.example.org has 3 % left"},
                   "generatorURL": "https://grafana.example.org/alerting/grafana/disk/view"}]}
    expect: { to: [critical], loud: true, contains: [DiskAlmostFull, "3 % left"] }
```

```text
🔥 DiskAlmostFull FIRING · critical
- /srv on nas.example.org has 3 % left source
```

"source" is a link to the alert rule in Grafana.

Grafana has no severity of its own. Add a label `severity` to the alert rules, and a **Summary** annotation, which is
the text of the message. Without a summary the message has only the name of the alert.

## When Grafana itself stops

A Grafana that is down sends nothing. An alert rule that always fires works as a heartbeat here too: a rule with the
label `alertname: Watchdog`, sent to this contact point by a notification policy that repeats every few minutes, and in
stellwerk

```yaml
# stellwerk.yaml
heartbeats:
  - { name: grafana, source: grafana, labels: { alertname: Watchdog }, timeout: 15m, to: critical }
```
