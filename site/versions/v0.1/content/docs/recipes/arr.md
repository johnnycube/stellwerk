---
title: Sonarr, Radarr, Lidarr
seoTitle: Sonarr and Radarr notifications to Matrix
description: Collect Sonarr and Radarr downloads into one message per hour, send health warnings separately and drop test events, with a webhook connection.
weight: 40
---

Sonarr, Radarr and Lidarr can post every event as JSON, with series, episodes and quality. stellwerk turns a night of
downloads into one message per hour and keeps the health warnings apart. Tried with Sonarr 4.0.20.

## In Sonarr or Radarr

**Settings, Connect, +, Webhook**:

| Field | Value |
|---|---|
| URL | `https://stellwerk.example.org/in/sonarr` |
| Method | POST |
| Username | anything |
| Password | the token of the source |

Choose the events, press **Test** and save.

## In stellwerk

```yaml
# stellwerk.yaml
sources:
  sonarr: { kind: generic, token: "${TOKEN_SONARR}", options: { status_field: eventType } }
  radarr: { kind: generic, token: "${TOKEN_RADARR}", options: { status_field: eventType } }

templates:
  sonarr: |-
    📺 **{{ get .Data "eventType" }}**: {{ get .Data "series.title" }}{{ range get .Data "episodes" }}
    - S{{ get . "seasonNumber" }}E{{ get . "episodeNumber" }} {{ get . "title" }}{{ end }}
  radarr: |-
    🎬 **{{ get .Data "eventType" }}**: {{ get .Data "movie.title" }}{{ with get .Data "movie.year" }} ({{ . }}){{ end }}

routes:
  - name: arr-tests
    match: { source: "*arr", status: Test }
    drop: true
  - name: arr-health
    match: { source: "*arr", status: "Health|HealthRestored|ApplicationUpdate|ManualInteractionRequired" }
    to: warning
  - { name: sonarr, match: { source: sonarr }, to: media, template: sonarr, digest: 1h }
  - { name: radarr, match: { source: radarr }, to: media, template: radarr, digest: 1h }

tests:
  - name: a download
    source: sonarr
    body: |
      {"eventType": "Download", "instanceName": "Sonarr", "series": {"id": 1, "title": "Example Series"},
       "episodes": [{"id": 123, "seasonNumber": 1, "episodeNumber": 3, "title": "Pilot"}]}
    expect: { routes: [sonarr], to: [media], contains: ["Example Series", "S1E3 Pilot"] }
  - name: the test button
    source: sonarr
    body: '{"eventType": "Test", "instanceName": "Sonarr", "series": {"id": 1, "title": "Test Title"}}'
    expect: { dropped_by: arr-tests }
  - name: a health warning
    source: radarr
    body: '{"eventType": "Health", "level": "warning", "message": "Indexers unavailable due to failures", "type": "IndexerStatusCheck"}'
    expect: { to: [warning], contains: ["Indexers unavailable"] }
```

```text
📺 Download: Example Series
- S1E3 Pilot
```

With the rule `arr-tests`, the **Test** button succeeds and nothing arrives. Remove it while you set things up.

These applications also have ntfy and Gotify connections, which work with stellwerk. They send only a title and a text,
so rules and templates have less to work with.
