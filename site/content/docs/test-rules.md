---
title: Test the rules
seoTitle: Test alert routing rules locally and in CI
description: Write rule tests next to the routes, run them with stellwerk -test, let CI check every change, and try a payload in the web UI.
weight: 70
---

A change to a rule can send the wrong message to nobody, and you notice weeks later. stellwerk can run payloads
through the configuration without sending anything. Put the cases you care about into `tests`:

```yaml
tests:
  - name: critical alerts wake me
    source: alertmanager
    body: '{"version":"4","status":"firing","commonLabels":{"severity":"critical"},"alerts":[]}'
    expect: { to: [phone], loud: true, priority: high }

  - name: test events are dropped
    source: sonarr
    body: '{"eventType": "Test"}'
    expect: { dropped_by: arr-tests }
```

```sh
stellwerk -config stellwerk.yaml -test
```

This is the output with one wrong expectation:

```text
ok    critical alerts are loud
FAIL  a warning is quiet
      loud: the message to phone is loud=false

1 of 2 tests passed
```

The command exits with 1 if a test fails. It decodes the body like a real request and uses the real rules, expressions
and templates. It does not log in anywhere, so it needs no reachable target. Tokens and signatures are not checked.

## What a test can say

| Key | Meaning |
|---|---|
| `name` | shown in the output, `test-1` and so on if missing |
| `source` | the name of the sender, required |
| `body` | the request body |
| `query` | query parameters, such as `host=nas&status=failed` |
| `header` | a map of request headers |
| `expect` | what has to be true; everything you leave out is not checked |

| In `expect` | Holds if |
|---|---|
| `routes` | exactly these rules send, in this order |
| `to` | exactly these destinations get a message, in this order |
| `dropped_by` | this rule dropped the event |
| `unmatched: true` | no rule matched |
| `heartbeat` | the event was taken as this [heartbeat](/docs/heartbeats) |
| `contains` | every message contains all these texts |
| `loud`, `priority` | every message has this value |

Open the [audit log](/docs/ui#audit-log) to get a real body: every received request is there, ready to copy into a test.

## In CI

Secrets come from variables, and any value will do for a test. `-check` finds unknown keys, broken expressions and
templates, and `-test` runs the tests. Neither looks into the `settings` of a target or the `options` of a source: a
setting that is required is missed when stellwerk starts, and a misspelled optional one is ignored.

```yaml
# .github/workflows/stellwerk.yml, the same for Gitea and Forgejo
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Test the rules
        run: |
          docker run --rm -e TOKEN=x -e TOPIC=x -v "$PWD:/config:ro" \
            ghcr.io/johnnycube/stellwerk:{{< version >}} -config /config/stellwerk.yaml -test
```

A variable without a value is expanded to nothing, and the command stops with `token or signature is required`. List
every variable your file uses.

## In the browser

**Try a payload** in the [web UI](/docs/ui#try-a-payload) does the same for one body, and says for every rule why it did
or did not match. It uses the configuration that is running.
