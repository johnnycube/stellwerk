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

### `502`, `endpoint keeps failing, skipped for now`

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
if it cannot. In a container this is the normal case with a new volume: it belongs to root, and the process runs as user
65532. See [the two ways around it](/docs/install#container).

### `token or signature is required`

```text
config:
  sources.alertmanager: token or signature is required
```

If the file has `token: "${TOKEN}"`, the variable is not set where stellwerk runs. Compose needs `env_file` or
`environment` for it; a `.env` file alone only fills in the Compose file itself.

### `crypto init / login`

stellwerk logs every Matrix account in when it starts, and stops when that fails:

| The message goes on with | Reason |
|---|---|
| `connection refused`, `no such host` | the homeserver is not reachable. stellwerk cannot start without it; let the service manager try again |
| `M_FORBIDDEN (HTTP 403): Invalid username or password` | the password is wrong or was changed. It is needed at every start |
| `decrypt pickle: the message couldn't be decrypted (bad mac)` | `pickle_key` is not the one the database was created with. Put the old key back. If it is lost, remove the database file, and the bot becomes a new device |

### `unexpected "," in range`, or a template without its variables

`$` in the configuration file starts the name of an environment variable, also in a template. Move templates with
variables into a [configuration directory](/docs/templates#dollar-signs).

### `field … not found in type config.Source`

A key is misspelled or in the wrong section; the message has the line. Behind `config.` stands the section. The [reference](/docs/reference) has all of them.

### `ImagePullBackOff` with `stellwerk:v{{< version >}}`

The Helm chart asks for a tag that does not exist. Set [`image.tag`](/docs/kubernetes#install-the-chart) to
`{{< version >}}`.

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
