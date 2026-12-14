---
title: Troubleshooting
seoTitle: Troubleshooting – error messages and their fixes
description: The error messages of stellwerk and what to do about them, from a webhook that never arrives to a Matrix room that gets no messages.
weight: 240
---

Start with the [audit log](/docs/ui#audit-log) in the web UI. A message that is in it was received, and the entry says
what became of it. One that is not in it never arrived, or had a wrong token.

## The sender gets

### `401 unauthorized` or `bad signature`

The token is wrong, or it is in a place where stellwerk does not look. With `token_header` set, only that header
counts. With `signature`, the secret on both sides has to be the same, and the sender has to sign the body as it sends
it. stellwerk does not record these requests anywhere; the sender's log is the place to see them.

### `404 unknown source`

There is no source with the name in the address, and no `"*"`. After `/in/` comes the name, not the kind.

### `204`, and nothing arrives

stellwerk got the request and had nothing to send. The audit log has the reason as the verdict: no rule matched
(`unmatched`), a rule dropped it, a [silence](/docs/silences) holds it back, it was a [heartbeat](/docs/heartbeats), or
the same body was delivered before (`duplicate`).

### `expr error: no such key`

The audit log shows this next to a rule that did not match. Its expression asks for a field that this payload does not
have. Ask for it with a default: `data.?count.orValue(0) > 3`. See [expressions](/docs/routing#expressions).

### `500` with `invalid value; expected string`

A template failed on a missing field, in most cases because of `upper` or `lower`. Put `trim` before it:
`{{ get .Data "level" | trim | upper }}`. The message was not sent.

### `502 delivery failed: push`

The target `push` did not take the message, and no fallback did. The answer has only the name of the target; the reason
is in the audit log and in the log:

```text
level=ERROR msg="giving up, the error is permanent" route=everything destination=phone attempts=1 err="webhook answered 404 Not Found: …"
```

`<redacted>` stands for [a secret of the target](/docs/security#what-errors-say), such as the path of a webhook or the
topic at ntfy. The error itself may be one of the next two.

### `a redirect to … that is not followed: configure the final URL`

The address of the target has moved, or a proxy sends `http` to `https` with a `301`. Enter the address behind `a redirect
to` as `url` or `homeserver`. If the log has only `<redacted>` there, the redirect leads to another path at the address
you have configured. [Redirects](/docs/destinations#redirects) says which ones stellwerk follows.

### `endpoint keeps failing, skipped for now`

The last three messages to this account were given up, so it is [skipped for a minute](/docs/delivery#the-circuit-breaker).
The log has the first error, above this one.

### `504`, and the message arrives twice

The delivery took longer than 20 seconds, the sender gave up and repeated the request, and both got through. Use
`delivery.mode: async`, or a longer `delivery.timeout` if the sender waits that long.

### `429 rate limit exceeded, retry later`

The source has a `rate_limit`. Raise it, or let `burst` take the peaks.

### `unknown heartbeat or wrong token`

The name in `/ping/<name>` or the token is wrong; stellwerk does not say which. A heartbeat without `token` has no ping
address.

## stellwerk does not start

### `unable to open database file`

```text
level=ERROR msg=fatal err="spool /data/spool.db: unable to open database file: no such file or directory"
```

stellwerk may not write to the directory. It makes a missing directory itself, and stops with `mkdir …: permission denied`
if it cannot. In a container the process runs as user 65532. A new volume belongs to it, but a directory of the host does
not, and neither does a volume with files of root in it. See [what to do about both](/docs/install#container).

### `token or signature is required`

```text
config:
  sources.alertmanager: token or signature is required
```

If the file has `token: "${TOKEN}"`, the variable is not set where stellwerk runs. Compose needs `env_file` or
`environment` for it; a `.env` file alone only fills in the Compose file itself.

### `cannot set "targets.….settings.…"`

An environment variable or a secret file sets a key in `settings` that are a YAML alias. Write them with a
[merge key](/docs/configuration#files), `settings: { <<: *name }`.

### `required variable STELLWERK_UI__PASSWORD is missing a value`

This comes from Compose. Set the variable in the `.env` next to the Compose file: in a container the
[web UI](/docs/ui) listens beyond loopback and needs a password.

### `crypto init / login`

stellwerk logs every Matrix account in when it starts, and stops when that fails:

| The message goes on with | Reason |
|---|---|
| `connection refused`, `no such host` | the homeserver is not reachable. stellwerk cannot start without it; let the service manager try again |
| `the homeserver answered 301 Moved Permanently, a redirect to …` | `homeserver` is not the [final address](/docs/destinations#redirects) |
| `M_FORBIDDEN (HTTP 403): Invalid username or password` | the password is wrong or was changed. It is needed at every start |
| `decrypt pickle: the message couldn't be decrypted (bad mac)` | `pickle_key` is not the one the database was created with. Put the old key back. If it is lost, remove the database file, and the bot becomes a new device |

### `unexpected "," in range`, or a template without its variables

`$` in the configuration file starts the name of an environment variable, also in a template. Move templates with
variables into a [configuration directory](/docs/templates#dollar-signs).

### `field … not found in type config.Source`

A key is misspelled or in the wrong section; the message has the line. Behind `config.` stands the section. The [reference](/docs/reference) has all of them.

### `ImagePullBackOff` with `stellwerk:v0.1.3`

The Helm chart 0.1.3 asks for a tag that does not exist. [Upgrade the chart](/docs/kubernetes#upgrade-from-013).

## Helm refuses the chart

### `config is empty: set sources, targets, destinations and routes`

The chart has no configuration of its own. Put yours under `config`, as in the
[example](/docs/kubernetes#install-the-chart). When it worked with chart 0.1.3, your values relied on the example that
was in there.

### `secrets."…" is empty: set a value, or remove the key`

Each entry in [`secrets`](/docs/kubernetes#where-the-configuration-goes) needs a value. Remove one that is still to come,
such as a `recovery_key`.

### `secrets."…" is no text`

Put the value in quotes, or use `--set-string` on the command line. The same message comes when `secrets` is written as a
tree: it has one key per path, `sources.app.token: "…"`.

### `ui.expose opens the web UI to the whole cluster`

Set `ui.password` in `secrets`, or say in `ui.protectedBy` [what protects it](/docs/kubernetes#open-the-web-ui).

### `existingSecret: … is the name of the chart's own Secret`

`<name>-secrets` belongs to the chart, and Helm deletes it when `existingSecret` is set. Give your Secret another name.

## Nothing arrives in Matrix

### `is not known as encrypted (not joined or encryption off), refusing to send`

The bot is not in the room, or the room has no encryption. Check that `address` is the room ID, invite the bot from an
account in `allowed_inviters`, and turn on encryption in the room's settings. It cannot be turned off again.

### `ignoring invite from non-allowed user`

Add the Matrix ID of the person who invites to `allowed_inviters`, restart, and invite again.

### `this device is not cross-signed`

Messages arrive, with a warning in the client. Run
[`-bootstrap-cross-signing`](/docs/matrix#set-it-up-by-hand) once and set `recovery_key`.

### Messages arrive, but the phone stays silent

A message without `loud: true` is a notice, and clients do not notify about notices. Set `loud` or `mention` on the
[rule](/docs/routing#loud-priority-mention), and check the notification settings of the room.

### `Failed to decrypt event` in the log

stellwerk reads its rooms and cannot decrypt messages from before it joined, or from before its device existed. Sending
is not affected.

## A change has no effect

### `these sections changed and need a restart, nothing was reloaded`

A [reload](/docs/operate#reload-the-configuration) cannot change the named sections, and it took over nothing else
either. Restart stellwerk.

Changes in `canary` and `self_ping` are not reported at all. They need a restart too.

### `self ping answered` with `404 Not Found`

Uptime Kuma 1 does not accept `POST` on its push address; [version 2 does](/docs/canary#with-uptime-kuma). With
healthchecks.io, check the ID in the address.

## Ask

If none of this helps, open an [issue](https://github.com/johnnycube/stellwerk/issues) with the output of
`stellwerk -version` and the log. Look through both `-print-config` and the log for addresses and names first.
