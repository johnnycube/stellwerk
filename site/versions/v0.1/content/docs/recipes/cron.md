---
title: Cron jobs and scripts
seoTitle: Cron job monitoring and messages from scripts
description: Get an alert when a cron job fails or does not run, with a ping URL per job, and send messages from shell scripts with stellwerk send.
weight: 110
---

Cron mails the output of a job, if a mail server is set up and the job ran. A [heartbeat](/docs/heartbeats) also
notices the job that did not run.

## Watch a job

```yaml
# stellwerk.yaml
heartbeats:
  - name: backup
    token: "${TOKEN_BACKUP}"
    timeout: 25h
    to: critical
```

```sh
#!/bin/sh
# /usr/local/bin/backup
url=https://stellwerk.example.org/ping/backup
auth="Authorization: Bearer $(cat /etc/backup.token)"
log=$(mktemp)
if restic backup /srv >"$log" 2>&1; then
  curl -fsS -m 30 --retry 3 -H "$auth" "$url"
else
  curl -fsS -m 30 --retry 3 -H "$auth" --data-binary @"$log" "$url/fail"
fi
rm -f "$log"
```

The failure arrives at once, with up to 1,500 bytes of the log:

```text
❌ backup failed
repository is locked
```

After the next run that works comes the all-clear, `✅ backup succeeded again.` If neither address is called for 25
hours, the job did not run, and that is an alert as well.

## Send a message

`stellwerk send` is part of the [binary](/docs/install#binary) and needs no configuration file:

```sh
export STELLWERK_URL=https://stellwerk.example.org STELLWERK_SOURCE=scripts STELLWERK_TOKEN=…
stellwerk send -title "Backup done" "42 GB"
smartctl -a /dev/sda | stellwerk send -title "SMART report" -
```

`curl` does the same:

```sh
curl -fsS -H "Authorization: Bearer $STELLWERK_TOKEN" \
  -d '{"title": "Disk check", "message": "sda: 3 reallocated sectors"}' \
  https://stellwerk.example.org/in/scripts
```

```yaml
# stellwerk.yaml
sources:
  scripts: { kind: generic, token: "${TOKEN_SCRIPTS}", options: { status_field: status } }

routes:
  - { name: scripts-failed, match: { source: scripts, status: failed }, to: critical, loud: true }
  - { name: scripts, match: { source: scripts }, to: misc }

tests:
  - name: stellwerk send -status failed
    source: scripts
    body: '{"title": "Sync", "message": "no space left on device", "status": "failed"}'
    expect: { to: [critical], loud: true }
```

`stellwerk send -status failed …` is then loud. In JSON you write yourself, put quotes and line breaks through `jq`, or
send the text without JSON: the `generic` kind takes plain text too.
