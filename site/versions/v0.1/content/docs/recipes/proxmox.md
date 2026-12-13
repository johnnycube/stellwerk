---
title: Proxmox VE
seoTitle: Proxmox VE notifications to Matrix, mail or ntfy
description: Send Proxmox VE backup, replication and fencing notifications to a Matrix room with the Gotify target, loud for errors only.
weight: 50
---

Proxmox VE 8.1 and later can notify a Gotify server. stellwerk answers like one, so backup results and errors can go
to an encrypted Matrix room, with the errors loud. This recipe is made from the source code of Proxmox; it has not been
tried on a running one.

## In Proxmox VE

**Datacenter, Notifications, Add, Gotify**:

| Field | Value |
|---|---|
| Server URL | `https://stellwerk.example.org/gotify` |
| API Token | the token of the source |

Press **Test**. Then add the target to a **matcher**, for all notifications or for some severities.

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  proxmox: { kind: gotify, token: "${TOKEN_PROXMOX}" }

routes:
  - name: proxmox-errors
    match: { source: proxmox }
    expr: 'int(labels.priority) >= 8'
    to: critical
    loud: true
  - name: proxmox
    match: { source: proxmox }
    to: misc

tests:
  - name: an error is loud
    source: proxmox
    body: '{"title": "vzdump backup status (pve.example.org): backup failed", "message": "```\nVMID 104 failed\n```", "priority": 9}'
    expect: { to: [critical], loud: true }
  - name: a finished backup is quiet
    source: proxmox
    body: '{"title": "vzdump backup status (pve.example.org): backup successful", "message": "```\nVMID 104 ok\n```", "priority": 1}'
    expect: { to: [misc], loud: false }
```

Proxmox turns the severity into a Gotify priority:

| Severity | Priority |
|---|---|
| info | 1 |
| notice, unknown | 3 |
| warning | 5 |
| error | 9 |

For warnings as well, write `>= 5`.

A backup that did not start sends nothing. If the backups matter, let the job also call a
[ping URL](/docs/heartbeats#a-url-for-a-job).
