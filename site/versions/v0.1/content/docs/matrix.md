---
title: Matrix
seoTitle: Send alerts to an encrypted Matrix room
description: Set up a Matrix bot that sends webhooks and alerts into end-to-end encrypted rooms, with cross-signing, invites and key backup.
weight: 90
---

stellwerk sends to Matrix as a user of your homeserver, with its own encryption keys. The homeserver stores what it
cannot read, and the members of the room see a normal, verified sender. **A room without encryption is refused**:
stellwerk has no setting that sends in plain text.

You need a homeserver that allows logging in with a password, a user for the bot, and your own account.

## Let `init` do it

`stellwerk init` logs the bot in, sets up cross-signing, creates an encrypted room, invites you and writes a
configuration:

```sh
stellwerk init -homeserver https://matrix.example.org -user @stellwerk:example.org -invite @me:example.org
```

It asks for the bot's password, or takes it from `STELLWERK_INIT_PASSWORD`:

```text
Logging in as @stellwerk:example.org and setting up encryption ...

Done.
  room        !F14vYH3jVvbfMQcf8Hf72Kh0tbH05COydZPI-ihc1Kw (invited: @me:example.org)
  config      stellwerk.yaml
  secrets     stellwerk.env (mode 0600, never commit it)

Next:
  1. Accept the invite in Element.
  2. set -a; . stellwerk.env; set +a
  3. stellwerk -config stellwerk.yaml
  4. Point Alertmanager at http://<host>:8080/in/alertmanager with the token TOKEN_ALERTMANAGER,
     or try it: stellwerk send -source test -token "$TOKEN_DEFAULT" "hello"
```

`stellwerk.yaml` has a source for Alertmanager and one for everything else, a rule for critical alerts and a heartbeat
for the watchdog. `stellwerk.env` holds the password, the keys and generated tokens. The databases go to `data/` in the
current directory; keep the three together.

With the container, run it in a directory you own:

```sh
docker run -it --rm --user "$(id -u):$(id -g)" -v "$PWD:/work:Z" -w /work \
  ghcr.io/johnnycube/stellwerk:{{< version >}} init \
  -homeserver https://matrix.example.org -user @stellwerk:example.org -invite @me:example.org
```

## Set it up by hand

```yaml
# stellwerk.yaml
sources:
  "*": { kind: generic, token: "${TOKEN}" }

targets:
  matrix:
    type: matrix
    settings:
      homeserver: https://matrix.example.org
      user_id: "@stellwerk:example.org"
      password: "${MATRIX_PASSWORD}"
      pickle_key: "${MATRIX_PICKLE_KEY}"       # openssl rand -hex 32, never change it
      recovery_key: "${MATRIX_RECOVERY_KEY}"   # from the next step
      database: /data/matrix-{account}-{node}.db
      allowed_inviters: ["@me:example.org"]

destinations:
  alerts: { target: matrix, address: "!aaaa:example.org" }

routes:
  - { name: everything, to: alerts }
```

1. Make up the `pickle_key`. It encrypts the bot's keys in the database file.
2. Create the cross-signing identity of the bot, once per bot account:

   ```sh
   stellwerk -config stellwerk.yaml -bootstrap-cross-signing matrix/default
   ```

   The command prints a recovery key and ends. Store it as `MATRIX_RECOVERY_KEY`. With it, every new device of the bot
   signs itself, and clients do not warn about an unverified device.
3. Start stellwerk, create a room **with encryption**, and invite the bot from an account in `allowed_inviters`. It
   joins by itself; the log says `joined room`. An invite from anyone else is ignored.
4. Copy the room ID into `address`. In Element it is under the room's settings, Advanced. A room alias such as
   `#alerts:example.org` does not work.

## Settings

| Setting | Default | |
|---|---|---|
| `homeserver` | | final address of the homeserver, see [redirects](/docs/destinations#redirects) |
| `user_id`, `password` | | the bot's login. The password is needed at every start |
| `pickle_key` | | encrypts the keys in the database. With another value the database cannot be read |
| `recovery_key` | empty | signs new devices of the bot |
| `database` | `stellwerk-{target}-{account}-{node}.db` | SQLite file with the keys. `{target}`, `{account}` and `{node}` are replaced |
| `device_name` | `stellwerk {node}` | name of the session |
| `allowed_inviters` | empty | user IDs whose invites the bot accepts |
| `commands` | `false` | answer [chat commands](/docs/silences#in-the-chat) in its rooms |
| `command_users` | `allowed_inviters` | who may use them |

The default for `database` is a file in the working directory. In a container set a path under `/data`, or the keys are
gone with the container.

## Keep the keys

**The database files and the `pickle_key` belong together, and both belong into your backup.** Without them the bot
comes back as a new device. It can send, but the old one stays in the list of sessions, and messages from before cannot
be decrypted by it. With the `recovery_key` set, the new device is at least verified.

Each node has its own device, so every node of a [cluster](/docs/high-availability) needs its own database file. That is
what `{node}` in the name is for, and why the node ID should not change.

## When the homeserver is down

A running stellwerk keeps working: messages go to the [fallback](/docs/destinations#fallbacks), or are tried again.
**Starting does not work without the homeserver.** stellwerk logs every account in when it starts, and stops with
[`crypto init / login`](/docs/troubleshooting#crypto-init--login) if that fails, so no other target gets messages
either. Do not restart stellwerk during an outage of the homeserver, and let the service manager try again.

## Is it working

The web UI and the log name everything that keeps a room from working, checked every minute:

```text
level=WARN msg="endpoint has problems" endpoint=matrix/alerts problems="!aaaa:example.org: the room is not encrypted, stellwerk refuses to send there"
level=WARN msg="endpoint has problems" endpoint=matrix/media problems="!bbbb:example.org: the bot is not a member (invite it from an allowed_inviters account)"
```

A [canary](/docs/canary) goes one step further and lets a second account decrypt a test message.
