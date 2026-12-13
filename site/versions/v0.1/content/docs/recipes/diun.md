---
title: Diun
seoTitle: Diun notifications to Matrix, once a day
description: Send new container images found by Diun to a Matrix room through stellwerk, with a template and one summary per day instead of single messages.
weight: 90
---

Diun looks for new versions of container images and posts one JSON document per image. stellwerk collects them into one
message a day. Tried with Diun 4.34.0.

## In Diun

```yaml
# diun.yml
notif:
  webhook:
    endpoint: https://stellwerk.example.org/in/diun
    method: POST
    headers:
      content-type: application/json
      authorization: Bearer <token>
```

`diun notif test` sends a sample.

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  diun: { kind: generic, token: "${TOKEN_DIUN}", options: { status_field: status } }

templates:
  diun: |-
    🐳 **{{ get .Data "image" }}** {{ if eq .Status "new" }}is new{{ else }}was updated{{ end }} on {{ get .Data "hostname" }}{{ with get .Data "hub_link" }}
    {{ . }}{{ end }}

routes:
  - { name: images, match: { source: diun }, to: misc, template: diun, digest: 24h }

tests:
  - name: the sample of diun notif test
    source: diun
    body: |
      {"diun_version": "v4.34.0", "hostname": "diun.example.org", "status": "new", "provider": "file",
       "image": "docker.io/diun/testnotif:latest", "hub_link": "", "platform": "linux/amd64",
       "created": "2020-03-26T12:23:56Z",
       "digest": "sha256:216e3ae7de4ca8b553eb11ef7abda00651e79e537e85c46108284e5e91673e01"}
    expect: { to: [misc], contains: ["docker.io/diun/testnotif:latest** is new on diun.example.org"] }
```

This is the summary after two samples, with a short `digest` to try it:

```text
📬 Digest: 2 messages from images in the last 10.652s
---
🐳 docker.io/diun/testnotif:latest is new on diun.example.org ×2
```
