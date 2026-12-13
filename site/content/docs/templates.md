---
title: Templates
seoTitle: Message templates
description: Write what a stellwerk message says with Go templates, read fields out of a JSON payload, and use the helpers for long or messy text.
weight: 60
---

A template turns an event into the text of a message. Templates use Go's
[text/template](https://pkg.go.dev/text/template) and produce Markdown, which Matrix and ntfy show formatted and mail as
plain text.

```yaml
# stellwerk.yaml
templates:
  radarr: |-
    🎬 **{{ get .Data "eventType" }}**: {{ get .Data "movie.title" }}{{ with get .Data "movie.year" }} ({{ . }}){{ end }}

routes:
  - { name: radarr, match: { source: radarr }, to: media, template: radarr }
```

The first line matters most: it is the title in ntfy and the subject of a mail.

## Without a template

A route without `template` uses the built-in one with the name of the source's kind. They cover the usual fields:

| Kind | Shows |
|---|---|
| `alertmanager` | name, status, severity and namespace, then `summary`, `description` and the source link of every alert |
| `generic` | `title`, `subject` or `eventType`, then `message`, `text` or `body`; without any of them the whole payload as JSON |
| `cloudevents` | type and subject, then `message`, `text` or `summary` of the data, or the data as JSON |
| `ntfy`, `gotify` | title and message |

A template of your own with the name of a kind replaces the built-in one everywhere.

## Fields

| Field | Content |
|---|---|
| `.Source` | name of the sender |
| `.Kind` | kind of the source |
| `.Status` | status, if the kind found one |
| `.Labels` | map of labels: `{{ index .Labels "severity" }}` |
| `.Data` | the payload |
| `get .Data "a.b.0.c"` | a field by path; numbers count list entries from 0; nothing if it is missing |

## Helpers

The text helpers take the value last, so they can be chained with `|`. A missing value is an empty text.

| Helper | Does | Example |
|---|---|---|
| `firstLine` | the first line, trimmed | `{{ get .Data "message" \| firstLine }}` |
| `lines` | a list of lines | `{{ range lines (get .Data "message") }}- {{ . }}{{ end }}` |
| `trim` | removes space at both ends | `{{ get .Data "title" \| trim }}` |
| `trunc N` | at most N characters, a cut ends in `…` | `{{ get .Data "message" \| trunc 80 }}` |
| `replace OLD NEW` | replaces every OLD | `{{ get .Data "title" \| replace "[prod] " "" }}` |
| `regexFind RE` | the first match, or its first group | `{{ get .Data "title" \| regexFind "reason: (\\w+)" }}` |
| `upper`, `lower` | changes the case; needs a text, so put `trim` before it for a field that can be missing | `{{ get .Data "level" \| trim \| upper }}` |
| `default X` | X if there is no value | `{{ get .Data "host" \| default "unknown" }}` |
| `join SEP` | joins a list of texts | `{{ join ", " (lines (get .Data "hosts")) }}` |
| `json` | the value as indented JSON, at most 3,000 bytes | `{{ json .Data }}` |

An error while a template runs, such as `upper` on a missing field, stops the message: the sender gets `500` and the
audit log shows the reason. The helpers for text above never fail on a missing value.

## Dollar signs

**stellwerk expands `$NAME` and `${NAME}` in the configuration file before it reads the YAML, templates included.** A
template variable such as `{{ $title := … }}` loses its name that way, and loading fails with an error like
`template t: unexpected "," in range`. There are two ways out:

- Put such templates into a second YAML file in a [configuration directory](/docs/configuration#files), where nothing is
  expanded.
- Set a variable to the dollar sign, `D='$'` in the environment of stellwerk, and write `{{ ${D}title := … }}`.

## Try it

Open **Try a payload** in the [web UI](/docs/ui#try-a-payload), pick the source and paste a body. It shows the rendered
message without sending it. `stellwerk -check` finds syntax errors, and
[`contains` in a rule test](/docs/test-rules) checks the text.
