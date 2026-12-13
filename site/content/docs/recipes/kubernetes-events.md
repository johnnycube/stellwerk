---
title: Kubernetes events
seoTitle: Kubernetes events to Matrix, mail or ntfy
description: Send Kubernetes warnings such as BackOff and FailedMount to a chat room with kubernetes-event-exporter and rules that keep the noise out.
weight: 120
---

Kubernetes keeps events for an hour and tells nobody. [kubernetes-event-exporter](https://github.com/resmoio/kubernetes-event-exporter)
posts them as they happen, and the rules in stellwerk decide which of them are worth a message. The rules below are
tested with a payload of the exporter's format; the exporter itself was not part of the test.

## In the exporter

```yaml
# config.yaml of kubernetes-event-exporter
logLevel: error
route:
  routes:
    - match:
        - receiver: stellwerk
receivers:
  - name: stellwerk
    webhook:
      endpoint: "https://stellwerk.example.org/in/k8s-events"
      headers:
        Authorization: "Bearer ${EXPORTER_TOKEN}"
```

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  k8s-events:
    kind: generic
    token: "${TOKEN_K8S}"
    options: { labels: { reason: reason, namespace: involvedObject.namespace } }

templates:
  k8s-event: |-
    ☸️ `{{ get .Data "involvedObject.namespace" }}/{{ get .Data "involvedObject.name" }}` **{{ get .Data "reason" }}**
    {{ get .Data "message" }}

routes:
  - name: k8s-crash-loop
    match: { source: k8s-events, fields: { type: Warning, reason: BackOff } }
    to: critical
    template: k8s-event
  - name: k8s-warnings
    match: { source: k8s-events, fields: { type: Warning } }
    to: warning
    template: k8s-event
    digest: 1h
  - name: k8s-normal
    match: { source: k8s-events }
    drop: true

tests:
  - name: a container that keeps crashing
    source: k8s-events
    body: |
      {"reason": "BackOff", "type": "Warning", "count": 1, "message": "Back-off restarting failed container",
       "involvedObject": {"kind": "Pod", "namespace": "shop", "name": "web-0"}}
    expect: { to: [critical], contains: ["shop/web-0"] }
  - name: another warning
    source: k8s-events
    body: |
      {"reason": "FailedMount", "type": "Warning", "count": 1, "message": "MountVolume.SetUp failed for volume \"data\"",
       "involvedObject": {"kind": "Pod", "namespace": "shop", "name": "web-0"}}
    expect: { to: [warning] }
  - name: a normal event
    source: k8s-events
    body: |
      {"reason": "Scheduled", "type": "Normal", "message": "Successfully assigned shop/web-0",
       "involvedObject": {"kind": "Pod", "namespace": "shop", "name": "web-0"}}
    expect: { dropped_by: k8s-normal }
```

Kubernetes reports `BackOff` as a warning when a container keeps crashing and the next start is delayed. Match the reason
and not the `count` of an event: Kubernetes counts by updating the event, and the exporter passes on new events only. A
container that ran out of memory is no event of its own. It shows up as `BackOff`, if it does so again and again.

With the label `namespace`, a planned change can be muted:
`!stellwerk mute 1h source=k8s-events namespace=shop`.
