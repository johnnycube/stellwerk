---
title: Web UI and audit log
seoTitle: Web UI and audit log
description: See the routing as a track plan, try a payload without sending it, and find out from the audit log why a message went where it went.
weight: 130
---

The web UI shows which rule decided about a message, and why it arrived or did not. It runs on its own listener, by default `127.0.0.1:8081`, so it is not reachable from other machines. Open a tunnel to it:

```sh
ssh -L 8081:127.0.0.1:8081 server.example.org
```

Whoever reaches it reads every message, sends them again and mutes alerts. Set `ui.password` before it listens on
anything but loopback; it is asked for with any user name. Without one, stellwerk says so when it starts:

```text
level=WARN msg="the web UI has no password: whoever reaches it reads every message and can silence alerts. Set ui.password, or let it listen on 127.0.0.1" addr=:8081
```

In a container, set `ui.listen` to `":8081"` and `ui.password`, and publish the port on `127.0.0.1`. The
[Helm chart](/docs/kubernetes#open-the-web-ui) keeps the UI inside the pod, where `kubectl port-forward` reaches it.
`ui.listen: ""` turns it off.

## Yard

{{< screenshot "ui-yard" "The yard: one main line, from which each rule branches off to its destinations" >}}

The configuration drawn as tracks. Sources come in from the left, every rule is a set of points on the main line, and a
rule with `drop` ends at a buffer stop. The counters are those since the last start. A click on anything opens its
details and its own page, with only the tracks that belong to it.

The header shows the state of the last [canary](/docs/canary) and has the buttons to send one now and to
[reload the configuration](/docs/operate#reload-the-configuration).

## Try a payload

{{< screenshot "ui-try" "Try a payload: the message that would be sent, and the reason for every rule" >}}

Pick a source, paste a body and see the way it takes. For every rule it says why it did or did not match, and for every
destination it shows the finished message. Nothing is sent. A payload from the audit log opens here with one click.

## Audit log

{{< screenshot "ui-audit" "The audit log: in the marked entry the Matrix room failed five times, and the fallback phone got the message" >}}

One entry per request, with its labels and body, the decision of every rule, and every attempt to send with its error.
Filter by source, verdict or text.

| Verdict | |
|---|---|
| `delivered` | every destination got it |
| `fallback` | at least one only through its fallback |
| `failed` | a destination and its fallbacks did not work, or the queue was full |
| `pending` | still being sent, or waiting for a digest |
| `dropped` | a rule with `drop` |
| `unmatched` | no rule matched |
| `silenced` | held back by a [silence](/docs/silences) |
| `heartbeat` | taken as a sign of life |
| `duplicate` | the same body within `dedupe_window` |
| `error` | a rule or a template failed while it ran |
| `rejected` | not routed: broken payload or rate limit |

**Requests with a wrong token or signature are not recorded**, not here, not in the log and not in the metrics, because
anybody could fill them up. If a sender is missing, look at its own log for a `401`.

Errors are shown [without the secrets of a target](/docs/security#what-errors-say). Bodies and messages are kept as they
came in, and so is the address of a destination.

**Send again** delivers an entry once more, all of it or only what failed. It uses the destinations as they are
configured now, so you can fix a target first.

### Keep it longer

The last 1,000 entries are kept in memory and are gone after a restart. To keep them, write a file:

```yaml
# stellwerk.yaml
audit:
  file: /data/audit.jsonl    # one JSON object per line
  payload: false             # leave out bodies that hold secrets
```

An entry is written when it is finished. At 50 MB the file is renamed to `audit.jsonl.1`, which replaces an older one.
`audit.log: true` writes a log line per entry for a log system. All keys are in the
[reference](/docs/reference#audit).
