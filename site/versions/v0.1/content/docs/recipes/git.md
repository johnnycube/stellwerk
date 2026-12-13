---
title: GitHub, Gitea, Forgejo, GitLab
seoTitle: GitHub, Gitea and Forgejo webhooks to Matrix
description: Send releases and failed workflows from GitHub, Gitea, Forgejo or GitLab to a Matrix room, with signed webhooks and a template.
weight: 100
---

GitHub, Gitea and Forgejo sign their webhooks, so no token has to be in the address. This recipe announces releases and
drops everything else. Tried with Forgejo 13.

## In the repository

**Settings, Webhooks, Add webhook**:

| Field | Value |
|---|---|
| Target or payload URL | `https://stellwerk.example.org/in/forgejo` |
| Content type | `application/json` |
| Secret | the same value as `signature.secret` in stellwerk |
| Events | releases |

A webhook of an organization or of the whole instance works in the same way.

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  forgejo:
    kind: generic
    signature: { preset: forgejo, secret: "${FORGEJO_SECRET}" }   # or github, gitea
    options: { labels: { repo: repository.full_name, event: action } }

templates:
  release: |-
    **{{ get .Data "repository.full_name" }}**: release [{{ get .Data "release.name" }}]({{ get .Data "release.html_url" }}) {{ get .Data "action" }}{{ with get .Data "release.body" }}

    {{ . | trunc 500 }}{{ end }}

routes:
  - name: releases
    match: { source: forgejo, fields: { release.tag_name: ".+", action: published } }
    to: misc
    template: release
  - name: other-git-events
    match: { source: forgejo }
    drop: true

tests:
  - name: a release
    source: forgejo
    body: |
      {"action": "published",
       "release": {"tag_name": "v1.3.0", "name": "demo 1.3.0", "body": "Reads the configuration from a directory.",
                   "html_url": "https://git.example.org/dev/demo/releases/tag/v1.3.0"},
       "repository": {"full_name": "dev/demo"}}
    expect: { to: [misc], contains: ["**dev/demo**: release [demo 1.3.0]", "from a directory"] }
  - name: the same release again, as GitHub sends it
    source: forgejo
    body: '{"action": "released", "release": {"tag_name": "v1.3.0"}, "repository": {"full_name": "dev/demo"}}'
    expect: { dropped_by: other-git-events }
  - name: a push
    source: forgejo
    body: '{"ref": "refs/tags/v1.3.0", "repository": {"full_name": "dev/demo"}}'
    expect: { dropped_by: other-git-events }
```

```text
dev/demo: release demo 1.3.0 published

Reads the configuration from a directory.
```

GitHub sends several events for one release, `created`, `published` and `released`. The rule takes `published`, which all
three applications send.

Without the template the whole JSON would be the message, since none of its fields is called `message` or `text`.

Forgejo and Gitea refuse to call addresses in a private network until `webhook.ALLOWED_HOST_LIST` in their
configuration allows it.

## GitLab

GitLab sends the secret token in a header of its own, and its release event has other fields, so it needs a template of
its own. This part is made from GitLab's documentation and has not been tried with a running GitLab:

```yaml
# stellwerk.yaml
sources:
  gitlab: { kind: generic, token: "${GITLAB_TOKEN}", token_header: X-Gitlab-Token }

templates:
  gitlab-release: |-
    **{{ get .Data "project.path_with_namespace" }}**: release [{{ get .Data "name" }}]({{ get .Data "url" }}){{ with get .Data "description" }}

    {{ . | trunc 500 }}{{ end }}

routes:
  - name: gitlab-releases
    match: { source: gitlab, fields: { object_kind: release, action: create } }
    to: misc
    template: gitlab-release
  - name: other-gitlab-events
    match: { source: gitlab }
    drop: true

tests:
  - name: a GitLab release
    source: gitlab
    body: |
      {"object_kind": "release", "action": "create", "tag": "v1.3.0", "name": "demo 1.3.0",
       "description": "Reads the configuration from a directory.",
       "url": "https://gitlab.example.org/dev/demo/-/releases/v1.3.0",
       "project": {"name": "demo", "path_with_namespace": "dev/demo"}}
    expect: { to: [misc], contains: ["**dev/demo**: release [demo 1.3.0]"] }
```

## A failed workflow

A step at the end of a job is shorter than a webhook for all workflow runs. It works on GitHub, Gitea and Forgejo:

```yaml
      - name: Tell stellwerk
        if: failure()
        env:
          TOKEN: ${{ secrets.STELLWERK_TOKEN }}
        run: |
          curl -fsS -H "Authorization: Bearer $TOKEN" \
            -d "{\"title\": \"Workflow failed\", \"message\": \"$GITHUB_REPOSITORY, run $GITHUB_RUN_ID\"}" \
            https://stellwerk.example.org/in/ci
```
