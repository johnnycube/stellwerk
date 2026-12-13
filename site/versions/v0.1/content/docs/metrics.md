---
title: Metrics
seoTitle: Prometheus metrics of stellwerk
description: Turn on the Prometheus endpoint of stellwerk, see every metric with its labels, and copy alerting rules for failed and stuck deliveries.
weight: 200
---

```yaml
# stellwerk.yaml
metrics:
  listen: ":9090"
```

stellwerk then serves Prometheus metrics at `/metrics` on this port. There is no password on it, so keep it inside your
network. It is off by default; the [Helm chart](/docs/kubernetes) turns it on.

## Counters

| Metric | Labels | Counts |
|---|---|---|
| `stellwerk_events_total` | `source`, `verdict` | received events by [verdict](/docs/ui#audit-log) |
| `stellwerk_route_matches_total` | `route` | events a rule matched |
| `stellwerk_deliveries_total` | `route`, `destination`, `result` | finished deliveries, `result` is `ok` or `error` |
| `stellwerk_rate_limited_total` | `source` | requests refused by a rate limit |

`stellwerk_events_total` counts what reached the rules. Requests that were refused before, with a `400`, `401`, `404`,
`413` or `429`, are not in it, and neither are ping URLs, the alerts of heartbeats and the canary. Some verdicts differ
from the audit log:

| Verdict here | Means |
|---|---|
| `delivered` | also delivered through a fallback |
| `failed` | also not finished within `delivery.timeout`, even if it arrives later |
| `queued` | accepted, with `delivery.mode: async` |
| `rejected` | the queue was full |

## Gauges

| Metric | Labels | Value |
|---|---|---|
| `stellwerk_build_info` | `node`, `version` | always 1 |
| `stellwerk_ready` | | 1 when `/readyz` answers `200` |
| `stellwerk_deliveries_pending` | | messages in the queues |
| `stellwerk_spool_deliveries` | | messages in the spool |
| `stellwerk_digest_waiting` | | messages held back for a digest |
| `stellwerk_endpoint_ready` | `target`, `account`, `type` | 1 when the account is logged in |
| `stellwerk_endpoint_problems` | `target`, `account`, `type` | number of known problems, such as a room the bot is missing from |
| `stellwerk_endpoint_breaker_open` | `endpoint` | 1 while the account is [skipped](/docs/delivery#the-circuit-breaker) |
| `stellwerk_heartbeat_missing` | `heartbeat`, `source` | 1 while a [heartbeat](/docs/heartbeats) is overdue |
| `stellwerk_heartbeat_last_seen_seconds` | `heartbeat`, `source` | time of the last one, in Unix seconds |
| `stellwerk_canary_ok` | | 1 if the last [canary](/docs/canary) arrived |
| `stellwerk_canary_last_run_seconds` | | when it ran, in Unix seconds |
| `stellwerk_silences_active` | | active [silences](/docs/silences) |
| `stellwerk_audit_entries`, `stellwerk_audit_evicted` | | audit entries in memory, and how many were pushed out |
| `stellwerk_leader` | | 1 on the node that raises heartbeat alerts |
| `stellwerk_peer_alive` | `peer` | 1 for every reachable node of a [cluster](/docs/high-availability) |

A gauge is missing until there is something to report: without a canary there is no `stellwerk_canary_ok`.

## Alerting rules

Alerts about stellwerk must not travel through stellwerk alone. Send them to a receiver of Alertmanager that works
without it, for example by mail.

```yaml
groups:
  - name: stellwerk
    rules:
      - alert: StellwerkDown
        expr: absent(stellwerk_ready) or stellwerk_ready == 0
        for: 5m
      - alert: StellwerkDeliveriesFail
        expr: >
          increase(stellwerk_deliveries_total{result="error"}[15m]) > 0
          or (stellwerk_deliveries_total{result="error"}
              unless stellwerk_deliveries_total{result="error"} offset 15m)
      - alert: StellwerkAccountHasProblems
        expr: stellwerk_endpoint_problems > 0 or stellwerk_endpoint_breaker_open == 1
        for: 10m
      - alert: StellwerkCanaryFailed
        expr: stellwerk_canary_ok == 0
```

The second half of `StellwerkDeliveriesFail` is for the first error. A counter appears with it and starts at 1, and
`increase()` does not see a series begin.
