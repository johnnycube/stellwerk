---
title: TrueNAS
seoTitle: TrueNAS alerts to Matrix, mail or ntfy
description: Send TrueNAS alerts to an encrypted Matrix room with the Slack alert service pointed at stellwerk, and make failed pools loud.
weight: 60
---

TrueNAS has no alert service for a webhook, but its **Slack** service posts `{"text": "…"}` to any address. stellwerk
reads that. This recipe is made from the source code of TrueNAS; it has not been tried on a running one.

## In TrueNAS

**Alerts (the bell), Alert Settings, Add**:

| Field | Value |
|---|---|
| Type | Slack |
| Level | Warning, or lower to get more |
| Webhook URL | `https://stellwerk.example.org/in/truenas?token=<token>` |

**Send Test Alert** shows whether it arrives. The token is part of the address here and can end up in the log of a
proxy, so use one for this source alone.

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  truenas: { kind: generic, token: "${TOKEN_TRUENAS}" }

routes:
  - name: truenas-failures
    match: { source: truenas }
    expr: >
      data.text.split("Current alerts:")[0].split("been cleared:")[0]
      .matches("(?i)critical|degraded|failed|faulted")
    to: critical
    loud: true
  - { name: truenas, match: { source: truenas }, to: misc }

tests:
  - name: a degraded pool is loud
    source: truenas
    body: '{"text": "TrueNAS @ nas.example.org\n\nNew alerts:\n* Pool tank state is DEGRADED: One or more devices could not be opened."}'
    expect: { to: [critical], loud: true }
  - name: an update is quiet, also while the pool is degraded
    source: truenas
    body: '{"text": "TrueNAS @ nas.example.org\n\nNew alerts:\n* A system update is available.\n\nCurrent alerts:\n* Pool tank state is DEGRADED: One or more devices could not be opened.\n* A system update is available."}'
    expect: { to: [misc] }
```

TrueNAS sends the text without its level, so the rule has to look for words. Every message also lists all alerts that
are active, under "Current alerts". The rule looks only at what comes before: otherwise one degraded pool would make
every later message loud, until the pool is repaired.

TrueNAS writes `<`, `>` and `&` as HTML entities, because Slack wants that. They show up as `&lt;` and so on in mail and
ntfy.
