---
title: Home Assistant
seoTitle: Home Assistant to an encrypted Matrix room
description: Send Home Assistant notifications through stellwerk to an encrypted Matrix room with a rest_command, with a priority set by the automation.
weight: 70
---

A `rest_command` lets every automation of Home Assistant send through stellwerk, and the automation says how urgent it
is. Tried with the stable release of Home Assistant in December 2026.

## In Home Assistant

```yaml
# configuration.yaml
rest_command:
  stellwerk:
    url: https://stellwerk.example.org/in/homeassistant
    method: POST
    headers:
      authorization: !secret stellwerk_bearer
    content_type: application/json
    payload: '{"title": {{ title | tojson }}, "message": {{ message | tojson }}, "priority": {{ priority | default("normal") | tojson }}}'
```

```yaml
# secrets.yaml
stellwerk_bearer: "Bearer <token>"
```

`tojson` puts the quotes around the text and keeps quotes inside it from breaking the JSON. Restart Home Assistant, or
reload **RESTful commands** under Developer tools, and use it as an action:

```yaml
actions:
  - action: rest_command.stellwerk
    data:
      title: Water leak
      message: The sensor under the sink is wet.
      priority: urgent
```

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  homeassistant: { kind: generic, token: "${TOKEN_HA}" }

routes:
  - name: home-urgent
    match: { source: homeassistant, fields: { priority: urgent } }
    to: critical
    loud: true
    priority: urgent
  - { name: home, match: { source: homeassistant }, to: misc }

tests:
  - name: a leak is urgent
    source: homeassistant
    body: '{"title": "Water leak", "message": "The sensor under the sink is wet.", "priority": "urgent"}'
    expect: { to: [critical], loud: true, priority: urgent, contains: ["Water leak"] }
```

```text
homeassistant: Water leak
The sensor under the sink is wet.
```

The field `priority` in the JSON means nothing to stellwerk by itself. It is the rule that makes something of it.

To notice when Home Assistant stops, let an automation call a [ping URL](/docs/heartbeats#a-url-for-a-job) every ten
minutes.
